package almacen

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"notix/internal/models"
	"notix/internal/tableros"
)

// Tableros implementa tableros.RepositorioTableros usando GORM.
type Tableros struct {
	DB *gorm.DB
}

var _ tableros.RepositorioTableros = (*Tableros)(nil)

func (r *Tableros) Buscar(id uint) (tableros.Tablero, error) {
	var m models.Tablero
	if err := r.DB.First(&m, id).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return tableros.Tablero{}, fmt.Errorf("%w: tablero %d", tableros.ErrNoExiste, id)
	} else if err != nil {
		return tableros.Tablero{}, fmt.Errorf("buscar tablero %d: %w", id, err)
	}
	return tableros.Tablero{ID: m.ID, CreadorID: m.CreadorID, Plan: m.Plan}, nil
}

func (r *Tableros) Guardar(t *tableros.Tablero) error {
	res := r.DB.Model(&models.Tablero{}).Where("id = ?", t.ID).Update("plan", t.Plan)
	if res.Error != nil {
		return fmt.Errorf("guardar tablero %d: %w", t.ID, res.Error)
	}
	return nil
}
