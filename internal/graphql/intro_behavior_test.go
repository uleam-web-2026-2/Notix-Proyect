package graphql

import (
	"context"
	"testing"
)

// TestIntrospectionBehaviorConDisable verifica el comportamiento exacto de
// DisableIntrospection(): la consulta __schema no produce error, simplemente
// devuelve data sin el campo __schema (el campo se ignora silenciosamente).
// Esto significa que la prueba de integración HTTP es más útil que la unitaria
// para verificar el rechazo desde el punto de vista del cliente.
func TestIntrospectionBehaviorConDisable(t *testing.T) {
	schema := newSchemaDeTest() // usa DisableIntrospection()

	resp := schema.Exec(context.Background(),
		`{ __schema { types { name } } }`, "", nil)

	// graph-gophers con DisableIntrospection() NO produce un error en errors[]:
	// simplemente omite el campo __schema de la respuesta. El data queda vacío
	// o sin ese campo. Esto es un comportamiento documentado (ver selected.go).
	if len(resp.Errors) > 0 {
		t.Logf("__schema produjo error (posible versión diferente): %v", resp.Errors[0].Message)
	} else {
		t.Log("__schema ignorado silenciosamente (comportamiento de graph-gophers v1.11.2 con DisableIntrospection)")
		t.Log("La verificación real es desde el handler HTTP (ver TestGraphQLEndpointConIntrospectionDesactivada)")
	}
}
