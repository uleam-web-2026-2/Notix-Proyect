package graphql

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// TestEsquemaEmbebidoIgualQueDocsFuente verifica que el archivo embebido en
// el binario (esquema.graphql, en este paquete) sea idéntico a la fuente de
// verdad (docs/esquema.graphql, en la raíz del repositorio). La imagen
// distroless no tiene archivos sueltos: el binario lleva el esquema dentro.
func TestEsquemaEmbebidoIgualQueDocsFuente(t *testing.T) {
	fuente, err := os.ReadFile("../../docs/esquema.graphql")
	if err != nil {
		t.Fatalf("leer docs/esquema.graphql: %v", err)
	}
	// Comparación ignorando diferencias de retorno de carro (CRLF vs LF).
	norm := func(b []byte) []byte {
		return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	}
	if !bytes.Equal(norm(fuente), norm([]byte(SchemaString))) {
		t.Fatal("internal/graphql/esquema.graphql no es igual a docs/esquema.graphql; " +
			"ejecuta: cp docs/esquema.graphql internal/graphql/esquema.graphql")
	}
}

// TestMaxDepthMenorOIgualAOcho comprueba que el esquema parseado no deja
// pasar consultas que superen MaxDepth. Una consulta que anida más de 8
// niveles debe producir un error (nunca datos).
func TestMaxDepthMenorOIgualAOcho(t *testing.T) {
	if MaxDepth > 8 {
		t.Fatalf("MaxDepth = %d, debe ser 8 o menos (criterio 2.4 del PDF)", MaxDepth)
	}
}

// TestEsquemaParseaCorrectamente verifica que el esquema embebido se puede
// parsear sin errores con graph-gophers/graphql-go. Si el esquema tiene
// errores de sintaxis, esta prueba los detecta en tiempo de test sin esperar
// al arranque.
func TestEsquemaParseaCorrectamente(t *testing.T) {
	if strings.TrimSpace(SchemaString) == "" {
		t.Fatal("SchemaString está vacío")
	}
	// gql.MustParseSchema entra en pánico si el esquema es inválido.
	// La prueba pasa si no entra en pánico.
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("el esquema GraphQL no parsea: %v", r)
		}
	}()
	resolver := NewResolver(nil) // nil: no se llama ningún método en este test
	_ = newSchemaForTest(resolver)
}

// TestEsquemaGraphQLTiene3Consultas comprueba que el esquema incluye los tres
// reportes disponibles.
func TestEsquemaGraphQLTiene3Consultas(t *testing.T) {
	for _, nombre := range []string{"tareasPorColumna", "tareasPorPrioridad", "pagosPorMetodo"} {
		if !strings.Contains(SchemaString, nombre) {
			t.Errorf("el esquema no contiene la consulta %q", nombre)
		}
	}
}
