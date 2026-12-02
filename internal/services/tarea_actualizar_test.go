package services

import (
	"errors"
	"testing"
	"time"

	"notix/internal/models"
)

// fakeTareaEscritor implementa TareaEscritorRepository en memoria.
type fakeTareaEscritor struct {
	actualizada *models.Tarea
	eliminadas  []uint
}

func (f *fakeTareaEscritor) Actualizar(t *models.Tarea) error {
	copia := *t
	f.actualizada = &copia
	return nil
}

func (f *fakeTareaEscritor) Eliminar(id uint) error {
	f.eliminadas = append(f.eliminadas, id)
	return nil
}

// fakeTareaStoreConColumna añade FindColumn con comprobación de tablero.
type fakeTareaStoreConColumna struct {
	task     models.Tarea
	columnas map[uint]models.Columna
}

func (f *fakeTareaStoreConColumna) ListByBoard(uint) ([]models.Tarea, error) { return nil, nil }
func (f *fakeTareaStoreConColumna) FindByID(uint) (models.Tarea, error)      { return f.task, nil }
func (f *fakeTareaStoreConColumna) Create(*models.Tarea) error               { return nil }
func (f *fakeTareaStoreConColumna) UpdateState(_ uint, _, _ string) error    { return nil }
func (f *fakeTareaStoreConColumna) FindColumn(id uint) (models.Columna, error) {
	c, ok := f.columnas[id]
	if !ok {
		return models.Columna{}, ErrForbidden
	}
	return c, nil
}

// fakeAccessConRol: RoleForBoard devuelve el rol según quien pide.
type fakeAccessConRol struct {
	dueno       uint
	colaborador uint
}

func (a *fakeAccessConRol) IsUserOnBoard(userID, _ uint) (bool, error) {
	return userID == a.dueno || userID == a.colaborador, nil
}

func (a *fakeAccessConRol) RoleForBoard(userID, _ uint) (string, error) {
	if userID == a.dueno {
		return models.RolPropietario, nil
	}
	if userID == a.colaborador {
		return models.RolColaborador, nil
	}
	return "", nil
}

func crearServicioConEscritor(tareaCreadorID, dueno, colaborador uint) (*TareaService, *fakeTareaEscritor) {
	tarea := models.Tarea{
		ID:        1,
		Titulo:    "original",
		Estado:    models.EstadoPendiente,
		Prioridad: "media",
		CreadorID: tareaCreadorID,
		ColumnaID: 10,
		Columna:   models.Columna{ID: 10, TableroID: 99},
	}
	store := &fakeTareaStoreConColumna{
		task: tarea,
		columnas: map[uint]models.Columna{
			10: {ID: 10, TableroID: 99},
			11: {ID: 11, TableroID: 99},  // misma tablero
			20: {ID: 20, TableroID: 999}, // otro tablero
		},
	}
	access := &fakeAccessConRol{dueno: dueno, colaborador: colaborador}
	svc := NewTareaService(store, access)
	escritor := &fakeTareaEscritor{}
	svc.EscritorCon(escritor)
	return svc, escritor
}

// El dueño del tablero puede editar cualquier tarea.
func TestActualizarDuenoEditaCualquierTarea(t *testing.T) {
	svc, escritor := crearServicioConEscritor(2, 1, 2) // tarea del colaborador (2), dueno es 1
	titulo := "nuevo título"
	_, err := svc.Actualizar(1, 1, EntradaTarea{Titulo: &titulo})
	if err != nil {
		t.Fatalf("dueno editar tarea ajena: %v", err)
	}
	if escritor.actualizada == nil || escritor.actualizada.Titulo != titulo {
		t.Fatal("el título no se actualizó")
	}
}

// El colaborador edita SOLO sus propias tareas.
func TestActualizarColaboradorSoloSusTareas(t *testing.T) {
	t.Run("propia", func(t *testing.T) {
		svc, escritor := crearServicioConEscritor(2, 1, 2) // creador = colaborador
		titulo := "mi tarea"
		_, err := svc.Actualizar(2, 1, EntradaTarea{Titulo: &titulo})
		if err != nil {
			t.Fatalf("colaborador editar la suya: %v", err)
		}
		if escritor.actualizada == nil {
			t.Fatal("debió actualizar")
		}
	})
	t.Run("ajena", func(t *testing.T) {
		svc, _ := crearServicioConEscritor(1, 1, 2) // creador = dueño (1), colaborador (2) edita
		titulo := "intento"
		_, err := svc.Actualizar(2, 1, EntradaTarea{Titulo: &titulo})
		if !errors.Is(err, ErrForbidden) {
			t.Fatalf("colaborador editar tarea ajena: se esperaba ErrForbidden, llegó %v", err)
		}
	})
}

