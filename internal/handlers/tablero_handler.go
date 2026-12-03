package handlers

import (
	"log/slog"
	"net/http"

	"notix/internal/middleware"
	"notix/internal/services"
)

type TableroHandler struct {
	tableros *services.TableroService
}

func NewTableroHandler(tableros *services.TableroService) *TableroHandler {
	return &TableroHandler{tableros: tableros}
}

func principalO401(w http.ResponseWriter, r *http.Request) (middleware.Principal, bool) {
	principal, ok := middleware.PrincipalFrom(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: errorDetail{Code: "unauthorized", Message: "Se requiere iniciar sesión."}})
		return principal, false
	}
	return principal, true
}

// Listar atiende GET /tableros: los propios y los compartidos con
// invitación activa.
func (h *TableroHandler) Listar(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	tableros, err := h.tableros.Listar(principal.UserID)
	if err != nil {
		slog.Error("listar tableros", "ruta", r.URL.Path, "error", err)
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, listaRespuestaTableros(tableros))
}

// Crear atiende POST /tableros. El plan lo decide el servidor (prueba).
func (h *TableroHandler) Crear(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	var input TableroCreateRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	tablero, err := h.tableros.Crear(principal.UserID, input.Titulo, input.Descripcion)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	slog.Info("tablero creado", "tablero_id", tablero.ID, "creador", principal.UserID)
	writeJSON(w, http.StatusCreated, nuevaRespuestaTablero(tablero))
}

// Ver atiende GET /tableros/{id}: dueño o colaborador activo.
func (h *TableroHandler) Ver(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	id, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	tablero, err := h.tableros.Ver(principal.UserID, id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, nuevaRespuestaTablero(tablero))
}

// Actualizar atiende PATCH /tableros/{id}: solo el dueño.
func (h *TableroHandler) Actualizar(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	id, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	var input TableroUpdateRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	if err := h.tableros.Actualizar(principal.UserID, id, input.Titulo, input.Descripcion); err != nil {
		writeServiceError(w, err)
		return
	}
	tablero, err := h.tableros.Ver(principal.UserID, id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, nuevaRespuestaTablero(tablero))
}

// Eliminar atiende DELETE /tableros/{id}: solo el dueño. 409 si hay un
// pago pendiente o aprobado.
func (h *TableroHandler) Eliminar(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	id, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	if err := h.tableros.Eliminar(principal.UserID, id); err != nil {
		writeServiceError(w, err)
		return
	}
	slog.Info("tablero eliminado", "tablero_id", id, "quien", principal.UserID)
	w.WriteHeader(http.StatusNoContent)
}
