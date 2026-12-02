package handlers

import "notix/internal/models"

// ColumnaCreateRequest: POST /tableros/{id}/columnas. El orden lo calcula
// el servidor.
type ColumnaCreateRequest struct {
	Nombre string `json:"nombre"`
}

// ColumnaUpdateRequest: PATCH /columnas/{id}; renombrar y/o reordenar.
type ColumnaUpdateRequest struct {
	Nombre *string `json:"nombre"`
	Orden  *int    `json:"orden"`
}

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
