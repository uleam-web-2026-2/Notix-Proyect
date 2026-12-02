package services

import (
	"errors"
	"testing"
	"time"

	"notix/internal/models"
)

// — Fakes ——————————————————————————————————————————————————————————————————

type fakeTableroRepo struct {
	tableros    map[uint]models.Tablero
	siguienteID uint
	pagoVivo    bool
	eliminados  []uint
}

func (r *fakeTableroRepo) ListarPara(userID uint) ([]models.Tablero, error) {
	var out []models.Tablero
	for _, t := range r.tableros {
		if t.CreadorID == userID {
			out = append(out, t)
		}
	}
	return out, nil
}

func (r *fakeTableroRepo) Buscar(id uint) (models.Tablero, error) {
	t, ok := r.tableros[id]
	if !ok {
		return models.Tablero{}, ErrForbidden
	}
	return t, nil
}

func (r *fakeTableroRepo) Crear(t *models.Tablero) error {
	r.siguienteID++
	t.ID = r.siguienteID
	t.Creado = time.Now().UTC()
	if r.tableros == nil {
		r.tableros = map[uint]models.Tablero{}
	}
	r.tableros[t.ID] = *t
	return nil
}

func (r *fakeTableroRepo) Actualizar(id uint, titulo, descripcion *string) error {
	t, ok := r.tableros[id]
	if !ok {
		return ErrForbidden
	}
	if titulo != nil {
		t.Titulo = *titulo
	}
	if descripcion != nil {
		t.Descripcion = *descripcion
	}
	r.tableros[id] = t
	return nil
}

func (r *fakeTableroRepo) PagoVivo(tableroID uint) (bool, error) { return r.pagoVivo, nil }

func (r *fakeTableroRepo) EliminarConTodo(tableroID uint) error {
	r.eliminados = append(r.eliminados, tableroID)
	delete(r.tableros, tableroID)
	return nil
}

type fakeAccess struct {
	rol    string
	enCual uint
}

func (a *fakeAccess) IsUserOnBoard(userID, boardID uint) (bool, error) {
	r, _ := a.RoleForBoard(userID, boardID)
	return r == models.RolPropietario || r == models.RolColaborador, nil
}

func (a *fakeAccess) RoleForBoard(userID, boardID uint) (string, error) {
	if boardID == a.enCual {
		return a.rol, nil
	}
	return "", nil
}

// — Tests ——————————————————————————————————————————————————————————————————

func TestTableroServicioCrear(t *testing.T) {
	repo := &fakeTableroRepo{}
	svc := NewTableroService(repo, &fakeAccess{rol: models.RolPropietario, enCual: 0})

	tbl, err := svc.Crear(1, "Mi tablero", "")
	if err != nil {
		t.Fatal(err)
	}
	if tbl.Plan != models.PlanPrueba {
		t.Fatalf("plan debería ser prueba, llegó %q", tbl.Plan)
	}
	if PruebaHasta(tbl) == nil {
		t.Fatal("prueba_hasta nulo en plan prueba")
	}
	esperada := tbl.Creado.AddDate(0, 0, PruebaDuracionDias)
	if !PruebaHasta(tbl).Equal(esperada) {
		t.Fatalf("prueba_hasta esperada %v, llegó %v", esperada, PruebaHasta(tbl))
	}

	// {}: titulo vacío → 422
	_, err = svc.Crear(1, "", "")
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("sin título se esperaba ErrInvalidInput, llegó %v", err)
	}
}

func TestTableroServicioPruebaHastaNuloEnPro(t *testing.T) {
	t.Parallel()
	tbl := models.Tablero{Plan: models.PlanPro, Creado: time.Now()}
	if PruebaHasta(tbl) != nil {
		t.Fatal("prueba_hasta debe ser nulo cuando el plan es pro")
	}
}

func TestTableroServicioEliminarConPagoVivo(t *testing.T) {
	repo := &fakeTableroRepo{tableros: map[uint]models.Tablero{7: {ID: 7, Plan: models.PlanPrueba}}, pagoVivo: true}
	svc := NewTableroService(repo, &fakeAccess{rol: models.RolPropietario, enCual: 7})

	if err := svc.Eliminar(1, 7); !errors.Is(err, ErrPagoEnCurso) {
		t.Fatalf("pago vivo: se esperaba ErrPagoEnCurso, llegó %v", err)
	}
	if len(repo.eliminados) != 0 {
		t.Fatal("no debió eliminar nada con pago vivo")
	}
}

func TestTableroServicioEliminarSinPago(t *testing.T) {
	repo := &fakeTableroRepo{tableros: map[uint]models.Tablero{7: {ID: 7, Plan: models.PlanPrueba}}, pagoVivo: false}
	svc := NewTableroService(repo, &fakeAccess{rol: models.RolPropietario, enCual: 7})

	if err := svc.Eliminar(1, 7); err != nil {
		t.Fatalf("eliminar sin pago: %v", err)
	}
	if len(repo.eliminados) != 1 || repo.eliminados[0] != 7 {
		t.Fatalf("debió marcar el tablero como eliminado: %v", repo.eliminados)
	}
}

func TestTableroServicioColaboradorNoPuedeEliminar(t *testing.T) {
	repo := &fakeTableroRepo{tableros: map[uint]models.Tablero{7: {ID: 7}}}
	svc := NewTableroService(repo, &fakeAccess{rol: models.RolColaborador, enCual: 7})

	if err := svc.Eliminar(2, 7); !errors.Is(err, ErrForbidden) {
		t.Fatalf("colaborador: se esperaba ErrForbidden, llegó %v", err)
	}
}
