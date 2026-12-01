// Package negocio contiene las reglas de negocio puras de Notix que no
// dependen de HTTP, de la base ni de ningún proveedor externo.
//
// Las reglas están en estructuras de datos declarativas (mapas, listas)
// para que agregar un valor nuevo sea una sola línea, sin abrir la lógica
// del servicio.
package negocio

import "notix/internal/models"

// transicionesValidas declara las transiciones de estado permitidas.
// Agregar un estado nuevo = añadir entradas aquí y actualizar el CHECK
// de la base. tarea_service.go no se toca.
var transicionesValidas = map[string]map[string]bool{
	models.EstadoPendiente: {
		models.EstadoEnProceso: true,
	},
	models.EstadoEnProceso: {
		models.EstadoPendiente:  true,
		models.EstadoCompletado: true,
	},
	models.EstadoCompletado: {
		models.EstadoEnProceso: true,
	},
}

// EsValida informa si la transición de from a to está permitida.
func EsValida(from, to string) bool {
	return transicionesValidas[from][to]
}
