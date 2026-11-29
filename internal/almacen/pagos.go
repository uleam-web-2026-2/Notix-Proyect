// Package almacen implementa los repositorios de persistencia del paquete tableros.
package almacen

import (
	"encoding/json"

	"gorm.io/gorm"

	"notix/internal/tableros"
)

// Pagos guarda las solicitudes de pago de la API y deja los mensajes en
// la cola. Nunca toca las tablas del microservicio de pagos.
type Pagos struct {
	DB *gorm.DB
}

var _ tableros.RepositorioPagos = (*Pagos)(nil)

// PedirCobro: la solicitud y el mensaje, en la misma transacción.
// Si la segunda escritura falla, la primera se deshace: no queda una
// solicitud pendiente que nadie va a cobrar.
func (a *Pagos) PedirCobro(s *tableros.SolicitudPago, m tableros.PedidoCobro) error {
	cuerpo, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return a.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(s).Error; err != nil {
			return err
		}
		return tx.Exec(
			"INSERT INTO cola.mensajes (tema, cuerpo) VALUES (?, ?)",
			tableros.TemaCobroPedido, string(cuerpo),
		).Error
	})
}

func (a *Pagos) UltimaSolicitud(tableroID uint) (tableros.SolicitudPago, error) {
	var s tableros.SolicitudPago
	res := a.DB.Where("tablero_id = ?", tableroID).Order("id desc").Limit(1).Find(&s)
	if res.Error == nil && res.RowsAffected == 0 {
		return s, tableros.ErrSinPagos
	}
	return s, res.Error
}

// ResolverSolicitud cambia la solicitud solo si seguía pendiente: el WHERE
// con el estado hace que un mensaje repetido no cambie nada.
func (a *Pagos) ResolverSolicitud(r tableros.CobroResuelto) (tableros.SolicitudPago, bool, error) {
	res := a.DB.Model(&tableros.SolicitudPago{}).
		Where("clave = ? AND estado = ?", r.Clave, tableros.PagoPendiente).
		Updates(map[string]any{
			"estado":        r.Estado,
			"monto_cobrado": r.MontoCobrado,
			"motivo":        r.Motivo,
		})
	if res.Error != nil {
		return tableros.SolicitudPago{}, false, res.Error
	}
	var s tableros.SolicitudPago
	buscada := a.DB.Where("clave = ?", r.Clave).Limit(1).Find(&s)
	if buscada.Error == nil && buscada.RowsAffected == 0 {
		return s, false, tableros.ErrNoExiste
	}
	return s, res.RowsAffected == 1, buscada.Error
}
