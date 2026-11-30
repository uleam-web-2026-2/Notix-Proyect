package tableros

import (
	"errors"
	"fmt"
	"testing"

	"notix/internal/services"
)

// repoFalso guarda un tablero en memoria.
type repoFalso struct {
	t Tablero
}

func (r *repoFalso) Buscar(_ uint) (Tablero, error) { return r.t, nil }
func (r *repoFalso) Guardar(t *Tablero) error        { r.t = *t; return nil }

// pagosFalso guarda las solicitudes en memoria y anota los mensajes que
// habrían ido a la cola.
type pagosFalso struct {
	solicitudes []SolicitudPago
	mensajes    []PedidoCobro
}

func (p *pagosFalso) PedirCobro(s *SolicitudPago, m PedidoCobro) error {
	s.ID = uint(len(p.solicitudes) + 1)
	p.solicitudes = append(p.solicitudes, *s)
	p.mensajes = append(p.mensajes, m)
	return nil
}

func (p *pagosFalso) UltimaSolicitud(id uint) (SolicitudPago, error) {
	for i := len(p.solicitudes) - 1; i >= 0; i-- {
		if p.solicitudes[i].TableroID == id {
			return p.solicitudes[i], nil
		}
	}
	return SolicitudPago{}, ErrSinPagos
}

func (p *pagosFalso) ResolverSolicitud(r CobroResuelto) (SolicitudPago, bool, error) {
	for i := range p.solicitudes {
		if p.solicitudes[i].Clave == r.Clave {
			if p.solicitudes[i].Estado != PagoPendiente {
				return p.solicitudes[i], false, nil
			}
			p.solicitudes[i].Estado = r.Estado
			p.solicitudes[i].MontoCobrado = r.MontoCobrado
			return p.solicitudes[i], true, nil
		}
	}
	return SolicitudPago{}, false, ErrNoExiste
}

// avisadorFalso registra los avisos enviados.
type avisadorFalso struct {
	avisos []services.Aviso
	quien  []string
}

func (a *avisadorFalso) Enviar(quien string, aviso services.Aviso) {
	a.avisos = append(a.avisos, aviso)
	a.quien = append(a.quien, quien)
}

func servicioConPlan(plan string) (*Servicio, *repoFalso, *pagosFalso, *avisadorFalso) {
	repo := &repoFalso{t: Tablero{ID: 7, CreadorID: 42, Plan: plan}}
	pagos, av := &pagosFalso{}, &avisadorFalso{}
	s := NuevoServicio(repo)
	s.CobrarCon(pagos)
	s.AvisarCon(av)
	return s, repo, pagos, av
}

func TestPagarDejaElMensajeYNoCambiaElPlan(t *testing.T) {
	s, repo, pagos, _ := servicioConPlan(PlanPrueba)
	sol, err := s.Pagar(7, 42, "4242 4242 4242 4242", "bienvenida10")
	if err != nil {
		t.Fatal(err)
	}
	if sol.Estado != PagoPendiente || sol.Clave == "" || sol.Monto != PrecioPorTablero {
		t.Fatalf("solicitud: %+v", sol)
	}
	if len(pagos.mensajes) != 1 || pagos.mensajes[0].Clave != sol.Clave || pagos.mensajes[0].Cupon != "BIENVENIDA10" {
		t.Fatalf("mensajes: %+v", pagos.mensajes)
	}
	if repo.t.Plan != PlanPrueba {
		t.Fatalf("el tablero no cambia hasta que pagos responda: %s", repo.t.Plan)
	}
}

func TestPagarRechazaLoQueNoSePuede(t *testing.T) {
	casos := []struct {
		nombre, plan string
		userID       uint
		tarjeta      string
		err          error
	}{
		{"de otra persona", PlanPrueba, 99, "4242424242424242", ErrNoEsSuyo},
		{"ya en pro", PlanPro, 42, "4242424242424242", ErrTransicion},
		{"tarjeta corta", PlanPrueba, 42, "4242", ErrInvalido},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s, _, pagos, _ := servicioConPlan(c.plan)
			if _, err := s.Pagar(7, c.userID, c.tarjeta, ""); !errors.Is(err, c.err) {
				t.Fatalf("se esperaba %v y llegó %v", c.err, err)
			}
			if len(pagos.mensajes) != 0 {
				t.Fatal("no tenía que ir ningún mensaje a la cola")
			}
		})
	}
}

func TestUnSoloPagoALaVez(t *testing.T) {
	s, _, _, _ := servicioConPlan(PlanPrueba)
	if _, err := s.Pagar(7, 42, "4242424242424242", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Pagar(7, 42, "4242424242424242", ""); !errors.Is(err, ErrPagoEnCurso) {
		t.Fatalf("el segundo pago tenía que dar ErrPagoEnCurso: %v", err)
	}
}

func TestCobroResueltoDosVecesAvisaUnaVez(t *testing.T) {
	s, repo, _, av := servicioConPlan(PlanPrueba)
	sol, _ := s.Pagar(7, 42, "4242424242424242", "")
	msj := CobroResuelto{Clave: sol.Clave, TableroID: 7, Estado: PagoAprobado, MontoCobrado: PrecioPorTablero}
	for range 2 { // el mismo mensaje, dos veces: pasa en toda cola
		if err := s.ResolverPago(msj); err != nil {
			t.Fatal(err)
		}
	}
	if repo.t.Plan != PlanPro {
		t.Fatalf("el tablero tenía que quedar en pro: %s", repo.t.Plan)
	}
	if len(av.avisos) != 1 || av.avisos[0].Tipo != "pago_aprobado" || av.quien[0] != fmt.Sprint(uint(42)) {
		t.Fatalf("se esperaba un solo aviso pago_aprobado: %+v %v", av.avisos, av.quien)
	}
}

func TestElDuenoNoPuedePasarAProAMano(t *testing.T) {
	// ResolverPago con estado desconocido debe dar ErrInvalido.
	s, _, pagos, _ := servicioConPlan(PlanPrueba)
	sol, _ := s.Pagar(7, 42, "4242424242424242", "")
	msj := CobroResuelto{Clave: sol.Clave, TableroID: 7, Estado: "pro_directo", MontoCobrado: 0}
	if err := s.ResolverPago(msj); !errors.Is(err, ErrInvalido) {
		t.Fatalf("estado desconocido tenía que dar ErrInvalido: %v", err)
	}
	_ = pagos
}
