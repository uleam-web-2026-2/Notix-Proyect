package herramientas

// TestMCPAutenticacion verifica que /mcp responde 200 con la lista de
// herramientas tanto cuando el token va en la cabecera Authorization: Bearer
// como cuando va en el parámetro ?token= de la URL.
// Si cualquiera de los dos devuelve 401, el MCP Inspector falla con
// "Dynamic Client Registration rejected" al intentar OAuth.

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"notix/internal/models"
)

func TestMCPAutenticacionBearerY_TokenParam(t *testing.T) {
	svc := nuevoSvc()
	srv := httptest.NewServer(Manejador(Nuevo(svc), authEnMemoria{}))
	t.Cleanup(srv.Close)
	url := srv.URL + "/mcp"

	tok := token("propietaria", 1, models.RolPropietario)

	for _, tc := range []struct {
		nombre string
		bearer bool
	}{
		{"Bearer", true},
		{"?token=", false},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			sesion, err := conectar(t, url, tok, tc.bearer)
			if err != nil {
				t.Fatalf("%s: no se pudo conectar (posible 401): %v", tc.nombre, err)
			}
			lista, err := sesion.ListTools(context.Background(), nil)
			if err != nil {
				t.Fatalf("%s: ListTools falló: %v", tc.nombre, err)
			}
			if len(lista.Tools) < 3 {
				t.Fatalf("%s: se esperaban ≥3 herramientas, llegaron %d", tc.nombre, len(lista.Tools))
			}
		})
	}
}

// nuevoSvc y authEnMemoria están definidos en herramientas_test.go.
// token y conectar también.
// Esta prueba solo verifica autenticación; los permisos los cubren
// TestCadaQuienVeSoloLoSuyo y TestLaIANoPuedeMasQueLaPersona.

// Comprobación adicional: sin token la conexión debe fallar.
func TestMCPSinTokenFalla(t *testing.T) {
	svc := nuevoSvc()
	srv := httptest.NewServer(Manejador(Nuevo(svc), authEnMemoria{}))
	t.Cleanup(srv.Close)
	url := srv.URL + "/mcp"

	tr := &mcp.StreamableClientTransport{Endpoint: url, MaxRetries: -1}
	cliente := mcp.NewClient(&mcp.Implementation{Name: "prueba", Version: "1"}, nil)
	_, err := cliente.Connect(context.Background(), tr, nil)
	if err == nil {
		t.Fatal("sin token se conectó: /mcp debe rechazar con 401")
	}
}

// Comprobación adicional: token inválido también falla.
func TestMCPTokenInvalidoFalla(t *testing.T) {
	svc := nuevoSvc()
	srv := httptest.NewServer(Manejador(Nuevo(svc), authEnMemoria{}))
	t.Cleanup(srv.Close)
	url := srv.URL + "/mcp"

	_, err := conectar(t, url, "token-que-no-existe", true)
	if err == nil {
		t.Fatal("con token inventado se conectó: /mcp debe rechazar con 401")
	}
}
