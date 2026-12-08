package httpapi

import (
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"time"

	chimid "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"

	"notix/config"
	"notix/internal/almacen"
	"notix/internal/graphql"
	"notix/internal/handlers"
	"notix/internal/herramientas"
	"notix/internal/middleware"
	"notix/internal/repository"
	"notix/internal/services"
	"notix/internal/tableros"
	"notix/internal/transporte"

	"gorm.io/gorm"
)

const frontendOrigenPorDefecto = "http://localhost:5173"

func NewRouter(db *gorm.DB, cfg config.Config, tareaRepository services.TareaRepository, svcPagos *tableros.Servicio, svcAsistente *transporte.AsistenteHTTP) http.Handler {
	accessRepository := repository.NewAccessRepository(db)
	accountRepository := repository.NewAccountRepository(db)
	registroRepository := repository.NewRegistroRepository(db)
	tareaService := services.NewTareaService(tareaRepository, accessRepository)
	// El escritor de tareas (editar/mover/borrar) sale de la misma
	// conexión que recibe el router: en pruebas es la transacción.
	tareaService.EscritorCon(repository.NewTareaRepository(db))
	authService := services.NewAuthService(accountRepository, cfg.JWTSecret, cfg.TokenExpiry)
	registroService := services.NewRegistroService(registroRepository)

	// Hito 3 · Fase 4: tableros, columnas, compartidos, comentarios y
	// usuarios. Los permisos viven en los servicios (mismos RoleForBoard y
	// Quien); los manejadores no conocen la base.
	tableroService := services.NewTableroService(repository.NewTableroRepository(db), accessRepository)
	columnaService := services.NewColumnaService(repository.NewColumnaRepository(db), accessRepository)
	compartidoService := services.NewCompartidoService(repository.NewCompartidoRepository(db), accessRepository)
	comentarioService := services.NewComentarioService(repository.NewComentarioRepository(db), tareaRepository, accessRepository)
	usuarioService := services.NewUsuarioService(repository.NewUsuarioRepository(db))

	// Hito 3 · Fase 5: reportes por GraphQL. Solo propietario.
	reporteService := services.NewReporteService(repository.NewReporteRepository(db), repository.NewTableroRepository(db))
	reporteService.PagosCon(&almacen.Pagos{DB: db})
	gqlHandler := graphql.NuevoHandler(graphql.NewResolver(reporteService))
	avisos := transporte.NuevosAvisos(authService, cfg.CORSOrigen)
	// Hito 3 · MCP demo: si WS_ORIGEN_DEMO está definida, acepta ese origen
	// adicional en el WebSocket (para la página local de demostración).
	avisos.AgregarOrigen(cfg.WSOrigenDemo)
	tareaService.AvisarCon(avisos)

	// Hito 3: el servicio de pagos avisa por WebSocket al dueño del tablero.
	if svcPagos != nil {
		svcPagos.AvisarCon(avisos)
	}

	tareaHandler := handlers.NewTareaHandler(tareaService)
	authHandler := handlers.NewAuthHandler(authService)
	registroHandler := handlers.NewRegistroHandler(registroService)
	tableroHandler := handlers.NewTableroHandler(tableroService)
	columnaHandler := handlers.NewColumnaHandler(columnaService)
	compartidoHandler := handlers.NewCompartidoHandler(compartidoService)
	comentarioHandler := handlers.NewComentarioHandler(comentarioService)
	usuarioHandler := handlers.NewUsuarioHandler(usuarioService)

	mux := http.NewServeMux()

	// GET /salud — criterio 1.2: la API responde ok en su propia dirección.
	mux.HandleFunc("GET /salud", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	login := httprate.LimitBy(5, time.Minute, func(r *http.Request) (string, error) {
		return httprate.CanonicalizeIP(chimid.GetClientIP(r.Context())), nil
	})(http.HandlerFunc(authHandler.Login))
	mux.Handle("POST /login", login)

	// Hito 3: registro público, con limitación de tasa configurable
	// (LIMITE_REGISTRO_POR_MINUTO, 5 por defecto): hay redes que comparten
	// IP. No devuelve token: /login es el único lugar que emite sesión.
	registro := httprate.LimitBy(cfg.RegistroLimite, time.Minute, func(r *http.Request) (string, error) {
		return httprate.CanonicalizeIP(chimid.GetClientIP(r.Context())), nil
	})(http.HandlerFunc(registroHandler.Registrar))
	mux.Handle("POST /registro", registro)
	mux.HandleFunc("GET /ws", avisos.Conectar)

	mux.Handle("GET /tableros/{tableroID}/tareas", middleware.RequireAuth(authService, http.HandlerFunc(tareaHandler.ListByBoard)))
	mux.Handle("GET /tareas/{id}", middleware.RequireAuth(authService, http.HandlerFunc(tareaHandler.Get)))
	mux.Handle("POST /tareas", middleware.RequireAuth(authService, http.HandlerFunc(tareaHandler.Create)))
	mux.Handle("PATCH /tareas/{id}", middleware.RequireAuth(authService, http.HandlerFunc(tareaHandler.Actualizar)))
	mux.Handle("DELETE /tareas/{id}", middleware.RequireAuth(authService, http.HandlerFunc(tareaHandler.Eliminar)))
	mux.Handle("PATCH /tareas/{id}/estado", middleware.RequireAuth(authService, http.HandlerFunc(tareaHandler.ChangeState)))

	// Hito 3 · Fase 4: rutas de tableros, columnas, compartidos,
	// comentarios y usuarios. Todas exigen sesión.
	mux.Handle("GET /tableros", middleware.RequireAuth(authService, http.HandlerFunc(tableroHandler.Listar)))
	mux.Handle("POST /tableros", middleware.RequireAuth(authService, http.HandlerFunc(tableroHandler.Crear)))
	mux.Handle("GET /tableros/{id}", middleware.RequireAuth(authService, http.HandlerFunc(tableroHandler.Ver)))
	mux.Handle("PATCH /tableros/{id}", middleware.RequireAuth(authService, http.HandlerFunc(tableroHandler.Actualizar)))
	mux.Handle("DELETE /tableros/{id}", middleware.RequireAuth(authService, http.HandlerFunc(tableroHandler.Eliminar)))
	mux.Handle("GET /tableros/{id}/columnas", middleware.RequireAuth(authService, http.HandlerFunc(columnaHandler.Listar)))
	mux.Handle("POST /tableros/{id}/columnas", middleware.RequireAuth(authService, http.HandlerFunc(columnaHandler.Crear)))
	mux.Handle("PATCH /columnas/{id}", middleware.RequireAuth(authService, http.HandlerFunc(columnaHandler.Actualizar)))
	mux.Handle("DELETE /columnas/{id}", middleware.RequireAuth(authService, http.HandlerFunc(columnaHandler.Eliminar)))
	// Invitar: límite por usuario autenticado (30/min por defecto,
	// LIMITE_INVITAR_POR_MINUTO), no por IP: en la demostración el dueño
	// invita a varias personas seguidas.
	invitar := httprate.LimitBy(cfg.InvitarLimite, time.Minute, func(r *http.Request) (string, error) {
		if principal, ok := middleware.PrincipalFrom(r.Context()); ok {
			return fmt.Sprint(principal.UserID), nil
		}
		return "anonimo", nil
	})(http.HandlerFunc(compartidoHandler.Invitar))
	mux.Handle("POST /tableros/{id}/compartidos", middleware.RequireAuth(authService, invitar))
	mux.Handle("GET /tableros/{id}/compartidos", middleware.RequireAuth(authService, http.HandlerFunc(compartidoHandler.Listar)))
	mux.Handle("DELETE /compartidos/{id}", middleware.RequireAuth(authService, http.HandlerFunc(compartidoHandler.Revocar)))
	mux.Handle("GET /tareas/{id}/comentarios", middleware.RequireAuth(authService, http.HandlerFunc(comentarioHandler.Listar)))
	mux.Handle("POST /tareas/{id}/comentarios", middleware.RequireAuth(authService, http.HandlerFunc(comentarioHandler.Crear)))
	mux.Handle("GET /usuarios/{id}", middleware.RequireAuth(authService, http.HandlerFunc(usuarioHandler.Ver)))

	// Hito 3 · Fase 5: GraphQL en /graphql. RequireAuth valida el token;
	// NuevoHandler comprueba que el rol sea propietario.
	mux.Handle("/graphql", middleware.RequireAuth(authService, gqlHandler))

	// Hito 3: rutas de pago de tableros.
	if svcPagos != nil {
		transporte.RutasDePago(mux, authService, svcPagos)
	}

	// Hito 3 · IA: ruta POST /tareas/interpretar.
	if svcAsistente != nil {
		transporte.RegistrarRutasAsistente(mux, authService, svcAsistente)
	}

	// Hito 3 · MCP: otra puerta al mismo servicio, con el mismo token.
	// Va en el mismo programa que la API: así lo que hace la IA dispara
	// el mismo aviso por WebSocket. Va fuera de RequireAuth (el guardia
	// del SDK lo reemplaza) y fuera del límite de login (el asistente
	// puede hacer varias peticiones seguidas).
	mux.Handle("/mcp", herramientas.Manejador(herramientas.Nuevo(tareaService), authService))

	// Este resumen cuenta usuarios registrados de eventos_embudo, no visitas
	// anónimas. Las visitas totales se consultan en Cloudflare Web Analytics.
	mux.Handle("GET /embudo/resumen", middleware.RequireAuth(authService, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		type conteo struct {
			Registros           int64  `json:"registros" gorm:"column:registros"`
			OperacionesConCupon int64  `json:"operaciones_con_cupon" gorm:"column:operaciones_con_cupon"`
			Origen              string `json:"origen,omitempty" gorm:"column:origen"`
		}
		type filaReciente struct {
			Origen       string  `json:"origen" gorm:"column:origen"`
			LlegadaEn    string  `json:"llegada_en" gorm:"column:llegada_en"`
			RegistradoEn string  `json:"registrado_en" gorm:"column:registrado_en"`
			OperacionEn  *string `json:"operacion_en" gorm:"column:operacion_en"`
		}
		type respuesta struct {
			Total struct {
				Registros           int64 `json:"registros"`
				OperacionesConCupon int64 `json:"operaciones_con_cupon"`
			} `json:"total"`
			PorOrigen        []conteo       `json:"por_origen"`
			UltimosRegistros []filaReciente `json:"ultimos_registros"`
		}

		var resultado respuesta
		if err := db.Raw(`SELECT
			COUNT(*) AS registros,
			COUNT(*) FILTER (WHERE operacion_en IS NOT NULL) AS operaciones_con_cupon
			FROM eventos_embudo`).Scan(&resultado.Total).Error; err != nil {
			slog.Error("consultar total del embudo", "error", err)
			escribirErrorEmbudo(w)
			return
		}
		if err := db.Raw(`SELECT origen,
			COUNT(*) AS registros,
			COUNT(*) FILTER (WHERE operacion_en IS NOT NULL) AS operaciones_con_cupon
			FROM eventos_embudo
			GROUP BY origen ORDER BY registros DESC, origen`).Scan(&resultado.PorOrigen).Error; err != nil {
			slog.Error("consultar embudo por origen", "error", err)
			escribirErrorEmbudo(w)
			return
		}
		var recientes []filaReciente
		if err := db.Raw(`SELECT origen,
			TO_CHAR(llegada_en AT TIME ZONE 'America/Guayaquil','YYYY-MM-DD HH24:MI') AS llegada_en,
			TO_CHAR(registrado_en AT TIME ZONE 'America/Guayaquil','YYYY-MM-DD HH24:MI') AS registrado_en,
			CASE WHEN operacion_en IS NOT NULL
				THEN TO_CHAR(operacion_en AT TIME ZONE 'America/Guayaquil','YYYY-MM-DD HH24:MI')
				ELSE NULL END AS operacion_en
			FROM eventos_embudo
			ORDER BY registrado_en DESC, usuario_id DESC LIMIT 20`).Scan(&recientes).Error; err != nil {
			slog.Error("consultar registros recientes del embudo", "error", err)
			escribirErrorEmbudo(w)
			return
		}
		if resultado.PorOrigen == nil {
			resultado.PorOrigen = []conteo{}
		}
		resultado.UltimosRegistros = recientes
		if resultado.UltimosRegistros == nil {
			resultado.UltimosRegistros = []filaReciente{}
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(resultado); err != nil {
			slog.Error("escribir resumen del embudo", "error", err)
		}
	})))

	return middleware.LogRequests(log.Default(), withCORS(cfg.CORSOrigen, chimid.ClientIPFromRemoteAddr(mux)))
}

func escribirErrorEmbudo(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusInternalServerError)
	if err := json.NewEncoder(w).Encode(map[string]string{"error": "no se pudo cargar el resumen del embudo"}); err != nil {
		slog.Error("escribir error del resumen del embudo", "error", err)
	}
}
