// Package tableros contiene las reglas de negocio sobre tableros y su pago.
// La API no cobra directamente: deja un mensaje en la cola y el microservicio
// pagos lo atiende. Este paquete no sabe nada de HTTP ni de la base.
package tableros

import (
	"errors"
	"time"

	"notix/internal/services"
)

// PlanPro es el plan que queda cuando el pago se aprueba.
// Solo ResolverPago puede llevarlo a ese valor; ningún PATCH lo puede poner.
const PlanPro = "pro"

// PlanPrueba es el plan inicial de todo tablero nuevo.
const PlanPrueba = "prueba"

// PrecioPorTablero es el monto fijo en centavos para pasar un tablero a pro.
// 100 centavos = $1,00. Con el cupón BIENVENIDA10 queda en 90.
const PrecioPorTablero = 100

// Estados de una solicitud de pago, como los ve el cliente.
const (
	PagoPendiente = "pendiente"
	PagoAprobado  = "aprobado"
	PagoRechazado = "rechazado"
	PagoVencido   = "vencido"
	PagoAnulado   = "anulado"

	MetodoTarjeta  = "tarjeta"
	MetodoDeUna    = "deuna"
	MetodoEfectivo = "efectivo"
)

var (
	ErrNoEsSuyo    = errors.New("el tablero no es suyo")
	ErrPagoEnCurso = errors.New("el tablero ya tiene un pago pendiente o aprobado")
	ErrSinPagos    = errors.New("el tablero no tiene pagos")
	ErrNoExiste    = errors.New("no existe")
	ErrTransicion  = errors.New("transición no permitida")
	ErrInvalido    = errors.New("dato inválido")
	ErrPagoVencido = errors.New("el pago venció")
	ErrPagoAnulado = errors.New("el pago fue anulado")
)

// SolicitudPago es lo que la API recuerda de cada cobro que pidió.
// Su tabla es de la API: pagos nunca la lee.
type SolicitudPago struct {
	ID           uint
	TableroID    uint
	Clave        string `gorm:"uniqueIndex"` // la clave de idempotencia
	Metodo       string `gorm:"type:varchar(20);not null;default:'tarjeta'"`
	Referencia   string `gorm:"type:varchar(40)"`
	Comprobante  string `gorm:"type:varchar(120)"`
	Monto        int    // centavos, antes del cupón
	Cupon        string
	Estado       string    // pendiente, aprobado o rechazado
	MontoCobrado int       // centavos, lo que respondió pagos
	Motivo       string    // si se rechazó, por qué
	CreadaEn     time.Time `gorm:"autoCreateTime"`
	ExpiraEn     *time.Time
}

func (SolicitudPago) TableName() string { return "solicitudes_pago" }

// PedidoCobro es el mensaje «cobro_pedido»: lo publica la API y lo consume pagos.
// Sus campos son los de la hoja del hito, ni más ni menos.
type PedidoCobro struct {
	Clave     string `json:"clave"`
	TableroID uint   `json:"tablero_id"`
	Monto     int    `json:"monto"` // centavos
	Cupon     string `json:"cupon"`
	Tarjeta   string `json:"tarjeta"`
}

// CobroResuelto es el mensaje «cobro_resuelto»: lo publica pagos y lo consume la API.
type CobroResuelto struct {
	Clave        string `json:"clave"`
	TableroID    uint   `json:"tablero_id"`
	Estado       string `json:"estado"` // aprobado o rechazado
	MontoCobrado int    `json:"monto_cobrado"`
	Motivo       string `json:"motivo"`
}

// Los nombres de los dos mensajes, como en la hoja.
const (
	TemaCobroPedido   = "cobro_pedido"
	TemaCobroResuelto = "cobro_resuelto"
)

// RepositorioPagos es lo que el servicio necesita para pagar.
type RepositorioPagos interface {
	// PedirCobro guarda la solicitud y deja el mensaje en la cola en una
	// sola transacción: las dos cosas quedan, o ninguna.
	PedirCobro(s *SolicitudPago, m PedidoCobro) error
	// UltimaSolicitud devuelve la solicitud más reciente del tablero,
	// o ErrSinPagos si no tiene ninguna.
	UltimaSolicitud(tableroID uint) (SolicitudPago, error)
	// ResolverSolicitud anota la respuesta de pagos solo si la solicitud
	// seguía pendiente. Devuelve la solicitud y si cambió.
	ResolverSolicitud(r CobroResuelto) (SolicitudPago, bool, error)
}

// RepositorioPagosLocales extiende el repositorio para pagos confirmados en la
// API principal. El microservicio de tarjetas no participa en estas operaciones.
type RepositorioPagosLocales interface {
	CrearPagoLocal(s *SolicitudPago) error
	ConfirmarPagoLocal(tableroID, usuarioID uint, comprobante string, ahora time.Time) (SolicitudPago, error)
	CancelarPago(tableroID, usuarioID uint, ahora time.Time) (SolicitudPago, error)
	VencerPago(clave string, ahora time.Time) error
}

// ResumenPagoPorMetodo es el total de solicitudes y cobros agrupados por medio.
type ResumenPagoPorMetodo struct {
	Metodo       string
	Cantidad     int32
	MontoCobrado int32
}

// RepositorioReportePagos expone la agregación usada por el reporte GraphQL.
type RepositorioReportePagos interface {
	PagosPorMetodo() ([]ResumenPagoPorMetodo, error)
}

// RepositorioTableros es lo que el servicio necesita para leer y guardar tableros.
type RepositorioTableros interface {
	Buscar(id uint) (Tablero, error)
	Guardar(t *Tablero) error
}

// RepositorioEmbudo anota en la tabla del embudo que el usuario completó la
// operación. La escritura es idempotente: solo llena operacion_en si estaba
// vacía, así un mensaje repetido no la rellena otra vez.
type RepositorioEmbudo interface {
	MarcarOperacion(usuarioID uint) error
}

// Tablero es la vista mínima que el servicio de pagos necesita.
// Solo los campos que usa la lógica de pago, sin dependencia de GORM.
type Tablero struct {
	ID        uint
	CreadorID uint
	Plan      string // "prueba" o "pro"
}

// PuedePasar dice si un tablero en el plan dado puede pasar a pro.
func PuedePasar(planActual, nuevo string) bool {
	return planActual == PlanPrueba && nuevo == PlanPro
}

// Avisador envía notificaciones a los clientes conectados.
// Usa services.Aviso para ser compatible con el WebSocket ya implementado.
type Avisador interface {
	Enviar(quien string, aviso services.Aviso)
}

// AvisoTablero construye el aviso de pago compatible con el WebSocket.
func AvisoTablero(tipo string, tableroID uint, plan string) services.Aviso {
	return services.Aviso{Tipo: tipo, ID: tableroID, Estado: plan}
}
