package repository

import (
	"errors"
	"fmt"

	"notix/internal/models"

	"gorm.io/gorm"
)

type TareaRepository struct {
	db *gorm.DB
}

func NewTareaRepository(db *gorm.DB) *TareaRepository {
	return &TareaRepository{db: db}
}

func (r *TareaRepository) ListByBoard(boardID uint) ([]models.Tarea, error) {
	var tasks []models.Tarea
	err := r.db.
		Joins("JOIN columnas ON columnas.id = tareas.columna_id").
		Where("columnas.tablero_id = ?", boardID).
		Preload("Columna").
		Preload("Creador").
		Order("columnas.orden ASC, tareas.creado ASC, tareas.id ASC").
		Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("list tasks for board %d: %w", boardID, err)
	}
	if tasks == nil {
		tasks = []models.Tarea{}
	}
	return tasks, nil
}

func (r *TareaRepository) FindByID(id uint) (models.Tarea, error) {
	var task models.Tarea
	err := r.db.Preload("Columna").Preload("Creador").First(&task, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Tarea{}, ErrNotFound
	}
	if err != nil {
		return models.Tarea{}, fmt.Errorf("find task %d: %w", id, err)
	}
	return task, nil
}

func (r *TareaRepository) Create(task *models.Tarea) error {
	if err := r.db.Create(task).Error; err != nil {
		return fmt.Errorf("create task: %w", err)
	}
	return nil
}

func (r *TareaRepository) UpdateState(id uint, from, to string) error {
	result := r.db.Model(&models.Tarea{}).
		Where("id = ? AND estado = ?", id, from).
		Update("estado", to)
	if result.Error != nil {
		return fmt.Errorf("update task %d state: %w", id, result.Error)
	}
	if result.RowsAffected > 0 {
		return nil
	}

	var exists bool
	if err := r.db.Model(&models.Tarea{}).Select("count(*) > 0").Where("id = ?", id).Scan(&exists).Error; err != nil {
		return fmt.Errorf("check task %d after concurrent update: %w", id, err)
	}
	if !exists {
		return ErrNotFound
	}
	return ErrConflict
}

func (r *TareaRepository) UpdateStateAndColumn(id uint, from, to string, columnID uint) error {
	result := r.db.Model(&models.Tarea{}).
		Where("id = ? AND estado = ?", id, from).
		Updates(map[string]any{"estado": to, "columna_id": columnID})
	if result.Error != nil {
		return fmt.Errorf("update task %d state and column: %w", id, result.Error)
	}
	if result.RowsAffected > 0 {
		return nil
	}
	var exists bool
	if err := r.db.Model(&models.Tarea{}).Select("count(*) > 0").Where("id = ?", id).Scan(&exists).Error; err != nil {
		return fmt.Errorf("check task %d after concurrent update: %w", id, err)
	}
	if !exists {
		return ErrNotFound
	}
	return ErrConflict
}

// Actualizar persiste los campos editables de una tarea (nunca el estado:
// ese vive en /tareas/{id}/estado).
func (r *TareaRepository) Actualizar(t *models.Tarea) error {
	err := r.db.Model(&models.Tarea{}).Where("id = ?", t.ID).Updates(map[string]any{
		"titulo":       t.Titulo,
		"contenido":    t.Contenido,
		"prioridad":    t.Prioridad,
		"fecha_limite": t.FechaLimite,
		"columna_id":   t.ColumnaID,
	}).Error
	if err != nil {
		return fmt.Errorf("actualizar tarea %d: %w", t.ID, err)
	}
	return nil
}

// Eliminar borra la tarea con sus comentarios, en una transacción.
func (r *TareaRepository) Eliminar(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tarea_id = ?", id).Delete(&models.Comentario{}).Error; err != nil {
			return fmt.Errorf("borrar comentarios de la tarea %d: %w", id, err)
		}
		if err := tx.Delete(&models.Tarea{}, id).Error; err != nil {
			return fmt.Errorf("borrar tarea %d: %w", id, err)
		}
		return nil
	})
}

func (r *TareaRepository) FindColumn(id uint) (models.Columna, error) {
	var column models.Columna
	err := r.db.Preload("Tablero").First(&column, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Columna{}, ErrNotFound
	}
	if err != nil {
		return models.Columna{}, fmt.Errorf("find column %d: %w", id, err)
	}
	return column, nil
}

// ListColumnasByUser devuelve todas las columnas de los tableros a los que
// el usuario pertenece (como creador o colaborador activo). Se usa para
// darle al modelo de IA el contexto de columnas disponibles.
func (r *TareaRepository) ListColumnasByUser(userID uint) ([]models.Columna, error) {
	var cols []models.Columna
	err := r.db.
		Preload("Tablero").
		Joins("JOIN tableros ON tableros.id = columnas.tablero_id").
		Joins("LEFT JOIN tableros_compartidos tc ON tc.tablero_id = tableros.id AND tc.usuario_id = ? AND tc.estado_invitacion = 'activo'", userID).
		Where("tableros.creador_id = ? OR tc.id IS NOT NULL", userID).
		Order("tableros.id ASC, columnas.orden ASC").
		Find(&cols).Error
	if err != nil {
		return nil, fmt.Errorf("list columns for user %d: %w", userID, err)
	}
	return cols, nil
}
