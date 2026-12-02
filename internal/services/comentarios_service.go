package services

import (
	"fmt"
	"unicode/utf8"

	"notix/internal/models"
)

const textoComentarioMax = 2000

// ComentarioRepository es lo que ComentarioService necesita.
type ComentarioRepository interface {
	// PorTarea lista los comentarios de una tarea, con su autor.
	PorTarea(tareaID uint) ([]models.Comentario, error)
	// Crear guarda el comentario con su autor.
	Crear(c *models.Comentario) error
}

type ComentarioService struct {
	comentarios ComentarioRepository
	tasks       TareaRepository
	access      BoardAccessRepository
}

func NewComentarioService(comentarios ComentarioRepository, tasks TareaRepository, access BoardAccessRepository) *ComentarioService {
	return &ComentarioService{comentarios: comentarios, tasks: tasks, access: access}
}

// Listar: cualquier miembro del tablero de la tarea.
func (s *ComentarioService) Listar(userID, tareaID uint) ([]models.Comentario, error) {
	tarea, err := s.tasks.FindByID(tareaID)
	if err != nil {
		return nil, err
	}
	permitido, err := s.access.IsUserOnBoard(userID, tarea.Columna.TableroID)
	if err != nil {
		return nil, err
	}
	if !permitido {
		return nil, ErrForbidden
	}
	return s.comentarios.PorTarea(tareaID)
}

// Crear: cualquier miembro del tablero. El autor sale del token.
func (s *ComentarioService) Crear(userID, tareaID uint, texto string) (models.Comentario, error) {
	tarea, err := s.tasks.FindByID(tareaID)
	if err != nil {
		return models.Comentario{}, err
	}
	permitido, err := s.access.IsUserOnBoard(userID, tarea.Columna.TableroID)
	if err != nil {
		return models.Comentario{}, err
	}
	if !permitido {
		return models.Comentario{}, ErrForbidden
	}
	if utf8.RuneCountInString(texto) < 1 || utf8.RuneCountInString(texto) > textoComentarioMax {
		return models.Comentario{}, fmt.Errorf("%w: el comentario es obligatorio y de hasta %d letras", ErrInvalidInput, textoComentarioMax)
	}
	c := models.Comentario{Texto: texto, TareaID: tareaID, AutorID: userID}
	if err := s.comentarios.Crear(&c); err != nil {
		return models.Comentario{}, err
	}
	return c, nil
}
