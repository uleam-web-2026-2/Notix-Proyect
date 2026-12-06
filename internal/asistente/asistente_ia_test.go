package asistente

// Pruebas del asistente con un proveedor falso que imita la forma exacta
// de la respuesta de Gemini. No gastan el límite gratuito ni necesitan clave.

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"notix/internal/models"
)

// ── proveedor falso ───────────────────────────────────────────────────────

// modeloFalsoIA imita la forma de respuesta de Gemini sin clave ni internet.
type modeloFalsoIA struct {
	respuesta string
	err       error
	tardanza  time.Duration
}

func (m *modeloFalsoIA) Completar(ctx context.Context, _, _ string) (string, error) {
	if m.tardanza > 0 {
		select {
		case <-time.After(m.tardanza):
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return m.respuesta, m.err
}

// columnas de prueba
var colsDemo = []models.Columna{
	{ID: 1, Nombre: "Por hacer", TableroID: 1, Tablero: models.Tablero{ID: 1, Titulo: "Demo"}},
	{ID: 2, Nombre: "En proceso", TableroID: 1, Tablero: models.Tablero{ID: 1, Titulo: "Demo"}},
}

func nuevoAsistente(m *modeloFalsoIA) *Asistente {
	return Nuevo(m, func() ([]models.Columna, error) { return colsDemo, nil }, 10*time.Second)
}

// ── TestFechaDeMañana ─────────────────────────────────────────────────────
// El modelo recibe la fecha de hoy en las instrucciones y devuelve mañana;
// la sugerencia lleva la fecha correcta y el título no menciona la fecha.

func TestFechaDeMañana(t *testing.T) {
	hoy := time.Now().In(hora)
	ahora := time.Date(hoy.Year(), hoy.Month(), hoy.Day(), 10, 0, 0, 0, hora)
	mañana := ahora.AddDate(0, 0, 1).Format("2006-01-02")
	resp := fmt.Sprintf(
		`{"entendido":true,"columna_id":1,"titulo":"Desarrollar proyecto de software","contenido":"","prioridad":"alta","fecha_limite":%q}`,
		mañana,
	)
	a := nuevoAsistente(&modeloFalsoIA{respuesta: resp})
	s, err := a.Interpretar(context.Background(), "desarrollar un proyecto para mañana", ahora)
	if err != nil {
		t.Fatalf("Interpretar: %v", err)
	}
	if s.Titulo == "" {
		t.Fatal("título vacío")
	}
	if s.FechaLimite == nil {
		t.Fatal("fecha_limite nil, se esperaba 2026-12-05")
	}
	got := s.FechaLimite.In(hora).Format("2006-01-02")
	if got != mañana {
		t.Fatalf("fecha_limite = %s, quería %s", got, mañana)
	}
	if s.Prioridad != "alta" {
		t.Fatalf("prioridad = %q, quería alta", s.Prioridad)
	}
}

// ── TestFechaPasadaDescartada ─────────────────────────────────────────────
// Si el modelo devuelve una fecha pasada, se descarta sin rechazar la tarea.

func TestFechaPasadaDescartada(t *testing.T) {
	ahora := time.Date(2026, 12, 4, 10, 0, 0, 0, hora)
	resp := `{"entendido":true,"columna_id":0,"titulo":"Revisar informe","contenido":"","prioridad":"media","fecha_limite":"2026-11-01"}`
	a := nuevoAsistente(&modeloFalsoIA{respuesta: resp})
	s, err := a.Interpretar(context.Background(), "revisar informe del mes pasado", ahora)
	if err != nil {
		t.Fatalf("Interpretar: %v — se esperaba sugerencia sin fecha", err)
	}
	if s.FechaLimite != nil {
		t.Fatalf("fecha_limite debería ser nil para fecha pasada, got %v", s.FechaLimite)
	}
	if s.Titulo == "" {
		t.Fatal("título vacío con fecha pasada descartada")
	}
}

// ── TestErrorDelProveedorDa503 ────────────────────────────────────────────
// 429, 404 o 400 del proveedor envuelven ErrNoDisponible → el handler da 503.

func TestErrorDelProveedorDa503(t *testing.T) {
	for _, desc := range []struct {
		nombre string
		err    error
	}{
		{"429", fmt.Errorf("gemini: respondió 429: quota exceeded")},
		{"404", fmt.Errorf("gemini: respondió 404: model not found")},
		{"400", fmt.Errorf("gemini: respondió 400: API key not valid")},
	} {
		t.Run(desc.nombre, func(t *testing.T) {
			a := nuevoAsistente(&modeloFalsoIA{err: desc.err})
			_, err := a.Interpretar(context.Background(), "revisar algo", time.Now())
			if !errors.Is(err, ErrNoDisponible) {
				t.Fatalf("%s: se esperaba ErrNoDisponible, got %v", desc.nombre, err)
			}
		})
	}
}

// ── TestModeloLentoCorta ──────────────────────────────────────────────────
// Si el modelo tarda más que el límite, Interpretar devuelve ErrNoDisponible
// en menos de 15 segundos.

func TestModeloLentoCorta(t *testing.T) {
	espera := 2 * time.Second // límite del asistente en esta prueba
	a := Nuevo(
		&modeloFalsoIA{tardanza: 10 * time.Second}, // el modelo es muy lento
		func() ([]models.Columna, error) { return colsDemo, nil },
		espera,
	)
	inicio := time.Now()
	_, err := a.Interpretar(context.Background(), "hacer algo", time.Now())
	tardó := time.Since(inicio)
	if !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("se esperaba ErrNoDisponible, got %v", err)
	}
	if tardó > 15*time.Second {
		t.Fatalf("tardó %v, debe cortar antes de 15 s", tardó)
	}
}

// ── TestPrioridadInvalidaDefautMedia ─────────────────────────────────────
// Si el modelo devuelve una prioridad desconocida, queda "media".

func TestPrioridadInvalidaDefautMedia(t *testing.T) {
	resp := `{"entendido":true,"columna_id":0,"titulo":"Tarea","contenido":"","prioridad":"urgente","fecha_limite":""}`
	a := nuevoAsistente(&modeloFalsoIA{respuesta: resp})
	s, err := a.Interpretar(context.Background(), "hacer tarea urgente", time.Now())
	if err != nil {
		t.Fatalf("Interpretar: %v", err)
	}
	if s.Prioridad != "media" {
		t.Fatalf("prioridad = %q, quería media para valor inválido", s.Prioridad)
	}
}
