package almacen

import (
	"gorm.io/gorm"
)

// Embudo escribe la tabla eventos_embudo para el pago con cupón. Implementa
// tableros.RepositorioEmbudo. Solo llena operacion_en la primera vez: el
// WHERE operacion_en IS NULL lo hace idempotente.
type Embudo struct {
	DB *gorm.DB
}

func (a *Embudo) MarcarOperacion(usuarioID uint) error {
	return a.DB.Exec(
		"UPDATE eventos_embudo SET operacion_en = now() WHERE usuario_id = ? AND operacion_en IS NULL",
		usuarioID,
	).Error
}
