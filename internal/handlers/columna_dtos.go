package handlers

import "notix/internal/models"

// ColumnaResponse define los campos de columna expuestos por HTTP.
type ColumnaResponse struct {
	ID        uint   `json:"id"`
	Nombre    string `json:"nombre"`
	Orden     int    `json:"orden"`
	TableroID uint   `json:"tablero_id"`
}

func nuevaRespuestaColumna(c models.Columna) ColumnaResponse {
	return ColumnaResponse{
		ID:        c.ID,
		Nombre:    c.Nombre,
		Orden:     c.Orden,
		TableroID: c.TableroID,
	}
}

func listaRespuestaColumnas(cols []models.Columna) []ColumnaResponse {
	out := make([]ColumnaResponse, 0, len(cols))
	for _, c := range cols {
		out = append(out, nuevaRespuestaColumna(c))
	}
	return out
}

// CrearColumnaRequest recoge los datos de POST /tableros/{id}/columnas.
type CrearColumnaRequest struct {
	Nombre string `json:"nombre"`
	Orden  int    `json:"orden"`
}

// ActualizarColumnaRequest recoge los datos de PATCH /columnas/{id}.
type ActualizarColumnaRequest struct {
	Nombre *string `json:"nombre"`
	Orden  *int    `json:"orden"`
}
