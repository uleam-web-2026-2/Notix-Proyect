package transporte

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"notix/internal/middleware"
	"notix/internal/models"
	"notix/internal/services"
	"notix/internal/tableros"
)

type almacenPagosCriterios struct{ tablero tableros.Tablero }

func (a *almacenPagosCriterios) Buscar(uint) (tableros.Tablero, error) { return a.tablero, nil }
func (a *almacenPagosCriterios) Guardar(t *tableros.Tablero) error     { a.tablero = *t; return nil }

type pagosCriterios struct {
	filas    []tableros.SolicitudPago
	mensajes []tableros.PedidoCobro
}

func (p *pagosCriterios) PedirCobro(s *tableros.SolicitudPago, m tableros.PedidoCobro) error {
	s.ID = uint(len(p.filas) + 1)
	p.filas = append(p.filas, *s)
	p.mensajes = append(p.mensajes, m)
	return nil
}

func (p *pagosCriterios) UltimaSolicitud(id uint) (tableros.SolicitudPago, error) {
	for i := len(p.filas) - 1; i >= 0; i-- {
		if p.filas[i].TableroID != id {
			continue
		}
		if p.filas[i].Estado == tableros.PagoPendiente && p.filas[i].ExpiraEn != nil && !time.Now().Before(*p.filas[i].ExpiraEn) {
			p.filas[i].Estado = tableros.PagoVencido
		}
		return p.filas[i], nil
	}
	return tableros.SolicitudPago{}, tableros.ErrSinPagos
}

func (p *pagosCriterios) ResolverSolicitud(r tableros.CobroResuelto) (tableros.SolicitudPago, bool, error) {
	for i := range p.filas {
		if p.filas[i].Clave != r.Clave {
			continue
		}
		if p.filas[i].Estado != tableros.PagoPendiente {
			return p.filas[i], false, nil
		}
		p.filas[i].Estado = r.Estado
		p.filas[i].MontoCobrado = r.MontoCobrado
		return p.filas[i], true, nil
	}
	return tableros.SolicitudPago{}, false, tableros.ErrNoExiste
}

func (p *pagosCriterios) CrearPagoLocal(s *tableros.SolicitudPago) error {
	s.ID = uint(len(p.filas) + 1)
	p.filas = append(p.filas, *s)
	return nil
}

func (p *pagosCriterios) VencerPago(clave string, now time.Time) error {
	for i := range p.filas {
		if p.filas[i].Clave == clave && p.filas[i].Estado == tableros.PagoPendiente && p.filas[i].ExpiraEn != nil && !now.Before(*p.filas[i].ExpiraEn) {
			p.filas[i].Estado = tableros.PagoVencido
		}
	}
	return nil
}

func (p *pagosCriterios) ConfirmarPagoLocal(boardID, userID uint, comprobante string, now time.Time) (tableros.SolicitudPago, error) {
	if boardID != 7 || userID != 42 {
		return tableros.SolicitudPago{}, tableros.ErrNoEsSuyo
	}
	s, err := p.UltimaSolicitud(boardID)
	if err != nil {
		return s, err
	}
	if s.Estado == tableros.PagoAnulado {
		return s, tableros.ErrPagoAnulado
	}
	if s.Estado == tableros.PagoVencido {
		return s, tableros.ErrPagoVencido
	}
	if s.Estado != tableros.PagoPendiente {
		return s, tableros.ErrPagoEnCurso
	}
	if s.Metodo != tableros.MetodoEfectivo {
		return s, tableros.ErrTransicion
	}
	for i := range p.filas {
		if p.filas[i].ID == s.ID {
			p.filas[i].Estado = tableros.PagoAprobado
			p.filas[i].MontoCobrado = p.filas[i].Monto
			p.filas[i].Comprobante = comprobante
			return p.filas[i], nil
		}
	}
	return tableros.SolicitudPago{}, errors.New("pago de prueba no encontrado")
}

func (p *pagosCriterios) CancelarPago(boardID, userID uint, now time.Time) (tableros.SolicitudPago, error) {
	if boardID != 7 || userID != 42 {
		return tableros.SolicitudPago{}, tableros.ErrNoEsSuyo
	}
	s, err := p.UltimaSolicitud(boardID)
	if err != nil {
		return s, err
	}
	if s.Estado != tableros.PagoPendiente {
		return s, tableros.ErrPagoEnCurso
	}
	for i := range p.filas {
		if p.filas[i].ID == s.ID {
			p.filas[i].Estado = tableros.PagoAnulado
			return p.filas[i], nil
		}
	}
	return tableros.SolicitudPago{}, errors.New("pago de prueba no encontrado")
}

func rutasPagosCriterios() (*almacenPagosCriterios, *tableros.Servicio, *pagosCriterios, http.Handler) {
	repo := &almacenPagosCriterios{tablero: tableros.Tablero{ID: 7, CreadorID: 42, Plan: tableros.PlanPrueba}}
	pagos := &pagosCriterios{}
	svc := tableros.NuevoServicio(repo)
	svc.CobrarCon(pagos)
	auth := authenticadorDePrueba{tokens: map[string]services.TokenClaims{
		"propietario": {UserID: 42, Role: models.RolPropietario},
		"colaborador": {UserID: 51, Role: models.RolColaborador},
	}}
	mux := http.NewServeMux()
	RutasDePago(mux, auth, svc)
	return repo, svc, pagos, mux
}

func peticionPago(t *testing.T, h http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	return res
}

