package handlers

import (
	"time"

	"notix/internal/models"
)

// ComentarioResponse define los campos de Comentario expuestos por HTTP.
type ComentarioResponse struct {
	ID      uint      `json:"id"`
	Texto   string    `json:"texto"`
	TareaID uint      `json:"tarea_id"`
	AutorID uint      `json:"autor_id"`
	Creado  time.Time `json:"creado"`
}

func nuevaRespuestaComentario(c models.Comentario) ComentarioResponse {
	return ComentarioResponse{
		ID:      c.ID,
		Texto:   c.Texto,
		TareaID: c.TareaID,
		AutorID: c.AutorID,
		Creado:  c.Creado,
	}
}

func listaRespuestaComentarios(cs []models.Comentario) []ComentarioResponse {
	out := make([]ComentarioResponse, 0, len(cs))
	for _, c := range cs {
		out = append(out, nuevaRespuestaComentario(c))
	}
	return out
}

// CrearComentarioRequest recoge los datos de POST /tareas/{id}/comentarios.
type CrearComentarioRequest struct {
	Texto string `json:"texto"`
}
