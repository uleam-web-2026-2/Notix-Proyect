package services

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"notix/internal/models"
	"notix/internal/services/negocio"
)

var (
	ErrForbidden         = errors.New("forbidden")
	ErrInvalidInput      = errors.New("invalid input")
	ErrInvalidTransition = errors.New("invalid state transition")
)

type TareaService struct {
	tasks    TareaRepository
	access   BoardAccessRepository
	avisos   Avisador
	escritor TareaEscritorRepository
}

type Aviso struct {
	Tipo   string `json:"tipo"`
	ID     uint   `json:"id"`
	Estado string `json:"estado,omitempty"`
}

type Avisador interface {
	Enviar(quien string, aviso Aviso)
	AvisarCreacion(creadorID, registroID uint)
}

func NewTareaService(tasks TareaRepository, access BoardAccessRepository) *TareaService {
	return &TareaService{tasks: tasks, access: access}
}

func (s *TareaService) AvisarCon(avisos Avisador) {
	s.avisos = avisos
}

func (s *TareaService) ListByBoard(userID, boardID uint) ([]models.Tarea, error) {
	allowed, err := s.access.IsUserOnBoard(userID, boardID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrForbidden
	}
	return s.tasks.ListByBoard(boardID)
}

func (s *TareaService) Find(userID, taskID uint) (models.Tarea, error) {
	task, err := s.tasks.FindByID(taskID)
	if err != nil {
		return models.Tarea{}, err
	}
	allowed, err := s.access.IsUserOnBoard(userID, task.Columna.TableroID)
	if err != nil {
		return models.Tarea{}, err
	}
	if !allowed {
		return models.Tarea{}, ErrForbidden
	}
	return task, nil
}

func (s *TareaService) Create(userID, columnID uint, title, content, prioridad string, fechaLimite *time.Time) (models.Tarea, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 150 {
		return models.Tarea{}, fmt.Errorf("%w: titulo is required and must be at most 150 characters", ErrInvalidInput)
	}
	if columnID == 0 {
		return models.Tarea{}, fmt.Errorf("%w: columna_id must be a positive integer", ErrInvalidInput)
	}
	if utf8.RuneCountInString(content) > 5000 {
		return models.Tarea{}, fmt.Errorf("%w: contenido must be at most 5000 characters", ErrInvalidInput)
	}
	if prioridad == "" {
		prioridad = "media"
	}
	if prioridad != "baja" && prioridad != "media" && prioridad != "alta" {
		return models.Tarea{}, fmt.Errorf("%w: prioridad debe ser baja, media o alta", ErrInvalidInput)
	}

	column, err := s.tasks.FindColumn(columnID)
	if err != nil {
		return models.Tarea{}, err
	}
	allowed, err := s.access.IsUserOnBoard(userID, column.TableroID)
	if err != nil {
		return models.Tarea{}, err
	}
	if !allowed {
		return models.Tarea{}, ErrForbidden
	}

	task := models.Tarea{
		Titulo:      title,
		Contenido:   content,
		Estado:      models.EstadoPendiente,
		Prioridad:   prioridad,
		FechaLimite: fechaLimite,
		ColumnaID:   columnID,
		CreadorID:   userID,
	}
	if err := s.tasks.Create(&task); err != nil {
		return models.Tarea{}, err
	}
	created, err := s.tasks.FindByID(task.ID)
	if err != nil {
		return models.Tarea{}, err
	}
	if s.avisos != nil {
		s.avisos.AvisarCreacion(userID, created.ID)
	}
	return created, nil
}

func (s *TareaService) ChangeState(userID, taskID uint, target string) (models.Tarea, error) {
	return s.ChangeStateAndColumn(userID, taskID, target, nil)
}

