package handlers

import "notix/internal/models"

// CompartidoResponse define los campos de TableroCompartido expuestos por
// HTTP. El nombre del invitado sí; su correo no hace falta (el dueño lo
// escribió él mismo).
type CompartidoResponse struct {
	ID               uint   `json:"id"`
	TableroID        uint   `json:"tablero_id"`
	UsuarioID        uint   `json:"usuario_id"`
	UsuarioNombre    string `json:"usuario_nombre"`
	RolEnTablero     string `json:"rol_en_tablero"`
	EstadoInvitacion string `json:"estado_invitacion"`
}

func nuevaRespuestaCompartido(c models.TableroCompartido) CompartidoResponse {
	nombre := ""
	if c.Usuario.ID != 0 {
		nombre = c.Usuario.Nombre
	}
	return CompartidoResponse{
		ID:               c.ID,
		TableroID:        c.TableroID,
		UsuarioID:        c.UsuarioID,
		UsuarioNombre:    nombre,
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

// InvitarRequest: la persona se identifica por correo.
type InvitarRequest struct {
	Correo string `json:"correo"`
}
