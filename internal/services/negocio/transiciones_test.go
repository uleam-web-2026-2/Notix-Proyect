package negocio

import (
	"testing"

	"notix/internal/models"
)

// TestTransicionesValidas cubre todas las transiciones declaradas en el mapa.
// Estas pruebas viven aquí; las pruebas de tarea_service_test.go no se tocan.
func TestTransicionesValidas(t *testing.T) {
	casos := []struct {
		from, to string
		want     bool
	}{
		// Permitidas
		{models.EstadoPendiente, models.EstadoEnProceso, true},
		{models.EstadoEnProceso, models.EstadoPendiente, true},
		{models.EstadoEnProceso, models.EstadoCompletado, true},
		{models.EstadoCompletado, models.EstadoEnProceso, true},
		// Prohibidas
		{models.EstadoPendiente, models.EstadoCompletado, false},
		{models.EstadoPendiente, models.EstadoPendiente, false},
		{models.EstadoCompletado, models.EstadoPendiente, false},
		{models.EstadoCompletado, models.EstadoCompletado, false},
		{"desconocido", models.EstadoPendiente, false},
		{models.EstadoPendiente, "desconocido", false},
	}
	for _, c := range casos {
		got := EsValida(c.from, c.to)
		if got != c.want {
			t.Errorf("EsValida(%q, %q) = %v, quería %v", c.from, c.to, got, c.want)
		}
	}
}
