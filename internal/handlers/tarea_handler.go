package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"notix/internal/middleware"
	"notix/internal/services"
)

// quienDe traduce el Principal del contexto HTTP al Quien del negocio.
// Es el equivalente de la función quien(r) de la guía MCP: el asistente
// y el handler HTTP construyen el mismo Quien con el mismo token.
func quienDe(r *http.Request) services.Quien {
	p, _ := middleware.PrincipalFrom(r.Context())
	return services.Quien{ID: p.UserID, Nombre: p.Role}
}

type TareaHandler struct {
	tasks *services.TareaService
}

func NewTareaHandler(tasks *services.TareaService) *TareaHandler {
	return &TareaHandler{tasks: tasks}
}

func (h *TareaHandler) ListByBoard(w http.ResponseWriter, r *http.Request) {
	boardID, ok := parseID(w, r.PathValue("tableroID"), "tablero_id")
	if !ok {
		return
	}
	principal, ok := middleware.PrincipalFrom(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: errorDetail{Code: "unauthorized", Message: "Se requiere iniciar sesión."}})
		return
	}
	tasks, err := h.tasks.ListarParaQuien(services.Quien{ID: principal.UserID, Nombre: principal.Role}, boardID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, listaRespuesta(tasks))
}

func (h *TareaHandler) Get(w http.ResponseWriter, r *http.Request) {
	taskID, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	principal, ok := middleware.PrincipalFrom(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: errorDetail{Code: "unauthorized", Message: "Se requiere iniciar sesión."}})
		return
	}
	task, err := h.tasks.VerParaQuien(services.Quien{ID: principal.UserID, Nombre: principal.Role}, taskID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, nuevaRespuesta(task))
}

func (h *TareaHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input CrearTareaRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	principal, ok := middleware.PrincipalFrom(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: errorDetail{Code: "unauthorized", Message: "Se requiere iniciar sesión."}})
		return
	}
	entity := input.aEntidad()
	task, err := h.tasks.CrearPorQuien(
		services.Quien{ID: principal.UserID, Nombre: principal.Role},
		entity.ColumnaID, entity.Titulo, entity.Contenido, entity.Prioridad, entity.FechaLimite,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, nuevaRespuesta(task))
}

func (h *TareaHandler) ChangeState(w http.ResponseWriter, r *http.Request) {
	taskID, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	var input CambiarEstadoRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	principal, ok := middleware.PrincipalFrom(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: errorDetail{Code: "unauthorized", Message: "Se requiere iniciar sesión."}})
		return
	}
	task, err := h.tasks.CambiarEstadoYColumnaParaQuien(
		services.Quien{ID: principal.UserID, Nombre: principal.Role},
		taskID, strings.TrimSpace(input.Estado), input.ColumnaID,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, nuevaRespuesta(task))
}

func parseID(w http.ResponseWriter, raw, name string) (uint, bool) {
	id, err := strconv.ParseUint(raw, 10, 32)
	if err != nil || id == 0 {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: errorDetail{Code: "invalid_id", Message: name + " debe ser un entero positivo."}})
		return 0, false
	}
	return uint(id), true
}
