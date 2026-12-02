package handlers

import (
	"net/http"

	"notix/internal/services"
)

type CompartidoHandler struct {
	compartidos *services.CompartidoService
}

func NewCompartidoHandler(compartidos *services.CompartidoService) *CompartidoHandler {
	return &CompartidoHandler{compartidos: compartidos}
}

// Listar atiende GET /tableros/{id}/compartidos: solo el dueño.
func (h *CompartidoHandler) Listar(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	tableroID, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	lista, err := h.compartidos.Listar(principal.UserID, tableroID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, listaRespuestaCompartidos(lista))
}

// Invitar atiende POST /tableros/{id}/compartidos: solo el dueño, por
// correo. La invitación nace activa. 422 sin cuenta, 409 duplicada.
func (h *CompartidoHandler) Invitar(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	tableroID, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	var input InvitarRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	compartido, err := h.compartidos.Invitar(principal.UserID, tableroID, input.Correo)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, nuevaRespuestaCompartido(compartido))
}

// Revocar atiende DELETE /compartidos/{id}: solo el dueño del tablero.
func (h *CompartidoHandler) Revocar(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	id, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	if err := h.compartidos.Revocar(principal.UserID, id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
