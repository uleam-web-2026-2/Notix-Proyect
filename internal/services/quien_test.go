package services

// Hito 3 · Paso 1.1 · Tests de las reglas de permiso con Quien.
// Adaptados de paso_1.1/quien_test.go (canchas → notix).
//
// TestCadaQuienVeLoSuyo: solo los propietarios ven todas las tareas del
// tablero; quien no tiene acceso recibe ErrForbidden.
//
// TestSoloQuienAdministraCambiaElEstado: el colaborador no puede cambiar
// el estado (ErrForbidden) y el propietario sí puede.

import (
	"errors"
	"testing"

	"notix/internal/models"
)

// ── repositorios en memoria para estas pruebas ────────────────────────────

type repoTareasQuien struct {
	TareaRepository
	tareas []models.Tarea
}

func (r *repoTareasQuien) ListByBoard(boardID uint) ([]models.Tarea, error) {
	var out []models.Tarea
	for _, t := range r.tareas {
		if t.Columna.TableroID == boardID {
			out = append(out, t)
		}
	}
	return out, nil
}

func (r *repoTareasQuien) FindByID(id uint) (models.Tarea, error) {
	for _, t := range r.tareas {
		if t.ID == id {
			return t, nil
		}
	}
	return models.Tarea{}, ErrForbidden
}

func (r *repoTareasQuien) UpdateState(id uint, _, to string) error {
	for i, t := range r.tareas {
		if t.ID == id {
			r.tareas[i].Estado = to
			return nil
		}
	}
	return ErrForbidden
}

func (r *repoTareasQuien) FindColumn(id uint) (models.Columna, error) {
	return models.Columna{ID: id, TableroID: 1}, nil
}

func (r *repoTareasQuien) Create(task *models.Tarea) error {
	task.ID = uint(len(r.tareas) + 1)
	r.tareas = append(r.tareas, *task)
	return nil
}

// acceso: propietario con userID 1, colaborador con userID 2 (mismo tablero 1)
type accesoQuien struct{}

func (accesoQuien) IsUserOnBoard(userID, boardID uint) (bool, error) {
	if boardID != 1 {
		return false, nil
	}
	return userID == 1 || userID == 2, nil
}

func (accesoQuien) RoleForBoard(userID, boardID uint) (string, error) {
	if boardID != 1 {
		return "", nil
	}
	if userID == 1 {
		return models.RolPropietario, nil
	}
	if userID == 2 {
		return models.RolColaborador, nil
	}
	return "", nil
}

func dosUsuariosServicio() (*TareaService, *repoTareasQuien) {
	col := models.Columna{ID: 1, TableroID: 1}
	repo := &repoTareasQuien{tareas: []models.Tarea{
		{ID: 1, Titulo: "T1", Estado: models.EstadoPendiente, CreadorID: 1, ColumnaID: 1, Columna: col},
		{ID: 2, Titulo: "T2", Estado: models.EstadoPendiente, CreadorID: 2, ColumnaID: 1, Columna: col},
	}}
	svc := NewTareaService(repo, accesoQuien{})
	return svc, repo
}

var (
	propietario = Quien{ID: 1, Nombre: "propietaria"}
	colaborador = Quien{ID: 2, Nombre: "colaborador"}
)

func TestCadaQuienVeLoSuyo(t *testing.T) {
	svc, _ := dosUsuariosServicio()

	// Propietario ve todas las tareas del tablero.
	todas, err := svc.ListarParaQuien(propietario, 1)
	if err != nil {
		t.Fatalf("propietario listar: %v", err)
	}
	if len(todas) != 2 {
		t.Fatalf("propietario debería ver 2 tareas, vio %d", len(todas))
	}

	// Colaborador también puede listar (tiene acceso al tablero).
	suyas, err := svc.ListarParaQuien(colaborador, 1)
	if err != nil {
		t.Fatalf("colaborador listar: %v", err)
	}
	if len(suyas) != 2 {
		t.Fatalf("colaborador debería ver 2 tareas, vio %d", len(suyas))
	}

	// Un usuario sin acceso al tablero recibe ErrForbidden.
	foraneo := Quien{ID: 99, Nombre: "foraneo"}
	_, err = svc.ListarParaQuien(foraneo, 1)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("foráneo: se esperaba ErrForbidden, se obtuvo %v", err)
	}

	// Ver una tarea ajena (misma prueba del PDF: una persona del rol
	// colaborador intenta ver una tarea fuera de su tablero).
	foraneo2 := Quien{ID: 99, Nombre: "foraneo2"}
	_, err = svc.VerParaQuien(foraneo2, 1)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("foráneo ver tarea: se esperaba ErrForbidden, se obtuvo %v", err)
	}
}

func TestSoloQuienAdministraCambiaElEstado(t *testing.T) {
	svc, repo := dosUsuariosServicio()

	// Colaborador intenta cambiar estado → 403.
	_, err := svc.MoverParaQuien(colaborador, 1, models.EstadoEnProceso)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("colaborador: se esperaba ErrForbidden, se obtuvo %v", err)
	}
	// La tarea no cambió.
	if repo.tareas[0].Estado != models.EstadoPendiente {
		t.Fatal("la tarea cambió sin permiso")
	}

	// Propietario cambia estado → ok.
	_, err = svc.MoverParaQuien(propietario, 1, models.EstadoEnProceso)
	if err != nil {
		t.Fatalf("propietario: %v", err)
	}
	if repo.tareas[0].Estado != models.EstadoEnProceso {
		t.Fatalf("estado esperado en_proceso, got %s", repo.tareas[0].Estado)
	}
}
