package repository

import (
	"fmt"

	"gorm.io/gorm"

	"notix/internal/models"
)

// ComentarioRepository guarda los comentarios de las tareas.
type ComentarioRepository struct {
	db *gorm.DB
}

func NewComentarioRepository(db *gorm.DB) *ComentarioRepository {
	return &ComentarioRepository{db: db}
}

// PorTarea lista los comentarios con su autor.
func (r *ComentarioRepository) PorTarea(tareaID uint) ([]models.Comentario, error) {
	var lista []models.Comentario
	err := r.db.Where("tarea_id = ?", tareaID).
		Preload("Autor").
		Order("creado ASC, id ASC").
		Find(&lista).Error
	if err != nil {
		return nil, fmt.Errorf("listar comentarios de la tarea %d: %w", tareaID, err)
	}
	if lista == nil {
		lista = []models.Comentario{}
	}
	return lista, nil
}

func (r *ComentarioRepository) Crear(c *models.Comentario) error {
	if err := r.db.Create(c).Error; err != nil {
		return fmt.Errorf("crear comentario: %w", err)
	}
	if err := r.db.Preload("Autor").First(c, c.ID).Error; err != nil {
		return fmt.Errorf("recargar comentario: %w", err)
	}
	return nil
}
