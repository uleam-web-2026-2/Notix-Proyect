package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"notix/internal/models"
)

// UsuarioRepository lee usuarios y quién comparte tablero con quién.
type UsuarioRepository struct {
	db *gorm.DB
}

func NewUsuarioRepository(db *gorm.DB) *UsuarioRepository {
	return &UsuarioRepository{db: db}
}

func (r *UsuarioRepository) BuscarPorID(id uint) (models.Usuario, error) {
	var u models.Usuario
	err := r.db.First(&u, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Usuario{}, ErrNotFound
	}
	if err != nil {
		return models.Usuario{}, fmt.Errorf("buscar usuario %d: %w", id, err)
	}
	return u, nil
}

// CompartenTablero: existe un tablero donde ambos están (uno como dueño o
// con invitación activa, el otro igual). Un solo JOIN lo resuelve.
func (r *UsuarioRepository) CompartenTablero(a, b uint) (bool, error) {
	if a == b {
		return true, nil
	}
	var comparten bool
	err := r.db.Raw(`
		SELECT EXISTS (
			SELECT 1
			FROM tableros t
			WHERE (
				(t.creador_id = @a OR EXISTS (
					SELECT 1 FROM tableros_compartidos tc
					WHERE tc.tablero_id = t.id AND tc.usuario_id = @a AND tc.estado_invitacion = 'activo'))
				AND (t.creador_id = @b OR EXISTS (
					SELECT 1 FROM tableros_compartidos tc2
					WHERE tc2.tablero_id = t.id AND tc2.usuario_id = @b AND tc2.estado_invitacion = 'activo'))
			)
		)`, map[string]any{"a": a, "b": b}).Scan(&comparten).Error
	if err != nil {
		return false, fmt.Errorf("revisar tablero compartido entre %d y %d: %w", a, b, err)
	}
	return comparten, nil
}
