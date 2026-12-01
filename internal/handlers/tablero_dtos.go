package handlers

import "notix/internal/models"

// TableroResponse define los campos de tablero expuestos por HTTP.
type TableroResponse struct {
	ID          uint   `json:"id"`
	Titulo      string `json:"titulo"`
	Descripcion string `json:"descripcion"`
	Plan        string `json:"plan"`
	CreadorID   uint   `json:"creador_id"`
}

func nuevaRespuestaTablero(t models.Tablero) TableroResponse {
	return TableroResponse{
		ID:          t.ID,
		Titulo:      t.Titulo,
		Descripcion: t.Descripcion,
		Plan:        t.Plan,
		CreadorID:   t.CreadorID,
	}
}

func listaRespuestaTableros(tableros []models.Tablero) []TableroResponse {
	out := make([]TableroResponse, 0, len(tableros))
	for _, t := range tableros {
		out = append(out, nuevaRespuestaTablero(t))
	}
	return out
}

// CrearTableroRequest recoge los datos del cuerpo de POST /tableros.
type CrearTableroRequest struct {
	Titulo      string `json:"titulo"`
	Descripcion string `json:"descripcion"`
}

// ActualizarTableroRequest recoge los datos de PATCH /tableros/{id}.
type ActualizarTableroRequest struct {
	Titulo      *string `json:"titulo"`
	Descripcion *string `json:"descripcion"`
}
