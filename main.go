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
	"notix/internal/almacen"
	"notix/internal/cola"
	"notix/internal/httpapi"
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
		db, err := database.Connect(cfg)
		if err != nil {
			return err
		}
		demo, err := database.MigrateAndSeed(db)
		if err != nil {
			return err
		}
		if apiUser := os.Getenv("API_DB_USER"); apiUser != "" {
			if err := database.GrantAPIPrivileges(db, apiUser); err != nil {
				return err
			}
			// Hito 3: permisos de pagos_cola sobre la cola.
			if colUser := os.Getenv("PAGOS_COLA_USER"); colUser != "" {
				if err := database.GrantColPrivileges(db, colUser); err != nil {
					return err
				}
			}
		}
		log.Printf("Demo IDs: board_id=%d owner_column_id=%d forbidden_task_id=%d", demo.BoardID, demo.OwnerColumnID, demo.ForbiddenTaskID)
		return nil
	}

	db, err := database.Connect(cfg)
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

	router := httpapi.NewRouter(db, cfg, tareaRepositoryWithSqlc, svcPagos)

	// Hito 3: escuchar cobro_resuelto en la cola.
	go cola.Escuchar(
		context.Background(), sqlDB,
		tableros.TemaCobroResuelto, 2*time.Second,
		transporte.AtenderCobros(svcPagos),
	)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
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
