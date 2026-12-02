package services

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"notix/internal/models"
)

// TareaEscritorRepository guarda los cambios de edición y borrado de
// tareas. Va aparte de TareaRepository para no obligar a todos sus
// implementaciones (y sus pruebas) a crecer.
type TareaEscritorRepository interface {
	// Actualizar persiste los campos editables de la tarea.
	Actualizar(t *models.Tarea) error
	// Eliminar borra la tarea con sus comentarios.
	Eliminar(id uint) error
}

// EntradaTarea es lo que PATCH /tareas/{id} acepta. Nota: NO incluye
// estado: cambiar el estado sigue siendo /tareas/{id}/estado, solo del
// propietario del tablero. El cuerpo que mande "estado" da 400 por
// DisallowUnknownFields.
type EntradaTarea struct {
	Titulo      *string
	Contenido   *string
	Prioridad   *string
	FechaLimite *time.Time
	ColumnaID   *uint
}

// EscritorCon conecta el repositorio de escritura de tareas.
func (s *TareaService) EscritorCon(escritor TareaEscritorRepository) {
	s.escritor = escritor
}

func (s *TareaService) escritorListo() (TareaEscritorRepository, error) {
	if s.escritor == nil {
		return nil, fmt.Errorf("repositorio de escritura de tareas sin configurar")
	}
	return s.escritor, nil
}

// puedeEditarTarea: el dueño del tablero edita cualquier tarea; el
// colaborador solo las que él creó (y siendo miembro del tablero).
func (s *TareaService) puedeEditarTarea(userID uint, tarea models.Tarea) (bool, error) {
	rol, err := s.access.RoleForBoard(userID, tarea.Columna.TableroID)
	if err != nil {
		return false, err
	}
	if rol == models.RolPropietario {
		return true, nil
	}
	if rol == models.RolColaborador && tarea.CreadorID == userID {
		return true, nil
	}
	return false, nil
}

// Actualizar edita título, contenido, prioridad, fecha límite o mueve la
// tarea a otra columna del MISMO tablero. Mover de columna no cambia el
// estado: son campos independientes y el estado solo se toca por
// /tareas/{id}/estado.
func (s *TareaService) Actualizar(userID, tareaID uint, in EntradaTarea) (models.Tarea, error) {
	escritor, err := s.escritorListo()
	if err != nil {
		return models.Tarea{}, err
	}
	tarea, err := s.tasks.FindByID(tareaID)
	if err != nil {
		return models.Tarea{}, err
	}
	puede, err := s.puedeEditarTarea(userID, tarea)
	if err != nil {
		return models.Tarea{}, err
	}
	if !puede {
		return models.Tarea{}, ErrForbidden
	}
	if in.Titulo == nil && in.Contenido == nil && in.Prioridad == nil && in.FechaLimite == nil && in.ColumnaID == nil {
		return models.Tarea{}, fmt.Errorf("%w: envíe titulo, contenido, prioridad, fecha_limite o columna_id", ErrNadaQueActualizar)
	}
	if in.Titulo != nil {
		t := strings.TrimSpace(*in.Titulo)
		if t == "" || utf8.RuneCountInString(t) > 150 {
			return models.Tarea{}, fmt.Errorf("%w: el título es obligatorio y de hasta 150 letras", ErrInvalidInput)
		}
		tarea.Titulo = t
	}
	if in.Contenido != nil && utf8.RuneCountInString(*in.Contenido) > 5000 {
		return models.Tarea{}, fmt.Errorf("%w: el contenido admite hasta 5000 letras", ErrInvalidInput)
	}
	if in.Contenido != nil {
		tarea.Contenido = *in.Contenido
	}
	if in.Prioridad != nil {
		if *in.Prioridad != "baja" && *in.Prioridad != "media" && *in.Prioridad != "alta" {
			return models.Tarea{}, fmt.Errorf("%w: prioridad debe ser baja, media o alta", ErrInvalidInput)
		}
		tarea.Prioridad = *in.Prioridad
	}
	if in.FechaLimite != nil {
		tarea.FechaLimite = in.FechaLimite
	}
	if in.ColumnaID != nil {
		columna, err := s.tasks.FindColumn(*in.ColumnaID)
		if err != nil {
			return models.Tarea{}, err
		}
		if columna.TableroID != tarea.Columna.TableroID {
			return models.Tarea{}, fmt.Errorf("%w: la columna pertenece a otro tablero", ErrInvalidInput)
		}
		tarea.ColumnaID = *in.ColumnaID
	}
	if err := escritor.Actualizar(&tarea); err != nil {
		return models.Tarea{}, err
	}
	return s.tasks.FindByID(tareaID)
}

// Eliminar: el dueño del tablero borra cualquier tarea; el colaborador solo
// las que él creó. Nunca una tarea ajena (403).
func (s *TareaService) Eliminar(userID, tareaID uint) error {
	escritor, err := s.escritorListo()
	if err != nil {
		return err
	}
	tarea, err := s.tasks.FindByID(tareaID)
	if err != nil {
		return err
	}
	puede, err := s.puedeEditarTarea(userID, tarea)
	if err != nil {
		return err
	}
	if !puede {
		return ErrForbidden
	}
	return escritor.Eliminar(tareaID)
}
