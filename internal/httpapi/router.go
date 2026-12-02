package httpapi

import (
	"log"
	"net/http"
	"time"

	chimid "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"

	"notix/config"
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
	authService := services.NewAuthService(accountRepository, cfg.JWTSecret, cfg.TokenExpiry)
	registroService := services.NewRegistroService(registroRepository)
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
	mux.Handle("PATCH /tareas/{id}/estado", middleware.RequireAuth(authService, http.HandlerFunc(tareaHandler.ChangeState)))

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

	return middleware.LogRequests(log.Default(), withCORS(cfg.CORSOrigen, chimid.ClientIPFromRemoteAddr(mux)))
}
