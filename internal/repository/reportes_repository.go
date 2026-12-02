package repository

import (
	"fmt"

	"gorm.io/gorm"

	"notix/internal/models"
)

// ReporteRepository lee lo que los reportes GraphQL necesitan sin cargar más
// de lo necesario.
type ReporteRepository struct {
	db *gorm.DB
}

func NewReporteRepository(db *gorm.DB) *ReporteRepository {
	return &ReporteRepository{db: db}
}

// TareasPorTablero devuelve las tareas de un tablero, sin preload de columna
// (el servicio las agrupa por columna_id en memoria).
func (r *ReporteRepository) TareasPorTablero(tableroID uint) ([]models.Tarea, error) {
	var tareas []models.Tarea
	err := r.db.
		Joins("JOIN columnas ON columnas.id = tareas.columna_id").
		Where("columnas.tablero_id = ?", tableroID).
		Order("tareas.id ASC").
		Find(&tareas).Error
	if err != nil {
		return nil, fmt.Errorf("tareas por tablero %d: %w", tableroID, err)
	}
	return tareas, nil
}

// ColumnasPorTablero devuelve las columnas ordenadas de un tablero.
func (r *ReporteRepository) ColumnasPorTablero(tableroID uint) ([]models.Columna, error) {
	var cols []models.Columna
	err := r.db.
		Where("tablero_id = ?", tableroID).
		Order("orden ASC, id ASC").
		Find(&cols).Error
	if err != nil {
		return nil, fmt.Errorf("columnas del tablero %d: %w", tableroID, err)
	}
	return cols, nil
}