// ChangeStateAndColumn valida el cambio de estado y, si se indica, mueve la
// tarea a una columna del mismo tablero en una sola operación de persistencia.
func (s *TareaService) ChangeStateAndColumn(userID, taskID uint, target string, columnID *uint) (models.Tarea, error) {
	task, err := s.tasks.FindByID(taskID)
	if err != nil {
		return models.Tarea{}, err
	}
	role, err := s.access.RoleForBoard(userID, task.Columna.TableroID)
	if err != nil {
		return models.Tarea{}, err
	}
	if role != models.RolPropietario {
		return models.Tarea{}, ErrForbidden
	}
	if !validTransition(task.Estado, target) {
		return models.Tarea{}, fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, task.Estado, target)
	}
	if columnID == nil {
		err = s.tasks.UpdateState(task.ID, task.Estado, target)
	} else {
		column, findErr := s.tasks.FindColumn(*columnID)
		if findErr != nil {
			return models.Tarea{}, findErr
		}
		if column.TableroID != task.Columna.TableroID {
			return models.Tarea{}, fmt.Errorf("%w: la columna pertenece a otro tablero", ErrInvalidInput)
		}
		updater, ok := s.tasks.(interface {
			UpdateStateAndColumn(id uint, from, to string, columnID uint) error
		})
		if !ok {
			return models.Tarea{}, fmt.Errorf("repositorio no admite cambio atómico de estado y columna")
		}
		err = updater.UpdateStateAndColumn(task.ID, task.Estado, target, *columnID)
	}
	if err != nil {
		return models.Tarea{}, err
	}
	if s.avisos != nil {
		s.avisos.Enviar(fmt.Sprint(task.CreadorID), Aviso{Tipo: "estado_cambiado", ID: task.ID, Estado: target})
	}
	return s.tasks.FindByID(task.ID)
}

// ── Hito 3: métodos que reciben Quien ────────────────────────────────────────
// Estos cuatro métodos son la misma lógica que los de arriba, pero reciben
// Quien en lugar de userID uint. Los usa el servidor MCP (otra puerta al mismo
// negocio). Los manejadores HTTP siguen usando los métodos anteriores.

// ListarParaQuien lista las tareas de un tablero para la persona dada.
// La regla de acceso (IsUserOnBoard) la aplica ListByBoard de siempre.
func (s *TareaService) ListarParaQuien(q Quien, boardID uint) ([]models.Tarea, error) {
	return s.ListByBoard(q.ID, boardID)
}

// VerParaQuien devuelve una tarea si la persona tiene acceso al tablero.
// ErrForbidden (403) si no pertenece al tablero.
func (s *TareaService) VerParaQuien(q Quien, taskID uint) (models.Tarea, error) {
	return s.Find(q.ID, taskID)
}

// CrearPorQuien crea una tarea a nombre de la persona que la pide.
// El servicio ignora cualquier creador_id que venga en el pedido y usa q.ID.
func (s *TareaService) CrearPorQuien(q Quien, columnID uint, title, content, prioridad string, fechaLimite *time.Time) (models.Tarea, error) {
	return s.Create(q.ID, columnID, title, content, prioridad, fechaLimite)
}

// MoverParaQuien cambia el estado de una tarea.
// ErrForbidden (403) si la persona no es propietaria del tablero.
// ErrInvalidTransition (422) si la transición no está permitida.
func (s *TareaService) MoverParaQuien(q Quien, taskID uint, target string) (models.Tarea, error) {
	return s.ChangeState(q.ID, taskID, target)
}

func (s *TareaService) CambiarEstadoYColumnaParaQuien(q Quien, taskID uint, target string, columnID *uint) (models.Tarea, error) {
	return s.ChangeStateAndColumn(q.ID, taskID, target, columnID)
}

// ─────────────────────────────────────────────────────────────────────────────

// validTransition conserva su firma para que TestValidTransition siga intacto.
// La lógica real vive en negocio.EsValida; agregar un estado nuevo no toca
// este archivo.
func validTransition(from, to string) bool {
	return negocio.EsValida(from, to)
}
