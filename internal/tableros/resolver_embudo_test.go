package tableros

import (
	"testing"
)

// embudoFalso imita el UPDATE real: solo escribe operacion_en la primera
// vez (WHERE operacion_en IS NULL), como hace almacen.Embudo.
type embudoFalso struct {
	operacionEn map[uint]bool // usuarioID → ya marcado
	llamadas    int
}

func (e *embudoFalso) MarcarOperacion(usuarioID uint) error {
	e.llamadas++
	if e.operacionEn == nil {
		e.operacionEn = map[uint]bool{}
	}
	e.operacionEn[usuarioID] = true
	return nil
}

func (e *embudoFalso) vecesMarcadas(usuarioID uint) int {
	if e.operacionEn[usuarioID] {
		return 1
	}
	return 0
}

func servicioConEmbudo(plan string) (*Servicio, *pagosFalso, *embudoFalso) {
	repo := &repoFalso{t: Tablero{ID: 7, CreadorID: 42, Plan: plan}}
	pagos := &pagosFalso{}
	embudo := &embudoFalso{}
	s := NuevoServicio(repo)
	s.CobrarCon(pagos)
	s.EmbudoCon(embudo)
	return s, pagos, embudo
}

// El pago aprobado CON cupón (se cobró menos que el monto) marca la
// operación del embudo, y solo para el dueño del tablero.
func TestPagoAprobadoConCuponMarcaLaOperacion(t *testing.T) {
	s, pagos, embudo := servicioConEmbudo(PlanPrueba)
	sol, err := s.Pagar(7, 42, "4242424242424242", "bienvenida10")
	if err != nil {
		t.Fatal(err)
	}
	msj := CobroResuelto{Clave: sol.Clave, TableroID: 7, Estado: PagoAprobado, MontoCobrado: 90}
	if err := s.ResolverPago(msj); err != nil {
		t.Fatal(err)
	}
	if embudo.vecesMarcadas(42) != 1 {
		t.Fatalf("la operación del embudo tenía que quedar marcada para el dueño 42: %+v", embudo.operacionEn)
	}
	if embudo.vecesMarcadas(99) != 0 {
		t.Fatal("nadie más que el dueño tenía que quedar marcado")
	}
	_ = pagos
}

// El mismo mensaje dos veces (la cola repite): operacion_en se rellena una
// sola vez, porque el UPDATE solo toca filas con operacion_en IS NULL.
func TestMensajeRepetidoRellenaOperacionUnaSolaVez(t *testing.T) {
	s, _, embudo := servicioConEmbudo(PlanPrueba)
	sol, _ := s.Pagar(7, 42, "4242424242424242", "bienvenida10")
	msj := CobroResuelto{Clave: sol.Clave, TableroID: 7, Estado: PagoAprobado, MontoCobrado: 90}
	for range 3 { // y hasta tres veces, por si acaso
		if err := s.ResolverPago(msj); err != nil {
			t.Fatal(err)
		}
	}
	if embudo.vecesMarcadas(42) != 1 {
		t.Fatalf("operacion_en se rellena una sola vez; quedó: %+v", embudo.operacionEn)
	}
}

// Pago aprobado SIN cupón (se cobró el monto completo) o rechazado: el
// embudo no se marca, porque la operación del enunciado es la que usa el
// cupón.
func TestSinCuponORechazadoNoMarcaElEmbudo(t *testing.T) {
	for _, caso := range []struct {
		nombre  string
		estado  string
		cobrado int
	}{
		{"aprobado sin cupón", PagoAprobado, PrecioPorTablero},
		{"rechazado con cupón", PagoRechazado, 0},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			s, _, embudo := servicioConEmbudo(PlanPrueba)
			sol, _ := s.Pagar(7, 42, "4242424242424242", "bienvenida10")
			msj := CobroResuelto{Clave: sol.Clave, TableroID: 7, Estado: caso.estado, MontoCobrado: caso.cobrado}
			if err := s.ResolverPago(msj); err != nil {
				t.Fatal(err)
			}
			if len(embudo.operacionEn) != 0 {
				t.Fatalf("sin cupón aplicado no se marca el embudo: %+v", embudo.operacionEn)
			}
		})
	}
}
