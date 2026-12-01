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

// RegistroRequest recoge los datos de POST /registro.
type RegistroRequest struct {
	Nombre          string `json:"nombre"`
	Correo          string `json:"correo"`
	Clave           string `json:"clave"`
	Origen          string `json:"origen"`           // valor de ?ref=; vacío si no llegó por enlace
	AceptaContacto  bool   `json:"acepta_contacto"`  // casilla opcional
}
