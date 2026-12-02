package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"notix/internal/models"
)

// ColumnaRepository guarda las columnas.
type ColumnaRepository struct {
	db *gorm.DB
}

func NewColumnaRepository(db *gorm.DB) *ColumnaRepository {
	return &ColumnaRepository{db: db}
}

// ListarPorTablero devuelve las columnas de un tablero, ordenadas.
func (r *ColumnaRepository) ListarPorTablero(tableroID uint) ([]models.Columna, error) {
	var cols []models.Columna
	err := r.db.Where("tablero_id = ?", tableroID).Order("orden ASC, id ASC").Find(&cols).Error
	if err != nil {
		return nil, fmt.Errorf("listar columnas del tablero %d: %w", tableroID, err)
	}
	if cols == nil {
		cols = []models.Columna{}
	}
	return cols, nil
}

func (r *ColumnaRepository) Buscar(id uint) (models.Columna, error) {
	var c models.Columna
	err := r.db.First(&c, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Columna{}, ErrNotFound
	}
	if err != nil {
		return models.Columna{}, fmt.Errorf("buscar columna %d: %w", id, err)
	}
	return c, nil
}

// SiguienteOrden: el mayor orden del tablero + 1.
func (r *ColumnaRepository) SiguienteOrden(tableroID uint) (int, error) {
	var orden int
	err := r.db.Model(&models.Columna{}).Select("COALESCE(MAX(orden), 0)").
		Where("tablero_id = ?", tableroID).Scan(&orden).Error
	if err != nil {
		return 0, fmt.Errorf("calcular orden en tablero %d: %w", tableroID, err)
	}
	return orden + 1, nil
}

func (r *ColumnaRepository) Crear(c *models.Columna) error {
	if err := r.db.Create(c).Error; err != nil {
		return fmt.Errorf("crear columna: %w", err)
	}
	return nil
}

func (r *ColumnaRepository) Actualizar(id uint, nombre *string, orden *int) error {
	campos := map[string]any{}
	if nombre != nil {
		campos["nombre"] = *nombre
	}
	if orden != nil {
		campos["orden"] = *orden
	}
	if err := r.db.Model(&models.Columna{}).Where("id = ?", id).Updates(campos).Error; err != nil {
		return fmt.Errorf("actualizar columna %d: %w", id, err)
	}
	return nil
}

// EliminarConTareas borra la columna con sus tareas y comentarios, en una
// transacción.
func (r *ColumnaRepository) EliminarConTareas(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tarea_id IN (?)",
			tx.Model(&models.Tarea{}).Select("id").Where("columna_id = ?", id),
		).Delete(&models.Comentario{}).Error; err != nil {
			return fmt.Errorf("borrar comentarios de la columna %d: %w", id, err)
		}
		if err := tx.Where("columna_id = ?", id).Delete(&models.Tarea{}).Error; err != nil {
			return fmt.Errorf("borrar tareas de la columna %d: %w", id, err)
		}
		if err := tx.Delete(&models.Columna{}, id).Error; err != nil {
			return fmt.Errorf("borrar columna %d: %w", id, err)
		}
		return nil
	})
}
