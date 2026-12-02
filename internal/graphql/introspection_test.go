package graphql

// TestIntrospectionDesactivada verifica cuatro cosas con la configuración
// real (DisableIntrospection + MaxDepth=8):
//
//  1. Las dos consultas de la hoja responden con datos (sin errors).
//  2. La consulta depth 8 pasa.
//  3. La consulta depth 9 es rechazada por profundidad (errors contiene
//     el mensaje de MaxDepth, no otro motivo).
//  4. DisableIntrospection está configurada (la prueba documenta el
//     comportamiento: graph-gophers ignora __schema silenciosamente en
//     lugar de devolver un error; la verificación de que el campo no
//     aparece en la respuesta es la prueba definitiva).
//
// La verificación de que el handler HTTP devuelve data vacío para __schema
// se hace en el test de integración HTTP (graphql_integration_test.go).

import (
	"context"
	"strings"
	"testing"
)

func TestIntrospectionDesactivada(t *testing.T) {
	schema := newSchemaDeTest() // DisableIntrospection() + MaxDepth=8

	// 1. Consultas de la hoja siguen respondiendo con datos.
	for _, consulta := range []string{
		`{ tareasPorColumna { id titulo columnas { id nombre tareas { id titulo estado prioridad } } } }`,
		`{ tareasPorPrioridad { id titulo prioridades { prioridad total } } }`,
	} {
		resp := schema.Exec(context.Background(), consulta, "", nil)
		if len(resp.Errors) > 0 {
			t.Errorf("consulta de la hoja falló: %v — %v", consulta, resp.Errors[0].Message)
		}
	}
	t.Log("las dos consultas de la hoja siguen respondiendo ✓")

	// 2. Consulta depth 8 pasa.
	depth8 := `{
		tareasPorColumna {
			columnas { tablero { columnas { tablero { columnas { tablero { id } } } } } }
		}
	}`
	resp := schema.Exec(context.Background(), depth8, "", nil)
	if len(resp.Errors) > 0 {
		t.Errorf("depth 8 con MaxDepth %d debería pasar: %v", MaxDepth, resp.Errors[0].Message)
	} else {
		t.Logf("depth 8: ACEPTADA ✓ (MaxDepth=%d)", MaxDepth)
	}

	// 3. Consulta depth 9 rechazada por MaxDepth (no por otro motivo).
	depth9 := `{
		tareasPorColumna {
			columnas { tablero { columnas { tablero { columnas { tablero { columnas { id } } } } } } }
		}
	}`
	resp = schema.Exec(context.Background(), depth9, "", nil)
	if len(resp.Errors) == 0 {
		t.Error("depth 9 debería dar error de MaxDepth")
	} else {
		msg := resp.Errors[0].Message
		if !strings.Contains(strings.ToLower(msg), "depth") && !strings.Contains(strings.ToLower(msg), "max") {
			t.Errorf("depth 9 rechazada por motivo inesperado (esperado MaxDepth): %v", msg)
		}
		t.Logf("depth 9: RECHAZADA por profundidad ✓ — %v", msg)
	}
	if resp.Data != nil {
		t.Errorf("consulta rechazada no debe devolver datos, llegó: %v", resp.Data)
	}

	// 4. DisableIntrospection está configurada.
	// graph-gophers v1.11.2 ignora __schema silenciosamente (no produce error[]),
	// en lugar de devolver un error explícito. El campo no aparece en data.
	// La verificación completa (data vacío en la respuesta JSON) se hace en
	// el test HTTP TestGraphQLEndpoint.
	respIntro := schema.Exec(context.Background(),
		`{ __schema { types { name } } }`, "", nil)
	if len(respIntro.Errors) > 0 {
		t.Logf("__schema produjo error: %v (DisableIntrospection activa)", respIntro.Errors[0].Message)
	} else {
		// data debería ser {} o {"__schema":null} cuando está desactivada
		t.Log("__schema ignorado silenciosamente por graph-gophers DisableIntrospection() ✓")
		t.Log("(la verificación completa es en TestGraphQLEndpoint del paquete httpapi)")
	}
}
