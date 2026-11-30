package asistente

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"notix/internal/models"
)

// modeloFalso responde lo que se le diga, o tarda, o falla.
type modeloFalso struct {
	respuesta string
	tarda     time.Duration
	err       error
	recibido  string
}

func (m *modeloFalso) Completar(ctx context.Context, instrucciones, texto string) (string, error) {
	m.recibido = instrucciones + "\n" + texto
	select {
	case <-time.After(m.tarda):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	return m.respuesta, m.err
}

func columnas() ([]models.Columna, error) {
	return []models.Columna{
		{ID: 1, Nombre: "Por hacer", Tablero: models.Tablero{Titulo: "Universidad"}},
		{ID: 3, Nombre: "En progreso", Tablero: models.Tablero{Titulo: "Trabajo"}},
	}, nil
}

// Jueves 26 de noviembre de 2026, 10:00 en Ecuador.
var ahora = time.Date(2026, 11, 26, 10, 0, 0, 0, hora)

func TestInterpretarUnaFraseBuena(t *testing.T) {
	m := &modeloFalso{respuesta: `{"entendido": true, "columna_id": 1, "titulo": "Entregar informe", "contenido": "Revisar antes de enviar"}`}
	s, err := Nuevo(m, columnas, time.Second).Interpretar(context.Background(), "el viernes entregar el informe en la columna Por hacer", ahora)
	if err != nil {
		t.Fatal(err)
	}
	if s.ColumnaID != 1 || s.Titulo != "Entregar informe" {
		t.Fatalf("sugerencia: %+v", s)
	}
}

func TestLoQueInventaElModeloNoPasa(t *testing.T) {
	casos := map[string]string{
		"no es JSON":        "Claro, aquí tiene su tarea",
		"no entendió":       `{"entendido": false}`,
		"título vacío":      `{"entendido": true, "columna_id": 1, "titulo": "", "contenido": ""}`,
		"título muy largo":  `{"entendido": true, "columna_id": 1, "titulo": "` + strings.Repeat("x", 151) + `", "contenido": ""}`,
		"fecha sin formato": `{"entendido": true, "columna_id": 1, "titulo": 123, "contenido": ""}`,
	}
	for nombre, respuesta := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, err := Nuevo(&modeloFalso{respuesta: respuesta}, columnas, time.Second).Interpretar(context.Background(), "algo", ahora)
			if !errors.Is(err, ErrNoEntendio) {
				t.Fatalf("se esperaba ErrNoEntendio y llegó %v", err)
			}
		})
	}
}

// Si el modelo tarda más que la espera, se corta: la respuesta llega a
// tiempo, con ErrNoDisponible.
func TestSiElModeloTardaSeCortaATiempo(t *testing.T) {
	m := &modeloFalso{tarda: 30 * time.Second}
	inicio := time.Now()
	_, err := Nuevo(m, columnas, 200*time.Millisecond).Interpretar(context.Background(), "el viernes", ahora)
	if !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("se esperaba ErrNoDisponible y llegó %v", err)
	}
	if time.Since(inicio) > time.Second {
		t.Fatalf("tardó %v: el tiempo límite no cortó", time.Since(inicio))
	}
}

func TestSiElModeloFallaNoEstaDisponible(t *testing.T) {
	m := &modeloFalso{err: errors.New("401 clave no válida")}
	if _, err := Nuevo(m, columnas, time.Second).Interpretar(context.Background(), "el viernes", ahora); !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("se esperaba ErrNoDisponible y llegó %v", err)
	}
}

func TestAlModeloVaLaFechaDeHoyYLasColumnas(t *testing.T) {
	m := &modeloFalso{respuesta: `{"entendido": false}`}
	Nuevo(m, columnas, time.Second).Interpretar(context.Background(), "el viernes", ahora)
	for _, debe := range []string{"jueves 2026-11-26 10:00", "1: Por hacer", "el viernes"} {
		if !strings.Contains(m.recibido, debe) {
			t.Errorf("al modelo no le llegó %q", debe)
		}
	}
}
