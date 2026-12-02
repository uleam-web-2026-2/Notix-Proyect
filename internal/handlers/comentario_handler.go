package handlers

import (
	"net/http"

	"notix/internal/services"
)

type ComentarioHandler struct {
	comentarios *services.ComentarioService
}

func NewComentarioHandler(comentarios *services.ComentarioService) *ComentarioHandler {
	return &ComentarioHandler{comentarios: comentarios}
}

// Listar atiende GET /tareas/{id}/comentarios: miembros del tablero.
func (h *ComentarioHandler) Listar(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	tareaID, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	lista, err := h.comentarios.Listar(principal.UserID, tareaID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, listaRespuestaComentarios(lista))
}

// Crear atiende POST /tareas/{id}/comentarios: miembros del tablero. El
// autor sale del token.
func (h *ComentarioHandler) Crear(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	tareaID, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	var input ComentarioCreateRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	comentario, err := h.comentarios.Crear(principal.UserID, tareaID, input.Texto)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, nuevaRespuestaComentario(comentario))
}
