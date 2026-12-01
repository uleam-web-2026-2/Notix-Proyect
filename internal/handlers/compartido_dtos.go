package handlers

import "notix/internal/models"

// CompartidoResponse define los campos de TableroCompartido expuestos por HTTP.
type CompartidoResponse struct {
	ID               uint   `json:"id"`
	TableroID        uint   `json:"tablero_id"`
	UsuarioID        uint   `json:"usuario_id"`
	RolEnTablero     string `json:"rol_en_tablero"`
	EstadoInvitacion string `json:"estado_invitacion"`
}

func nuevaRespuestaCompartido(c models.TableroCompartido) CompartidoResponse {
	return CompartidoResponse{
		ID:               c.ID,
		TableroID:        c.TableroID,
		UsuarioID:        c.UsuarioID,
		RolEnTablero:     c.RolEnTablero,
		EstadoInvitacion: c.EstadoInvitacion,
	}
}

func listaRespuestaCompartidos(cs []models.TableroCompartido) []CompartidoResponse {
	out := make([]CompartidoResponse, 0, len(cs))
	for _, c := range cs {
		out = append(out, nuevaRespuestaCompartido(c))
	}
	return out
}

// InvitarRequest recoge los datos de POST /tableros/{id}/compartidos.
type InvitarRequest struct {
	UsuarioID uint `json:"usuario_id"`
}
