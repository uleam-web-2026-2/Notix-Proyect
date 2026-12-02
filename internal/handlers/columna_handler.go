package handlers

import (
	"net/http"

	"notix/internal/services"
)

type ColumnaHandler struct {
	columnas *services.ColumnaService
	tableros *services.TableroService
}

func NewColumnaHandler(columnas *services.ColumnaService) *ColumnaHandler {
	return &ColumnaHandler{columnas: columnas}
}

// Listar atiende GET /tableros/{id}/columnas: dueño o colaborador activo.
func (h *ColumnaHandler) Listar(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	tableroID, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	cols, err := h.columnas.Listar(principal.UserID, tableroID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	out := make([]ColumnaResponse, 0, len(cols))
	for _, c := range cols {
		out = append(out, nuevaRespuestaColumna(c))
	}
	writeJSON(w, http.StatusOK, out)
}

// Crear atiende POST /tableros/{id}/columnas: solo el dueño.
func (h *ColumnaHandler) Crear(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	tableroID, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	var input ColumnaCreateRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	columna, err := h.columnas.Crear(principal.UserID, tableroID, input.Nombre)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, nuevaRespuestaColumna(columna))
}

// Actualizar atiende PATCH /columnas/{id}: renombrar u ordenar. Solo el
// dueño.
func (h *ColumnaHandler) Actualizar(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	id, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	var input ColumnaUpdateRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	if err := h.columnas.Actualizar(principal.UserID, id, input.Nombre, input.Orden); err != nil {
		writeServiceError(w, err)
		return
	}
	columna, err := h.columnas.Ver(principal.UserID, id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, nuevaRespuestaColumna(columna))
}

// Eliminar atiende DELETE /columnas/{id}: solo el dueño. Borra la columna
// con sus tareas y comentarios.
func (h *ColumnaHandler) Eliminar(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	id, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	if err := h.columnas.Eliminar(principal.UserID, id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
