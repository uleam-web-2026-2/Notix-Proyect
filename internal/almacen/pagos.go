// Package almacen implementa los repositorios de persistencia del paquete tableros.
package almacen

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"notix/internal/models"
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
	if err := a.DB.Model(&tableros.SolicitudPago{}).
		Where("tablero_id = ? AND estado = ? AND expira_en IS NOT NULL AND expira_en <= ?", tableroID, tableros.PagoPendiente, time.Now()).
		Update("estado", tableros.PagoVencido).Error; err != nil {
		return tableros.SolicitudPago{}, err
	}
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
	var s tableros.SolicitudPago
	var cambio bool
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		if err := tx.Model(&tableros.SolicitudPago{}).
			Where("clave = ? AND estado = ? AND expira_en IS NOT NULL AND expira_en <= ?", r.Clave, tableros.PagoPendiente, now).
			Update("estado", tableros.PagoVencido).Error; err != nil {
			return err
		}
		res := tx.Model(&tableros.SolicitudPago{}).
			Where("clave = ? AND estado = ? AND (expira_en IS NULL OR expira_en > ?)", r.Clave, tableros.PagoPendiente, now).
			Updates(map[string]any{"estado": r.Estado, "monto_cobrado": r.MontoCobrado, "motivo": r.Motivo})
		if res.Error != nil {
			return res.Error
		}
		cambio = res.RowsAffected == 1
		result := tx.Where("clave = ?", r.Clave).Limit(1).Find(&s)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return tableros.ErrNoExiste
		}
		return nil
	})
	return s, cambio, err
}

// CrearPagoLocal guarda pagos en efectivo en la API, sin publicar en la cola.
func (a *Pagos) CrearPagoLocal(s *tableros.SolicitudPago) error {
	return a.DB.Create(s).Error
}

// VencerPago actualiza una solicitud si todavía está pendiente y ya pasó su
// vencimiento. La condición evita que un temporizador tardío anule un pago ya confirmado.
func (a *Pagos) VencerPago(clave string, ahora time.Time) error {
	return a.DB.Model(&tableros.SolicitudPago{}).
		Where("clave = ? AND estado = ? AND expira_en IS NOT NULL AND expira_en <= ?", clave, tableros.PagoPendiente, ahora).
		Update("estado", tableros.PagoVencido).Error
}

// PagosPorMetodo agrega las solicitudes por forma de pago para los reportes.
func (a *Pagos) PagosPorMetodo() ([]tableros.ResumenPagoPorMetodo, error) {
	var filas []struct {
		Metodo       string `gorm:"column:metodo"`
		Cantidad     int64  `gorm:"column:cantidad"`
		MontoCobrado int64  `gorm:"column:monto_cobrado"`
	}
	err := a.DB.Model(&tableros.SolicitudPago{}).
		Select("metodo, COUNT(*) AS cantidad, COALESCE(SUM(monto_cobrado), 0) AS monto_cobrado").
		Group("metodo").Order("metodo").Scan(&filas).Error
	if err != nil {
		return nil, err
	}
	resumen := make([]tableros.ResumenPagoPorMetodo, 0, len(filas))
	for _, fila := range filas {
		resumen = append(resumen, tableros.ResumenPagoPorMetodo{
			Metodo: fila.Metodo, Cantidad: int32(fila.Cantidad), MontoCobrado: int32(fila.MontoCobrado),
		})
	}
	return resumen, nil
}

