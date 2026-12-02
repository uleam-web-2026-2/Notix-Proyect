package handlers

import (
	"time"

	"notix/internal/models"
)

// ComentarioCreateRequest: POST /tareas/{id}/comentarios.
type ComentarioCreateRequest struct {
	Texto string `json:"texto"`
}

// ComentarioResponse define los campos de comentario expuestos por HTTP.
type ComentarioResponse struct {
	ID          uint      `json:"id"`
	Texto       string    `json:"texto"`
	TareaID     uint      `json:"tarea_id"`
	AutorID     uint      `json:"autor_id"`
	AutorNombre string    `json:"autor_nombre"`
	Creado      time.Time `json:"creado"`
}

func nuevaRespuestaComentario(c models.Comentario) ComentarioResponse {
	nombre := ""
	if c.Autor.ID != 0 {
		nombre = c.Autor.Nombre
	}
	return ComentarioResponse{
		ID:          c.ID,
		Texto:       c.Texto,
		TareaID:     c.TareaID,
		AutorID:     c.AutorID,
		AutorNombre: nombre,
		Creado:      c.Creado,
	}
}

func listaRespuestaComentarios(cs []models.Comentario) []ComentarioResponse {
	out := make([]ComentarioResponse, 0, len(cs))
	for _, c := range cs {
		out = append(out, nuevaRespuestaComentario(c))
	}
	return out
}
