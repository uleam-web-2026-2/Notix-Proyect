package services

import (
	"errors"
	"fmt"
	"strings"

	"notix/internal/models"
	"notix/internal/repository"
)

var ErrCuentaInexistente = errors.New("la persona debe registrarse en Notix antes de poder ser invitada")

// ErrYaInvitado: 409 sin distinguir pendiente o activa.
var ErrYaInvitado = errors.New("esa persona ya comparte este tablero")

// CompartidoRepository es lo que CompartidoService necesita.
type CompartidoRepository interface {
	// PorTablero lista los compartidos activos de un tablero, con el
	// usuario invitado cargado.
	PorTablero(tableroID uint) ([]models.TableroCompartido, error)
	// BuscarCuentaPorCorreo resuelve el id de usuario de una cuenta por su
	// correo. Si no hay cuenta, ErrCuentaInexistente.
	BuscarCuentaPorCorreo(correo string) (uint, error)
	// YaInvitado dice si el usuario ya tiene invitación en el tablero.
	YaInvitado(tableroID, usuarioID uint) (bool, error)
	// Invitar crea la invitación. Nace activa y con rol colaborador:
	// no existe ruta de aceptación.
	Invitar(tableroID, usuarioID uint) (models.TableroCompartido, error)
	// Buscar busca un compartido por id.
	Buscar(id uint) (models.TableroCompartido, error)
	// Revocar elimina el compartido.
	Revocar(id uint) error
}

type CompartidoService struct {
	compartidos CompartidoRepository
	access      BoardAccessRepository
}

func NewCompartidoService(compartidos CompartidoRepository, access BoardAccessRepository) *CompartidoService {
	return &CompartidoService{compartidos: compartidos, access: access}
}

// Listar: solo el dueño del tablero ve quién está invitado.
func (s *CompartidoService) Listar(userID, tableroID uint) ([]models.TableroCompartido, error) {
	rol, err := s.access.RoleForBoard(userID, tableroID)
	if err != nil {
		return nil, err
	}
	if rol != models.RolPropietario {
		return nil, ErrForbidden
	}
	return s.compartidos.PorTablero(tableroID)
}

// Invitar: solo el dueño. La persona se identifica por correo. Sin cuenta:
// 422 con el mismo mensaje para todos los correos. Ya invitada: 409 sin
// distinguir pendiente o activa. La invitación nace ACTIVA (no hay ruta de
// aceptación) con rol colaborador.
func (s *CompartidoService) Invitar(userID, tableroID uint, correo string) (models.TableroCompartido, error) {
	rol, err := s.access.RoleForBoard(userID, tableroID)
	if err != nil {
		return models.TableroCompartido{}, err
	}
	if rol != models.RolPropietario {
		return models.TableroCompartido{}, ErrForbidden
	}
	correo = strings.ToLower(strings.TrimSpace(correo))
	if correo == "" || len(correo) > 254 || !correoValido.MatchString(correo) {
		return models.TableroCompartido{}, fmt.Errorf("%w: el correo no es válido", ErrInvalidInput)
	}
	invitadoID, err := s.compartidos.BuscarCuentaPorCorreo(correo)
	if err != nil {
		if errors.Is(err, repository.ErrCuentaSinRegistro) {
			return models.TableroCompartido{}, ErrCuentaInexistente
		}
		return models.TableroCompartido{}, err
	}
	// No se puede invitar a uno mismo: el dueño ya es propietario.
	if invitadoID == userID {
		return models.TableroCompartido{}, fmt.Errorf("%w: no puedes invitarte a ti mismo", ErrInvalidInput)
	}
	ya, err := s.compartidos.YaInvitado(tableroID, invitadoID)
	if err != nil {
		return models.TableroCompartido{}, err
	}
	if ya {
		return models.TableroCompartido{}, ErrYaInvitado
	}
	return s.compartidos.Invitar(tableroID, invitadoID)
}

// Revocar: solo el dueño del tablero al que pertenece el compartido.
func (s *CompartidoService) Revocar(userID, compartidoID uint) error {
	compartido, err := s.compartidos.Buscar(compartidoID)
	if err != nil {
		return err
	}
	rol, err := s.access.RoleForBoard(userID, compartido.TableroID)
	if err != nil {
		return err
	}
	if rol != models.RolPropietario {
		return ErrForbidden
	}
	return s.compartidos.Revocar(compartidoID)
}
