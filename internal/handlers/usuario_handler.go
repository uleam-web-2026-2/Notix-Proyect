package handlers

import (
	"net/http"

	"notix/internal/services"
)

type UsuarioHandler struct {
	usuarios *services.UsuarioService
}

func NewUsuarioHandler(usuarios *services.UsuarioService) *UsuarioHandler {
	return &UsuarioHandler{usuarios: usuarios}
}

// Ver atiende GET /usuarios/{id}: uno mismo, o quien comparte tablero con
// la persona. El correo solo para uno mismo. Otro caso: 403 (nunca 404).
func (h *UsuarioHandler) Ver(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalO401(w, r)
	if !ok {
		return
	}
	id, ok := parseID(w, r.PathValue("id"), "id")
	if !ok {
		return
	}
	resultado, err := h.usuarios.Ver(principal.UserID, id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	respuesta := map[string]any{
		"id":     resultado.Usuario.ID,
		"nombre": resultado.Usuario.Nombre,
		"creado": resultado.Usuario.Creado,
	}
	if resultado.ConCorreo {
		respuesta["correo"] = resultado.Usuario.Correo
	}
	writeJSON(w, http.StatusOK, respuesta)
}