// ConfirmarPagoLocal confirma efectivo en la API y cambia el plan en una sola
// transacción. El comprobante no se exige para el efectivo.
func (a *Pagos) ConfirmarPagoLocal(tableroID, usuarioID uint, comprobante string, ahora time.Time) (tableros.SolicitudPago, error) {
	var solicitud tableros.SolicitudPago
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		if err := validarPropietario(tx, tableroID, usuarioID); err != nil {
			return err
		}
		if err := vencerPagosLocales(tx, tableroID, ahora); err != nil {
			return err
		}
		if err := ultimaSolicitudTx(tx, tableroID, &solicitud); err != nil {
			return err
		}
		if err := validarPagoPendiente(solicitud); err != nil {
			return err
		}
		if solicitud.Metodo == tableros.MetodoDeUna && strings.TrimSpace(comprobante) == "" {
			return fmt.Errorf("%w: DeUna requiere número de comprobante", tableros.ErrInvalido)
		}
		if solicitud.Metodo != tableros.MetodoEfectivo && solicitud.Metodo != tableros.MetodoDeUna {
			return tableros.ErrTransicion
		}
		res := tx.Model(&tableros.SolicitudPago{}).
			Where("id = ? AND estado = ? AND (expira_en IS NULL OR expira_en > ?)", solicitud.ID, tableros.PagoPendiente, ahora).
			Updates(map[string]any{"estado": tableros.PagoAprobado, "monto_cobrado": solicitud.Monto, "comprobante": comprobante})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return tableros.ErrPagoAnulado
		}
		if err := tx.Model(&models.Tablero{}).Where("id = ?", tableroID).Update("plan", tableros.PlanPro).Error; err != nil {
			return err
		}
		solicitud.Estado = tableros.PagoAprobado
		solicitud.MontoCobrado = solicitud.Monto
		solicitud.Comprobante = comprobante
		return nil
	})
	return solicitud, err
}

// CancelarPago conserva el pago anulado para impedir su confirmación posterior.
func (a *Pagos) CancelarPago(tableroID, usuarioID uint, ahora time.Time) (tableros.SolicitudPago, error) {
	var solicitud tableros.SolicitudPago
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		if err := validarPropietario(tx, tableroID, usuarioID); err != nil {
			return err
		}
		if err := vencerPagosLocales(tx, tableroID, ahora); err != nil {
			return err
		}
		if err := ultimaSolicitudTx(tx, tableroID, &solicitud); err != nil {
			return err
		}
		if solicitud.Estado == tableros.PagoAnulado {
			return nil
		}
		if err := validarPagoPendiente(solicitud); err != nil {
			return err
		}
		res := tx.Model(&tableros.SolicitudPago{}).
			Where("id = ? AND estado = ?", solicitud.ID, tableros.PagoPendiente).
			Update("estado", tableros.PagoAnulado)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return tableros.ErrPagoAnulado
		}
		solicitud.Estado = tableros.PagoAnulado
		return nil
	})
	return solicitud, err
}

func validarPropietario(tx *gorm.DB, tableroID, usuarioID uint) error {
	var tablero models.Tablero
	err := tx.Select("id", "creador_id").First(&tablero, tableroID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return tableros.ErrNoExiste
	}
	if err != nil {
		return err
	}
	if tablero.CreadorID != usuarioID {
		return tableros.ErrNoEsSuyo
	}
	return nil
}

func vencerPagosLocales(tx *gorm.DB, tableroID uint, ahora time.Time) error {
	return tx.Model(&tableros.SolicitudPago{}).
		Where("tablero_id = ? AND estado = ? AND expira_en IS NOT NULL AND expira_en <= ?", tableroID, tableros.PagoPendiente, ahora).
		Update("estado", tableros.PagoVencido).Error
}

func ultimaSolicitudTx(tx *gorm.DB, tableroID uint, solicitud *tableros.SolicitudPago) error {
	res := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("tablero_id = ?", tableroID).Order("id desc").Limit(1).Find(solicitud)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return tableros.ErrSinPagos
	}
	return nil
}

func validarPagoPendiente(s tableros.SolicitudPago) error {
	switch s.Estado {
	case tableros.PagoVencido:
		return tableros.ErrPagoVencido
	case tableros.PagoAnulado:
		return tableros.ErrPagoAnulado
	case tableros.PagoPendiente:
		return nil
	default:
		return tableros.ErrPagoEnCurso
	}
}
