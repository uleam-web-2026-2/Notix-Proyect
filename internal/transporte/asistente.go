package transporte

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/httprate"

	"notix/internal/asistente"
	"notix/internal/middleware"
	"notix/internal/models"
)

// AsistenteHTTP atiende POST /tareas/interpretar: la frase entra, la tarea
// sugerida sale. No se guarda nada: la persona confirma después con el
// POST /tareas de siempre.
type AsistenteHTTP struct {
	Modelo     asistente.Modelo
	Espera     time.Duration                                      // tiempo máximo para el modelo
	Limite     int                                                // llamadas por usuario y por hora (el hito pide 20 o menos)
	ColumnasDe func(userID uint) func() ([]models.Columna, error) // columnas del usuario autenticado
}

// RegistrarRutasAsistente registra la ruta en el mux. El límite va DESPUÉS
// del guardia: cuenta por usuario, no por IP.
func RegistrarRutasAsistente(mux *http.ServeMux, auth middleware.Authenticator, h *AsistenteHTTP) {
	porHora := httprate.Limit(h.Limite, time.Hour,
		httprate.WithKeyFuncs(porUserID),
		httprate.WithLimitHandler(func(w http.ResponseWriter, r *http.Request) {
			escribirErrorAsistente(w, http.StatusTooManyRequests,
				"too_many_requests",
				"Usó el asistente muchas veces en la última hora. Puede seguir llenando el formulario a mano.")
		}))
	mux.Handle("POST /tareas/interpretar",
		middleware.RequireAuth(auth, porHora(http.HandlerFunc(h.interpretar))))
}

// porUserID: a quién se le cuenta la llamada. Al ID del usuario del token.
func porUserID(r *http.Request) (string, error) {
	p, _ := middleware.PrincipalFrom(r.Context())
	return strconv.FormatUint(uint64(p.UserID), 10), nil
}

func (h *AsistenteHTTP) interpretar(w http.ResponseWriter, r *http.Request) {
	var pedido struct {
		Texto string `json:"texto"`
	}
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		escribirErrorAsistente(w, http.StatusBadRequest, "invalid_json", "el cuerpo no es JSON válido")
		return
	}
	p, _ := middleware.PrincipalFrom(r.Context())

	// Cada petición crea su propio Asistente con las columnas del usuario autenticado.
	// El modelo recibe la frase y los nombres de tableros y columnas, no los datos de cuenta.
	ayudante := asistente.Nuevo(h.Modelo, h.ColumnasDe(p.UserID), h.Espera)

	inicio := time.Now()
	sug, err := ayudante.Interpretar(r.Context(), pedido.Texto, time.Now())
	slog.Info("ia", "usuario", p.UserID, "ms", time.Since(inicio).Milliseconds(), "resultado", resultadoIA(err))

	switch {
	case err == nil:
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(sug)
	case errors.Is(err, asistente.ErrFraseInvalida):
		escribirErrorAsistente(w, http.StatusUnprocessableEntity, "frase_invalida",
			"Escriba qué quiere hacer, en menos de 300 letras.")
	case errors.Is(err, asistente.ErrNoEntendio):
		escribirErrorAsistente(w, http.StatusUnprocessableEntity, "no_entendido",
			"No entendimos la frase. Pruebe con algo como «el viernes entregar el informe en la columna Por hacer», o llene el formulario.")
	case errors.Is(err, asistente.ErrNoDisponible):
		slog.Warn("ia no disponible", "detalle", err.Error()) // el detalle, al registro
		escribirErrorAsistente(w, http.StatusServiceUnavailable, "no_disponible",
			"El asistente no está disponible en este momento. Puede llenar el formulario a mano.")
	default:
		slog.Error("ia error inesperado", "detalle", err.Error())
		escribirErrorAsistente(w, http.StatusInternalServerError, "internal_error", "Error interno.")
	}
}

func resultadoIA(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}

func escribirErrorAsistente(w http.ResponseWriter, status int, code, msg string) {
	type errBody struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	var b errBody
	b.Error.Code = code
	b.Error.Message = msg
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(b)
}
