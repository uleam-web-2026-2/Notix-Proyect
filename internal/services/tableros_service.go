package services

import (
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"notix/internal/models"
)

// límites de los tableros.
const (
	tituloTableroMax   = 150
	descripcionMax     = 1000
	PruebaDuracionDias = 10
)

var ErrNadaQueActualizar = errors.New("no envió ningún campo para actualizar")

// ErrPagoEnCurso: el tablero tiene una solicitud de pago pendiente o
// aprobada, así que no se puede borrar.
var ErrPagoEnCurso = errors.New("el tablero ya tiene un pago pendiente o aprobado")

// PruebaHasta calcula el fin del periodo gratuito de un tablero en plan
// prueba: creado + 10 días. Es solo informativo (para el cliente); no
// bloquea nada al vencer. Nulo cuando el plan ya es pro.
func PruebaHasta(t models.Tablero) *time.Time {
	if t.Plan != models.PlanPrueba {
		return nil
	}
	hasta := t.Creado.AddDate(0, 0, PruebaDuracionDias)
	return &hasta
}

// TableroRepository es lo que TableroService necesita para persistir.
type TableroRepository interface {
	// ListarPara devuelve los tableros propios y los compartidos con
	// invitación activa.
	ListarPara(userID uint) ([]models.Tablero, error)
	// Buscar busca un tablero por id (sin datos de permisos).
	Buscar(id uint) (models.Tablero, error)
	// Crear guarda un tablero nuevo con plan prueba y su dueño.
	Crear(t *models.Tablero) error
	// Actualizar cambia título y/o descripción.
	Actualizar(id uint, titulo, descripcion *string) error
	// PagoVivo dice si el tablero tiene una solicitud de pago pendiente
	// o aprobada (las rechazadas no cuentan).
	PagoVivo(tableroID uint) (bool, error)
	// EliminarConTodo borra el tablero con sus columnas, tareas,
	// comentarios, invitaciones y solicitudes de pago, en una transacción.
	EliminarConTodo(tableroID uint) error
}

type TableroService struct {
	tabs   TableroRepository
	access BoardAccessRepository
}

func NewTableroService(tabs TableroRepository, access BoardAccessRepository) *TableroService {
	return &TableroService{tabs: tabs, access: access}
}

// Listar: los tableros del usuario más los compartidos con él (activos).
func (s *TableroService) Listar(userID uint) ([]models.Tablero, error) {
	return s.tabs.ListarPara(userID)
}

// Crear: el plan lo decide el servidor (prueba), el dueño es quien pide.
// El cuerpo nunca trae plan.
func (s *TableroService) Crear(userID uint, titulo, descripcion string) (models.Tablero, error) {
	if utf8.RuneCountInString(titulo) < 1 || utf8.RuneCountInString(titulo) > tituloTableroMax {
		return models.Tablero{}, fmt.Errorf("%w: el título es obligatorio y de hasta %d letras", ErrInvalidInput, tituloTableroMax)
	}
	if utf8.RuneCountInString(descripcion) > descripcionMax {
		return models.Tablero{}, fmt.Errorf("%w: la descripción admite hasta %d letras", ErrInvalidInput, descripcionMax)
	}
	t := models.Tablero{
		Titulo:      titulo,
		Descripcion: descripcion,
		Plan:        models.PlanPrueba,
		CreadorID:   userID,
	}
	if err := s.tabs.Crear(&t); err != nil {
		return models.Tablero{}, err
	}
	return t, nil
}

// Ver: dueño o colaborador activo. Otro: 403.
func (s *TableroService) Ver(userID, tableroID uint) (models.Tablero, error) {
	permitido, err := s.access.IsUserOnBoard(userID, tableroID)
	if err != nil {
		return models.Tablero{}, err
	}
	if !permitido {
		return models.Tablero{}, ErrForbidden
	}
	return s.tabs.Buscar(tableroID)
}

// Actualizar: solo el dueño del tablero.
func (s *TableroService) Actualizar(userID, tableroID uint, titulo, descripcion *string) error {
	rol, err := s.access.RoleForBoard(userID, tableroID)
	if err != nil {
		return err
	}
	if rol != models.RolPropietario {
		return ErrForbidden
	}
	if titulo == nil && descripcion == nil {
		return fmt.Errorf("%w: envíe titulo o descripcion", ErrNadaQueActualizar)
	}
	if titulo != nil && (utf8.RuneCountInString(*titulo) < 1 || utf8.RuneCountInString(*titulo) > tituloTableroMax) {
		return fmt.Errorf("%w: el título es obligatorio y de hasta %d letras", ErrInvalidInput, tituloTableroMax)
	}
	if descripcion != nil && utf8.RuneCountInString(*descripcion) > descripcionMax {
		return fmt.Errorf("%w: la descripción admite hasta %d letras", ErrInvalidInput, descripcionMax)
	}
	return s.tabs.Actualizar(tableroID, titulo, descripcion)
}

// Eliminar: solo el dueño. Si hay un pago pendiente o aprobado, 409 y no se
// borra nada. Si no, se borra el tablero con todo (columnas, tareas,
// comentarios, invitaciones y sus solicitudes de pago, incluso las
// rechazadas) en una sola transacción. Los mensajes de la cola no se tocan.
func (s *TableroService) Eliminar(userID, tableroID uint) error {
	rol, err := s.access.RoleForBoard(userID, tableroID)
	if err != nil {
		return err
	}
	if rol != models.RolPropietario {
		return ErrForbidden
	}
	vivo, err := s.tabs.PagoVivo(tableroID)
	if err != nil {
		return err
	}
	if vivo {
		return fmt.Errorf("%w: el tablero tiene un pago pendiente o aprobado", ErrPagoEnCurso)
	}
	return s.tabs.EliminarConTodo(tableroID)
}