// {"estado":"completado"} en PATCH /tareas/{id} no existe como campo.
// El DTO TareaUpdateRequest tiene DisallowUnknownFields: ese 400 lo da el
// handler. Aquí probamos que EntradaTarea sin campos válidos da ErrNadaQueActualizar.
func TestActualizarSinCamposDaError(t *testing.T) {
	svc, _ := crearServicioConEscritor(1, 1, 2)
	_, err := svc.Actualizar(1, 1, EntradaTarea{})
	if !errors.Is(err, ErrNadaQueActualizar) {
		t.Fatalf("se esperaba ErrNadaQueActualizar, llegó %v", err)
	}
}

// Mover a columna de OTRO tablero da ErrInvalidInput (422).
func TestActualizarColumnaDeOtroTableroEsError(t *testing.T) {
	svc, _ := crearServicioConEscritor(1, 1, 2)
	otra := uint(20)
	_, err := svc.Actualizar(1, 1, EntradaTarea{ColumnaID: &otra})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("columna de otro tablero: se esperaba ErrInvalidInput, llegó %v", err)
	}
}

// Mover a columna del MISMO tablero funciona y no cambia el estado.
func TestActualizarColumnaDelMismoTableroNoTocaEstado(t *testing.T) {
	svc, escritor := crearServicioConEscritor(1, 1, 2)
	otra := uint(11)
	tarea, err := svc.Actualizar(1, 1, EntradaTarea{ColumnaID: &otra})
	if err != nil {
		t.Fatalf("mover de columna: %v", err)
	}
	if tarea.Estado != models.EstadoPendiente {
		t.Fatalf("el estado no debió cambiar al mover de columna: %q", tarea.Estado)
	}
	if escritor.actualizada == nil || escritor.actualizada.ColumnaID != 11 {
		t.Fatal("columna_id no se actualizó")
	}
}

// Borrar: dueño borra cualquier tarea.
func TestEliminarDuenoBorraCualquier(t *testing.T) {
	svc, escritor := crearServicioConEscritor(2, 1, 2)
	if err := svc.Eliminar(1, 1); err != nil {
		t.Fatalf("dueno borrar tarea ajena: %v", err)
	}
	if len(escritor.eliminadas) != 1 {
		t.Fatal("debió registrar el borrado")
	}
}

// Borrar: colaborador borra solo las suyas.
func TestEliminarColaboradorSoloSuya(t *testing.T) {
	t.Run("propia", func(t *testing.T) {
		svc, escritor := crearServicioConEscritor(2, 1, 2)
		if err := svc.Eliminar(2, 1); err != nil {
			t.Fatalf("colaborador borrar la suya: %v", err)
		}
		if len(escritor.eliminadas) != 1 {
			t.Fatal("debió registrar el borrado")
		}
	})
	t.Run("ajena", func(t *testing.T) {
		svc, _ := crearServicioConEscritor(1, 1, 2)
		if err := svc.Eliminar(2, 1); !errors.Is(err, ErrForbidden) {
			t.Fatalf("colaborador borrar ajena: se esperaba ErrForbidden, llegó %v", err)
		}
	})
}

// Prioridad inválida.
func TestActualizarPrioridadInvalida(t *testing.T) {
	svc, _ := crearServicioConEscritor(1, 1, 2)
	p := "urgente"
	_, err := svc.Actualizar(1, 1, EntradaTarea{Prioridad: &p})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("prioridad inválida: se esperaba ErrInvalidInput, llegó %v", err)
	}
}

// fecha_limite en el futuro pasa; el pasado también (el PDF no prohíbe).
func TestActualizarFechaLimite(t *testing.T) {
	svc, escritor := crearServicioConEscritor(1, 1, 2)
	fl := time.Now().Add(24 * time.Hour)
	_, err := svc.Actualizar(1, 1, EntradaTarea{FechaLimite: &fl})
	if err != nil {
		t.Fatalf("fecha_limite futura: %v", err)
	}
	if escritor.actualizada == nil || *escritor.actualizada.FechaLimite != fl {
		t.Fatal("fecha_limite no se actualizó")
	}
}
