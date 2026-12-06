package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"notix/config"
	"notix/database"
	"notix/db/migrations"
	"notix/internal/almacen"
	"notix/internal/cola"
	"notix/internal/httpapi"
	"notix/internal/modelos"
	"notix/internal/models"
	"notix/internal/repository"
	"notix/internal/tableros"
	"notix/internal/transporte"
)

func main() {
	// Hito 3: registros en JSON (criterio 3.4).
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		db, err := database.Connect(cfg.ForMigrations())
		if err != nil {
			return err
		}
		demo, err := database.MigrateAndSeed(db)
		if err != nil {
			return err
		}
		// Hito 3: migraciones SQL con archivos, después de AutoMigrate y
		// RunMigrations exige el usuario de migración y aplica los GRANT
		// estáticos de cada archivo SQL una sola vez.
		sqlDB, err := db.DB()
		if err != nil {
			return err
		}
		if err := migrations.Run(context.Background(), sqlDB, os.Getenv("API_DB_USER")); err != nil {
			return err
		}
		log.Printf("Demo IDs: board_id=%d owner_column_id=%d forbidden_task_id=%d", demo.BoardID, demo.OwnerColumnID, demo.ForbiddenTaskID)
		return nil
	}

	apiCfg, credencialesAPI := cfg.ForAPI()
	if !credencialesAPI && apiCfg.DBUser != "notix_api" {
		slog.Warn("API_DB_USER/API_DB_PASSWORD no configurados; la API usará DB_USER/DB_PASSWORD y no se garantiza mínimo privilegio")
	}
	db, err := database.Connect(apiCfg)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	tareaRepository := repository.NewTareaRepository(db)
	tareaRepositoryWithSqlc := repository.NewTareaSqlcRepository(tareaRepository, sqlDB)

	// Hito 3: servicio de pagos de tableros.
	svcPagos := tableros.NuevoServicio(&almacen.Tableros{DB: db})
	svcPagos.CobrarCon(&almacen.Pagos{DB: db})
	// Hito 3 · embudo: al aprobarse un pago con cupón se anota operacion_en.
	svcPagos.EmbudoCon(&almacen.Embudo{DB: db})

	// Hito 3 · IA: el proveedor sale de PROVEEDOR_IA; el negocio no lo sabe.
	// main.go es el único lugar que conoce a la vez el negocio y los adaptadores.
	modelo, err := modelos.Elegir(os.Getenv)
	if err != nil {
		log.Fatal("configuración IA: ", err)
	}
	svcAsistente := &transporte.AsistenteHTTP{
		Modelo: modelo,
		Espera: cfg.TiempoIA,
		Limite: cfg.LimiteIA,
		// ColumnasDe añade nombres de tableros y columnas como contexto;
		// el nombre y correo de la cuenta no se envían al modelo.
		ColumnasDe: func(userID uint) func() ([]models.Columna, error) {
			return func() ([]models.Columna, error) {
				return tareaRepository.ListColumnasByUser(userID)
			}
		},
	}

	router := httpapi.NewRouter(db, cfg, tareaRepositoryWithSqlc, svcPagos, svcAsistente)

	// Hito 3: escuchar cobro_resuelto en la cola.
	go cola.Escuchar(
		context.Background(), sqlDB,
		tableros.TemaCobroResuelto, 2*time.Second,
		transporte.AtenderCobros(svcPagos),
	)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
		// ReadHeaderTimeout protege contra clientes lentos que nunca
		// terminan de enviar las cabeceras. 30 s da margen suficiente
		// para que la petición al modelo (hasta 13 s por defecto) termine.
		ReadHeaderTimeout: 30 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErrors := make(chan error, 1)
	go func() {
		slog.Info("Notix API arrancando", "port", cfg.Port)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}
