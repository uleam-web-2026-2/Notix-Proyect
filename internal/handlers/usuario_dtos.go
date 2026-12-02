package handlers

import (
	"time"

	"notix/internal/models"
)

// UsuarioResponse define los campos de Usuario expuestos por HTTP.
// Nunca incluye clave ni hash.
type UsuarioResponse struct {
	ID     uint      `json:"id"`
	Nombre string    `json:"nombre"`
	Correo string    `json:"correo"`
	Creado time.Time `json:"creado"`
}

func nuevaRespuestaUsuario(u models.Usuario) UsuarioResponse {
	return UsuarioResponse{
		ID:     u.ID,
		Nombre: u.Nombre,
		Correo: u.Correo,
		Creado: u.Creado,
	}
}