func TestCriterio8_EfectivoSeConfirmaSinComprobanteYVenceEnDosHoras(t *testing.T) {
	repo, svc, pagos, h := rutasPagosCriterios()
	res := peticionPago(t, h, http.MethodPost, "/tableros/7/pago", `{"metodo":"efectivo"}`, "propietario")
	if res.Code != http.StatusAccepted {
		t.Fatalf("solicitud efectivo: got %d: %s", res.Code, res.Body)
	}
	sol, err := svc.VerPago(7, 42)
	if err != nil {
		t.Fatal(err)
	}
	if sol.Estado != tableros.PagoPendiente || sol.Metodo != tableros.MetodoEfectivo || sol.ExpiraEn == nil {
		t.Fatalf("solicitud no quedó pendiente con expiración: %+v", sol)
	}
	if repo.tablero.Plan != tableros.PlanPrueba {
		t.Fatalf("el tablero cambió de plan antes de confirmar el efectivo: %s", repo.tablero.Plan)
	}
	if d := time.Until(*sol.ExpiraEn); d < 119*time.Minute || d > 120*time.Minute {
		t.Fatalf("vencimiento efectivo = %v; se esperaban dos horas", d)
	}
	if len(pagos.mensajes) != 0 {
		t.Fatal("el pago en efectivo no debe enviarse al microservicio pagos")
	}
	if res = peticionPago(t, h, http.MethodPost, "/tableros/7/pago/confirmar", "", "colaborador"); res.Code != http.StatusForbidden {
		t.Fatalf("el colaborador debía recibir 403, recibió %d", res.Code)
	}
	if res = peticionPago(t, h, http.MethodPost, "/tableros/7/pago/confirmar", "", "propietario"); res.Code != http.StatusOK {
		t.Fatalf("confirmar efectivo sin comprobante: got %d: %s", res.Code, res.Body)
	}
	if pagos.filas[0].Estado != tableros.PagoAprobado || pagos.filas[0].Comprobante != "" {
		t.Fatalf("confirmación de efectivo: %+v", pagos.filas[0])
	}
	if repo.tablero.Plan != tableros.PlanPro {
		t.Fatalf("el pago confirmado no pasó el tablero a pro: %s", repo.tablero.Plan)
	}
	if _, err := svc.PagarConMetodo(7, 42, tableros.MetodoEfectivo, "", ""); !errors.Is(err, tableros.ErrTransicion) {
		t.Fatalf("el mismo tablero ya pagado debía rechazar otro pago: %v", err)
	}

	// La expiración se verifica con una fecha pasada, sin esperar dos horas.
	repo2 := &almacenPagosCriterios{tablero: tableros.Tablero{ID: 7, CreadorID: 42, Plan: tableros.PlanPrueba}}
	segunda := &pagosCriterios{}
	svc2 := tableros.NuevoServicio(repo2)
	svc2.CobrarCon(segunda)
	creada, err := svc2.PagarConMetodo(7, 42, tableros.MetodoEfectivo, "", "")
	if err != nil {
		t.Fatal(err)
	}
	pasada := time.Now().Add(-time.Second)
	segunda.filas[0].ExpiraEn = &pasada
	if actual, err := svc2.VerPago(7, 42); err != nil || actual.Estado != tableros.PagoVencido {
		t.Fatalf("pago vencido: estado=%q error=%v (solicitud %d)", actual.Estado, err, creada.ID)
	}
	if _, err := svc2.ConfirmarEfectivo(7, 42); !errors.Is(err, tableros.ErrPagoVencido) {
		t.Fatalf("no se debía confirmar un pago vencido: %v", err)
	}
	if nuevo, err := svc2.PagarConMetodo(7, 42, tableros.MetodoEfectivo, "", ""); err != nil || nuevo.Clave == creada.Clave {
		t.Fatalf("un pago vencido debe permitir una nueva solicitud: %+v error=%v", nuevo, err)
	}
}

func TestCriterio9_ConfirmacionTardiaTrasCancelarResponde409YNoReactivaElPago(t *testing.T) {
	_, svc, pagos, h := rutasPagosCriterios()
	res := peticionPago(t, h, http.MethodPost, "/tableros/7/pago", `{"metodo":"efectivo"}`, "propietario")
	if res.Code != http.StatusAccepted {
		t.Fatalf("crear pago: got %d: %s", res.Code, res.Body)
	}
	if res = peticionPago(t, h, http.MethodDelete, "/tableros/7/pago", "", "propietario"); res.Code != http.StatusNoContent {
		t.Fatalf("cancelar pago: got %d: %s", res.Code, res.Body)
	}
	if err := svc.ResolverPago(tableros.CobroResuelto{Clave: pagos.filas[0].Clave, TableroID: 7, Estado: tableros.PagoAprobado, MontoCobrado: tableros.PrecioPorTablero}); !errors.Is(err, tableros.ErrPagoAnulado) {
		t.Fatalf("la confirmación tardía no debía reactivar el pago: %v", err)
	}
	if res = peticionPago(t, h, http.MethodPost, "/tableros/7/pago/confirmar", "", "propietario"); res.Code != http.StatusConflict {
		t.Fatalf("confirmación tardía debía responder 409, recibió %d: %s", res.Code, res.Body)
	}
	if len(pagos.filas) != 1 || pagos.filas[0].Estado != tableros.PagoAnulado {
		t.Fatalf("el pago debía seguir anulado: %+v", pagos.filas)
	}
}

var _ middleware.Authenticator = authenticadorDePrueba{}
