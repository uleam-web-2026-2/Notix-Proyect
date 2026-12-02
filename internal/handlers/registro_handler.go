package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"notix/internal/services"
)

type RegistroHandler struct {
	registro *services.RegistroService
}

func NewRegistroHandler(registro *services.RegistroService) *RegistroHandler {
	return &RegistroHandler{registro: registro}
}

// Registrar atiende POST /registro. No exige token y no devuelve token:
// /login sigue siendo el único lugar que emite sesión. Responde 201 con los
// datos del usuario (sin la clave), 422 si los datos no sirven y 409 si el
// correo ya tiene cuenta.
func (h *RegistroHandler) Registrar(w http.ResponseWriter, r *http.Request) {
	var input RegistroRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	resultado, err := h.registro.Registrar(services.RegistroInput{
		Nombre:         input.Nombre,
		Correo:         input.Correo,
		Clave:          input.Clave,
		Origen:         input.Ref,
		Llegada:        parseLlegada(input.LlegadaEn),
		AceptaContacto: input.AceptaContacto,
	})
	switch {
	case err == nil:
	case errors.Is(err, services.ErrInvalidInput):
		writeJSON(w, http.StatusUnprocessableEntity, errorBody{Error: errorDetail{Code: "validation_error", Message: err.Error()}})
		return
	case errors.Is(err, services.ErrCorreoDuplicado):
		writeJSON(w, http.StatusConflict, errorBody{Error: errorDetail{Code: "correo_duplicado", Message: "Ese correo ya tiene una cuenta. Inicie sesión."}})
		return
	default:
		writeServiceError(w, err)
		return
	}

	slog.Info("registro creado",
		"usuario_id", resultado.Usuario.ID,
		"origen", resultado.Origen,
		"acepta_contacto", resultado.AceptaContacto,
	)
	writeJSON(w, http.StatusCreated, aRespuestaRegistro(resultado))
}
