package services

import (
	"fmt"
	"unicode/utf8"

	"notix/internal/models"
)

const nombreColumnaMax = 100

// ColumnaRepository es lo que ColumnaService necesita.
type ColumnaRepository interface {
	// Buscar busca una columna con su tablero.
	Buscar(id uint) (models.Columna, error)
	// ListarPorTablero devuelve las columnas de un tablero, ordenadas.
	ListarPorTablero(tableroID uint) ([]models.Columna, error)
	// SiguienteOrden devuelve el orden que sigue en el tablero.
	SiguienteOrden(tableroID uint) (int, error)
	// Crear guarda la columna nueva.
	Crear(c *models.Columna) error
	// Actualizar cambia nombre y/o orden.
	Actualizar(id uint, nombre *string, orden *int) error
	// EliminarConTareas borra la columna con sus tareas y comentarios, en
	// una transacción.
	EliminarConTareas(id uint) error
}

type ColumnaService struct {
	columnas ColumnaRepository
	access   BoardAccessRepository
}

func NewColumnaService(columnas ColumnaRepository, access BoardAccessRepository) *ColumnaService {
	return &ColumnaService{columnas: columnas, access: access}
}

// Listar: dueño o colaborador activo del tablero.
func (s *ColumnaService) Listar(userID, tableroID uint) ([]models.Columna, error) {
	permitido, err := s.access.IsUserOnBoard(userID, tableroID)
	if err != nil {
		return nil, err
	}
	if !permitido {
		return nil, ErrForbidden
	}
	return s.columnas.ListarPorTablero(tableroID)
}

// Ver: dueño o colaborador activo del tablero de la columna.
func (s *ColumnaService) Ver(userID, columnaID uint) (models.Columna, error) {
	columna, err := s.columnas.Buscar(columnaID)
	if err != nil {
		return models.Columna{}, err
	}
	permitido, err := s.access.IsUserOnBoard(userID, columna.TableroID)
	if err != nil {
		return models.Columna{}, err
	}
	if !permitido {
		return models.Columna{}, ErrForbidden
	}
	return columna, nil
}

// Crear: solo el dueño del tablero. El orden lo calcula el servidor.
func (s *ColumnaService) Crear(userID uint, tableroID uint, nombre string) (models.Columna, error) {
	rol, err := s.access.RoleForBoard(userID, tableroID)
	if err != nil {
		return models.Columna{}, err
	}
	if rol != models.RolPropietario {
		return models.Columna{}, ErrForbidden
	}
	if utf8.RuneCountInString(nombre) < 1 || utf8.RuneCountInString(nombre) > nombreColumnaMax {
		return models.Columna{}, fmt.Errorf("%w: el nombre de la columna es obligatorio y de hasta %d letras", ErrInvalidInput, nombreColumnaMax)
	}
	orden, err := s.columnas.SiguienteOrden(tableroID)
	if err != nil {
		return models.Columna{}, err
	}
	c := models.Columna{Nombre: nombre, Orden: orden, TableroID: tableroID}
	if err := s.columnas.Crear(&c); err != nil {
		return models.Columna{}, err
	}
	return c, nil
}

// Actualizar (renombrar u ordenar): solo el dueño del tablero.
func (s *ColumnaService) Actualizar(userID, columnaID uint, nombre *string, orden *int) error {
	columna, err := s.columnas.Buscar(columnaID)
	if err != nil {
		return err
	}
	rol, err := s.access.RoleForBoard(userID, columna.TableroID)
	if err != nil {
		return err
	}
	if rol != models.RolPropietario {
		return ErrForbidden
	}
	if nombre == nil && orden == nil {
		return fmt.Errorf("%w: envíe nombre o orden", ErrNadaQueActualizar)
	}
	if nombre != nil && (utf8.RuneCountInString(*nombre) < 1 || utf8.RuneCountInString(*nombre) > nombreColumnaMax) {
		return fmt.Errorf("%w: el nombre de la columna es obligatorio y de hasta %d letras", ErrInvalidInput, nombreColumnaMax)
	}
	if orden != nil && *orden < 1 {
		return fmt.Errorf("%w: el orden debe ser 1 o más", ErrInvalidInput)
	}
	return s.columnas.Actualizar(columnaID, nombre, orden)
}

// Eliminar: solo el dueño del tablero. Borra también las tareas de la
// columna y sus comentarios.
func (s *ColumnaService) Eliminar(userID, columnaID uint) error {
	columna, err := s.columnas.Buscar(columnaID)
	if err != nil {
		return err
	}
	rol, err := s.access.RoleForBoard(userID, columna.TableroID)
	if err != nil {
		return err
	}
	if rol != models.RolPropietario {
		return ErrForbidden
	}
	return s.columnas.EliminarConTareas(columnaID)
}
