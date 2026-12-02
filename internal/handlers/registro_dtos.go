package handlers

import (
	"time"

	"notix/internal/services"
)

// RegistroRequest es el cuerpo de POST /registro. Sin cédula ni datos extra:
// solo lo que el producto necesita. llegada_en la guarda el cliente cuando ve
// ?ref= por primera vez; el servidor la valida y, si no sirve, usa el
// momento del registro. acepta_contacto responde la pregunta
// «¿Podemos escribirte para una pregunta corta sobre tu experiencia?».
type RegistroRequest struct {
	Nombre         string `json:"nombre"`
	Correo         string `json:"correo"`
	Clave          string `json:"clave"`
	Ref            string `json:"ref,omitempty"`
	LlegadaEn      string `json:"llegada_en,omitempty"`
	AceptaContacto bool   `json:"acepta_contacto,omitempty"`
}

// RegistroResponse: los datos del usuario nuevo, sin la clave ni su hash.
// No incluye token: el cliente inicia sesión después con POST /login.
type RegistroResponse struct {
	ID             uint   `json:"id"`
	Nombre         string `json:"nombre"`
	Correo         string `json:"correo"`
	Rol            string `json:"rol"`
	Origen         string `json:"origen"`
	AceptaContacto bool   `json:"acepta_contacto"`
}

func aRespuestaRegistro(resultado services.ResultadoRegistro) RegistroResponse {
	return RegistroResponse{
		ID:             resultado.Usuario.ID,
		Nombre:         resultado.Usuario.Nombre,
		Correo:         resultado.Usuario.Correo,
		Rol:            resultado.Rol,
		Origen:         resultado.Origen,
		AceptaContacto: resultado.AceptaContacto,
	}
}

// parseLlegada lee llegada_en como RFC3339. Si no viene o no se puede leer,
// devuelve nil: el servicio usará el momento del registro.
func parseLlegada(texto string) *time.Time {
	if texto == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, texto)
	if err != nil {
		return nil
	}
	return &t
}
