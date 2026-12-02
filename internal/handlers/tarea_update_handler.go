package handlers

import (
	"net/http"
	"time"

	"notix/internal/services"
)

// TareaUpdateRequest: lo que PATCH /tareas/{id} acepta. NO incluye estado
// (DisallowUnknownFields lo rechaza con 400): el estado solo cambia por
// /tareas/{id}/estado, del propietario del tablero.
type TareaUpdateRequest struct {
	Titulo      *string    `json:"titulo"`
	Contenido   *string    `json:"contenido"`
	Prioridad   *string    `json:"prioridad"`
	FechaLimite *time.Time `json:"fecha_limite"`
	ColumnaID   *uint      `json:"columna_id"`
}

func (p TareaUpdateRequest) aEntrada() services.EntradaTarea {
	return services.EntradaTarea{
		Titulo:      p.Titulo,
		Contenido:   p.Contenido,
		Prioridad:   p.Prioridad,
		FechaLimite: p.FechaLimite,
		ColumnaID:   p.ColumnaID,
	}
}

// Actualizar atiende PATCH /tareas/{id}: el dueño del tablero edita
// cualquiera; el colaborador, solo las tareas que él creó. Mover de
// columna (columna_id, del mismo tablero) no cambia el estado.
func (h *TareaHandler) Actualizar(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	id, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	var input TareaUpdateRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	tarea, err := h.tasks.Actualizar(principal.UserID, id, input.aEntrada())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, nuevaRespuesta(tarea))
}

// Eliminar atiende DELETE /tareas/{id}: el dueño del tablero borra
// cualquiera; el colaborador, solo las suyas. Nunca una ajena (403).
func (h *TareaHandler) Eliminar(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	id, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	if err := h.tasks.Eliminar(principal.UserID, id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
