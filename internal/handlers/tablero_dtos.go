package handlers

import (
	"time"

	"notix/internal/models"
	"notix/internal/services"
)

// TableroCreateRequest: POST /tableros solo acepta titulo y descripcion.
// Nunca plan (lo pone el servidor) ni creador_id (sale del token).
type TableroCreateRequest struct {
	Titulo      string `json:"titulo"`
	Descripcion string `json:"descripcion"`
}

// TableroUpdateRequest: PATCH /tableros/{id}; los dos opcionales, pero al
// menos uno.
type TableroUpdateRequest struct {
	Titulo      *string `json:"titulo"`
	Descripcion *string `json:"descripcion"`
}

// TableroResponse: el plan y el fin del periodo gratuito (calculado, solo
// informativo; nulo si ya es pro).
type TableroResponse struct {
	ID          uint       `json:"id"`
	Titulo      string     `json:"titulo"`
	Descripcion string     `json:"descripcion"`
	Plan        string     `json:"plan"`
	PruebaHasta *time.Time `json:"prueba_hasta"`
	CreadorID   uint       `json:"creador_id"`
	Creado      time.Time  `json:"creado"`
}

func nuevaRespuestaTablero(t models.Tablero) TableroResponse {
	return TableroResponse{
		ID:          t.ID,
		Titulo:      t.Titulo,
		Descripcion: t.Descripcion,
		Plan:        t.Plan,
		PruebaHasta: services.PruebaHasta(t),
		CreadorID:   t.CreadorID,
		Creado:      t.Creado,
	}
}

func listaRespuestaTableros(ts []models.Tablero) []TableroResponse {
	out := make([]TableroResponse, 0, len(ts))
	for _, t := range ts {
		out = append(out, nuevaRespuestaTablero(t))
	}
	return out
}
