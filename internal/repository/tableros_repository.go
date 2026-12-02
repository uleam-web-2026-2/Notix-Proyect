package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"notix/internal/models"
)

// TableroRepository guarda los tableros y su borrado en cascada.
type TableroRepository struct {
	db *gorm.DB
}

func NewTableroRepository(db *gorm.DB) *TableroRepository {
	return &TableroRepository{db: db}
}

// solicitudPagoFila es la vista mínima de solicitudes_pago para revisar y
// borrar los pagos de un tablero. Vive aquí para no importar tableros.
type solicitudPagoFila struct {
	ID        uint
	TableroID uint `gorm:"column:tablero_id"`
	Estado    string
}

func (solicitudPagoFila) TableName() string { return "solicitudes_pago" }

// ListarPara: los tableros propios más los compartidos con invitación
// activa.
func (r *TableroRepository) ListarPara(userID uint) ([]models.Tablero, error) {
	var tableros []models.Tablero
	err := r.db.
		Joins("LEFT JOIN tableros_compartidos tc ON tc.tablero_id = tableros.id AND tc.usuario_id = ? AND tc.estado_invitacion = ?", userID, models.InvitacionActiva).
		Where("tableros.creador_id = ? OR tc.id IS NOT NULL", userID).
		Order("tableros.creado DESC, tableros.id DESC").
		Find(&tableros).Error
	if err != nil {
		return nil, fmt.Errorf("listar tableros de %d: %w", userID, err)
	}
	if tableros == nil {
		tableros = []models.Tablero{}
	}
	return tableros, nil
}

func (r *TableroRepository) Buscar(id uint) (models.Tablero, error) {
	var t models.Tablero
	err := r.db.First(&t, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Tablero{}, ErrNotFound
	}
	if err != nil {
		return models.Tablero{}, fmt.Errorf("buscar tablero %d: %w", id, err)
	}
	return t, nil
}

func (r *TableroRepository) Crear(t *models.Tablero) error {
	if err := r.db.Create(t).Error; err != nil {
		return fmt.Errorf("crear tablero: %w", err)
	}
	return nil
}

// Actualizar cambia solo título y/o descripción. Nunca el plan.
func (r *TableroRepository) Actualizar(id uint, titulo, descripcion *string) error {
	campos := map[string]any{}
	if titulo != nil {
		campos["titulo"] = *titulo
	}
	if descripcion != nil {
		campos["descripcion"] = *descripcion
	}
	if err := r.db.Model(&models.Tablero{}).Where("id = ?", id).Updates(campos).Error; err != nil {
		return fmt.Errorf("actualizar tablero %d: %w", id, err)
	}
	return nil
}

// PagoVivo: hay solicitud de pago pendiente o aprobada (las rechazadas no
// cuentan).
func (r *TableroRepository) PagoVivo(tableroID uint) (bool, error) {
	var vivo bool
	err := r.db.Model(&solicitudPagoFila{}).Select("count(*) > 0").
		Where("tablero_id = ? AND estado IN ('pendiente', 'aprobado')", tableroID).
		Scan(&vivo).Error
	if err != nil {
		return false, fmt.Errorf("revisar pagos del tablero %d: %w", tableroID, err)
	}
	return vivo, nil
}

// EliminarConTodo borra el tablero con columnas, tareas, comentarios,
// invitaciones y sus solicitudes de pago (incluidas las rechazadas), en una
// sola transacción. Los mensajes de la cola no se tocan.
func (r *TableroRepository) EliminarConTodo(tableroID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tarea_id IN (?)",
			tx.Model(&models.Tarea{}).Select("id").Where("columna_id IN (?)",
				tx.Model(&models.Columna{}).Select("id").Where("tablero_id = ?", tableroID)),
		).Delete(&models.Comentario{}).Error; err != nil {
			return fmt.Errorf("borrar comentarios del tablero %d: %w", tableroID, err)
		}
		if err := tx.Where("columna_id IN (?)",
			tx.Model(&models.Columna{}).Select("id").Where("tablero_id = ?", tableroID),
		).Delete(&models.Tarea{}).Error; err != nil {
			return fmt.Errorf("borrar tareas del tablero %d: %w", tableroID, err)
		}
		if err := tx.Where("tablero_id = ?", tableroID).Delete(&models.Columna{}).Error; err != nil {
			return fmt.Errorf("borrar columnas del tablero %d: %w", tableroID, err)
		}
		if err := tx.Where("tablero_id = ?", tableroID).Delete(&models.TableroCompartido{}).Error; err != nil {
			return fmt.Errorf("borrar invitaciones del tablero %d: %w", tableroID, err)
		}
		if err := tx.Where("tablero_id = ?", tableroID).Delete(&solicitudPagoFila{}).Error; err != nil {
			return fmt.Errorf("borrar solicitudes de pago del tablero %d: %w", tableroID, err)
		}
		if err := tx.Delete(&models.Tablero{}, tableroID).Error; err != nil {
			return fmt.Errorf("borrar tablero %d: %w", tableroID, err)
		}
		return nil
	})
}
