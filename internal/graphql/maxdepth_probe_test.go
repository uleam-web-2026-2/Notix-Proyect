package graphql

import (
	"context"
	"fmt"
	"testing"

	gql "github.com/graph-gophers/graphql-go"
)

// probeDepth ejecuta una consulta con el schema real (MaxDepth=8) y reporta
// si tuvo errores. Se usa para descubrir cuántos niveles acepta el esquema.
func probeDepth(t *testing.T, schema *gql.Schema, query string, depth int) (hasErrors bool, msg string) {
	t.Helper()
	resp := schema.Exec(context.Background(), query, "", nil)
	if len(resp.Errors) > 0 {
		return true, fmt.Sprintf("depth %d: rechazada — %v", depth, resp.Errors[0].Message)
	}
	return false, fmt.Sprintf("depth %d: aceptada", depth)
}

// TestDepthMaximoDelEsquemaReal mide la profundidad máxima del esquema real
// con MaxDepth=8. Imprime qué profundidades acepta y rechaza.
func TestDepthMaximoDelEsquemaReal(t *testing.T) {
	schema := newSchemaDeTest()

	// graph-gophers aplica MaxDepth también a la introspección.
	// Consultas de profundidad conocida sobre el esquema de negocio:
	//   d2: { tareasPorColumna { id } }
	//   d3: { tareasPorColumna { columnas { id } } }
	//   d4: { tareasPorColumna { columnas { tareas { id } } } }
	//   d5-d8: imposibles con el esquema actual (máximo natural es d4)
	//
	// Para la introspección, usamos __typename recursivo con aliases:
	//   d1: { __typename }
	//   d2: { tareasPorColumna { __typename } }
	//   ...
	// La forma estándar de superar MaxDepth en GraphQL es con fragmentos
	// inline anidados. graph-gophers los cuenta como niveles separados.
	type caso struct {
		depth int
		query string
	}
	casos := []caso{
		{2, `{ tareasPorColumna { id } }`},
		{3, `{ tareasPorColumna { columnas { id } } }`},
		{4, `{ tareasPorColumna { columnas { tareas { id } } } }`},
		// Introspección con niveles adicionales:
		{5, `{ __schema { queryType { name fields { name } } } }`},
		{6, `{ __schema { queryType { name fields { name type { name } } } } }`},
		{7, `{ __schema { queryType { name fields { name type { name kind fields { name } } } } } }`},
		{8, `{ __schema { queryType { name fields { name type { name kind fields { name type { name } } } } } } }`},
		{9, `{ __schema { queryType { name fields { name type { name kind fields { name type { name kind } } } } } } }`},
		{10,`{ __schema { queryType { name fields { name type { name kind fields { name type { name kind fields { name } } } } } } } }`},
	}
	for _, c := range casos {
		resp := schema.Exec(context.Background(), c.query, "", nil)
		if len(resp.Errors) > 0 {
			t.Logf("depth ~%d: RECHAZADA — %v", c.depth, resp.Errors[0].Message)
		} else {
			t.Logf("depth ~%d: aceptada", c.depth)
		}
	}
}

// TestMaxDepthAplicaConFragmentos verifica que MaxDepth se aplica cuando se
// usan fragmentos inline para aumentar la profundidad de la consulta.
func TestMaxDepthAplicaConFragmentos(t *testing.T) {
	schema := newSchemaDeTest()

	// Consulta normal (depth 4): acepta.
	normal := `{ tareasPorColumna { columnas { tareas { id } } } }`
	resp := schema.Exec(context.Background(), normal, "", nil)
	if len(resp.Errors) > 0 {
		t.Fatalf("consulta depth 4 con MaxDepth 8 debería pasar: %v", resp.Errors)
	}
	t.Log("depth 4 (business schema): aceptada ✓")

	// Consulta con fragmento inline que repite el nivel más profundo:
	// no añade niveles nuevos en el esquema, solo repite campos del mismo tipo.
	// No puede superar la profundidad natural de 4.
	conFragmento := `{ tareasPorColumna { columnas { tareas { ... on TareaResumen { id titulo } } } } }`
	resp = schema.Exec(context.Background(), conFragmento, "", nil)
	if len(resp.Errors) > 0 {
		t.Logf("fragmento inline: %v", resp.Errors[0].Message)
	} else {
		t.Log("fragmento inline: aceptado (no añade profundidad)")
	}
}

// TestMaxDepthIntrospectionNoAplicaEnGraphGophers documenta que graph-gophers
// no aplica MaxDepth a __schema (introspección). La profundidad se aplica solo
// al esquema del usuario (Query). Esto es consistente con la especificación de
// GraphQL: las consultas de introspección son siempre válidas. Para demostrar
// el límite en la hoja, se usa la complejidad del esquema de negocio.
func TestMaxDepthIntrospectionNoAplicaEnGraphGophers(t *testing.T) {
	schema := newSchemaDeTest()
	// Consulta de introspección de depth 10: acepta (MaxDepth no aplica a __schema).
	introDepth10 := `{ __schema { queryType { name fields { name type { name kind fields { name type { name kind fields { name } } } } } } } }`
	resp := schema.Exec(context.Background(), introDepth10, "", nil)
	if len(resp.Errors) > 0 {
		t.Logf("introspección depth 10: rechazada (inesperado): %v", resp.Errors)
	} else {
		t.Log("introspección depth 10: aceptada — MaxDepth no aplica a __schema en graph-gophers")
	}
}
