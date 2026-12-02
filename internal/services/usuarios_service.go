package services

import (
	"notix/internal/models"
)

// UsuarioRepository es lo que UsuarioService necesita.
type UsuarioRepository interface {
	// BuscarPorID busca el usuario (nombre, correo, creado).
	BuscarPorID(id uint) (models.Usuario, error)
	// CompartenTablero dice si dos usuarios comparten al menos un tablero
	// (uno dueño o invitado activo, el otro también).
	CompartenTablero(a, b uint) (bool, error)
}

type UsuarioService struct {
	usuarios UsuarioRepository
}

func NewUsuarioService(usuarios UsuarioRepository) *UsuarioService {
	return &UsuarioService{usuarios: usuarios}
}

// ResultadoUsuario: el correo solo se entrega a uno mismo. A quien comparte
// tablero se le ven id, nombre y creado, nada más.
type ResultadoUsuario struct {
	Usuario   models.Usuario
	ConCorreo bool
}

// Ver: uno mismo, siempre. Quien comparte tablero con la persona, sin su
// correo. Nadie más: 403 (nunca 404, para no delatar si el usuario existe).
func (s *UsuarioService) Ver(quienPide, id uint) (ResultadoUsuario, error) {
	if quienPide == id {
		u, err := s.usuarios.BuscarPorID(id)
		if err != nil {
			return ResultadoUsuario{}, err
		}
		return ResultadoUsuario{Usuario: u, ConCorreo: true}, nil
	}
	comparten, err := s.usuarios.CompartenTablero(quienPide, id)
	if err != nil {
		return ResultadoUsuario{}, err
	}
	if !comparten {
		return ResultadoUsuario{}, ErrForbidden
	}
	u, err := s.usuarios.BuscarPorID(id)
	if err != nil {
		return ResultadoUsuario{}, err
	}
	return ResultadoUsuario{Usuario: u, ConCorreo: false}, nil
}
