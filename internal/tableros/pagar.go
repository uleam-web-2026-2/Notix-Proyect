package tableros

import (
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
)

// Servicio contiene las reglas de negocio del pago de tableros.
// No sabe nada de HTTP, de la base ni de la cola: los recibe como interfaces.
type Servicio struct {
	repo   RepositorioTableros
	pagos  RepositorioPagos
	avisos Avisador
	embudo RepositorioEmbudo
}

// NuevoServicio crea el servicio con el repositorio de tableros.
func NuevoServicio(repo RepositorioTableros) *Servicio {
	return &Servicio{repo: repo}
}

// CobrarCon conecta el repositorio de pagos, igual que AvisarCon los avisos.
func (s *Servicio) CobrarCon(p RepositorioPagos) { s.pagos = p }

// EmbudoCon conecta el repositorio del embudo: cuando un pago aprobado
// aplicó el cupón, se anota operacion_en para el dueño del tablero.
func (s *Servicio) EmbudoCon(e RepositorioEmbudo) { s.embudo = e }

// AvisarCon conecta el avisador de WebSocket.
func (s *Servicio) AvisarCon(a Avisador) { s.avisos = a }

// Pagar pide el cobro de un tablero y responde enseguida, sin esperar a pagos.
// La solicitud queda pendiente y el mensaje queda en la cola.
func (s *Servicio) Pagar(tableroID, userID uint, tarjeta, cupon string) (SolicitudPago, error) {
	tarjeta = strings.ReplaceAll(tarjeta, " ", "")
	if len(tarjeta) != 16 || strings.Trim(tarjeta, "0123456789") != "" {
		return SolicitudPago{}, fmt.Errorf("%w: la tarjeta tiene 16 dígitos", ErrInvalido)
	}
	t, err := s.repo.Buscar(tableroID)
	if err != nil {
		return SolicitudPago{}, err
	}
	if t.CreadorID != userID {
		return SolicitudPago{}, ErrNoEsSuyo
	}
	if !PuedePasar(t.Plan, PlanPro) {
		return SolicitudPago{}, fmt.Errorf("%w: un tablero en plan %s no se puede pagar", ErrTransicion, t.Plan)
	}
	// Un pago a la vez: si ya hay uno pendiente o aprobado, no se pide otro.
	ultima, err := s.pagos.UltimaSolicitud(tableroID)
	if err == nil && ultima.Estado != PagoRechazado {
		return ultima, ErrPagoEnCurso
	}
	if err != nil && !errors.Is(err, ErrSinPagos) {
		return SolicitudPago{}, err
	}
	sol := SolicitudPago{
		TableroID: tableroID,
		Clave:     rand.Text(), // la clave de idempotencia: única por pago
		Monto:     PrecioPorTablero,
		Cupon:     strings.ToUpper(strings.TrimSpace(cupon)),
		Estado:    PagoPendiente,
	}
	msj := PedidoCobro{
		Clave:     sol.Clave,
		TableroID: tableroID,
		Monto:     sol.Monto,
		Cupon:     sol.Cupon,
		Tarjeta:   tarjeta,
	}
	if err := s.pagos.PedirCobro(&sol, msj); err != nil {
		return SolicitudPago{}, err
	}
	return sol, nil
}

// VerPago devuelve la última solicitud de pago de un tablero del usuario.
func (s *Servicio) VerPago(tableroID, userID uint) (SolicitudPago, error) {
	t, err := s.repo.Buscar(tableroID)
	if err != nil {
		return SolicitudPago{}, err
	}
	if t.CreadorID != userID {
		return SolicitudPago{}, ErrNoEsSuyo
	}
	return s.pagos.UltimaSolicitud(tableroID)
}

// ResolverPago atiende el mensaje «cobro_resuelto». Si llega dos veces,
// la segunda no cambia nada ni vuelve a avisar.
func (s *Servicio) ResolverPago(r CobroResuelto) error {
	if r.Estado != PagoAprobado && r.Estado != PagoRechazado {
		return fmt.Errorf("%w: estado de pago desconocido: %q", ErrInvalido, r.Estado)
	}
	sol, cambio, err := s.pagos.ResolverSolicitud(r)
	if err != nil {
		return err
	}
	t, err := s.repo.Buscar(sol.TableroID)
	if err != nil {
		return err
	}
	// Aprobado: el tablero pasa a pro, respetando la máquina de planes.
	// Se revisa aunque la solicitud ya estuviera resuelta: si la vez anterior
	// se cayó entre las dos escrituras, esta la completa.
	if sol.Estado == PagoAprobado && t.Plan != PlanPro && PuedePasar(t.Plan, PlanPro) {
		t.Plan = PlanPro
		if err := s.repo.Guardar(&t); err != nil {
			return err
		}
	}
	// Hito 3 · embudo: la operación completa cuando el pago se aprobó y el
	// cupón se aplicó (se cobró menos que el monto de la solicitud). Solo el
	// dueño puede pagar, así que la marca es para él. Si no tiene fila
	// (cuentas seed), el UPDATE no toca nada y no es error. Idempotente:
	// el WHERE operacion_en IS NULL hace que un mensaje repetido no rellene.
	if s.embudo != nil && sol.Estado == PagoAprobado && sol.MontoCobrado < sol.Monto {
		if err := s.embudo.MarcarOperacion(t.CreadorID); err != nil {
			return err
		}
	}
	if cambio && s.avisos != nil {
		s.avisos.Enviar(
			fmt.Sprint(t.CreadorID),
			AvisoTablero("pago_"+sol.Estado, t.ID, t.Plan),
		)
	}
	return nil
}
