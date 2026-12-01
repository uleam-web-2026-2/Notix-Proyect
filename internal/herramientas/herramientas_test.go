package herramientas

// Hito 3 · Paso 2.4 · Pruebas del servidor MCP con el cliente del SDK.
// Adaptadas de paso_2.4/herramientas_test.go (canchas → notix).
//
// Cada prueba levanta el servidor con httptest sobre un servicio en memoria
// y se conecta con el cliente MCP del SDK, como lo haría un asistente.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"notix/internal/models"
	"notix/internal/services"
)

// ── servicio en memoria ───────────────────────────────────────────────────

type svcEnMemoria struct {
	tareas []models.Tarea
	acceso map[uint]string // userID → rol en el tablero 1
}

func nuevoSvc() *svcEnMemoria {
	col := models.Columna{ID: 1, TableroID: 1}
	return &svcEnMemoria{
		tareas: []models.Tarea{
			{ID: 1, Titulo: "T1", Estado: models.EstadoPendiente, CreadorID: 1, ColumnaID: 1, Columna: col},
			{ID: 2, Titulo: "T2", Estado: models.EstadoPendiente, CreadorID: 2, ColumnaID: 1, Columna: col},
		},
		acceso: map[uint]string{
			1: models.RolPropietario, // propietaria
			2: models.RolColaborador, // colaborador
		},
	}
}

func (s *svcEnMemoria) rolPara(userID uint) string { return s.acceso[userID] }

func (s *svcEnMemoria) ListarParaQuien(q services.Quien, boardID uint) ([]models.Tarea, error) {
	if boardID != 1 || s.rolPara(q.ID) == "" {
		return nil, services.ErrForbidden
	}
	return s.tareas, nil
}

func (s *svcEnMemoria) VerParaQuien(q services.Quien, taskID uint) (models.Tarea, error) {
	if s.rolPara(q.ID) == "" {
		return models.Tarea{}, services.ErrForbidden
	}
	for _, t := range s.tareas {
		if t.ID == taskID {
			return t, nil
		}
	}
	return models.Tarea{}, services.ErrForbidden
}

func (s *svcEnMemoria) CrearPorQuien(q services.Quien, columnID uint, title, content, prioridad string, _ *time.Time) (models.Tarea, error) {
	if s.rolPara(q.ID) == "" {
		return models.Tarea{}, services.ErrForbidden
	}
	t := models.Tarea{
		ID:        uint(len(s.tareas) + 1),
		Titulo:    title,
		Contenido: content,
		Prioridad: prioridad,
		Estado:    models.EstadoPendiente,
		ColumnaID: columnID,
		CreadorID: q.ID,
		Columna:   models.Columna{ID: columnID, TableroID: 1},
	}
	s.tareas = append(s.tareas, t)
	return t, nil
}

func (s *svcEnMemoria) MoverParaQuien(q services.Quien, taskID uint, target string) (models.Tarea, error) {
	if s.rolPara(q.ID) != models.RolPropietario {
		return models.Tarea{}, services.ErrForbidden
	}
	for i, t := range s.tareas {
		if t.ID == taskID {
			if !validTransition(t.Estado, target) {
				return models.Tarea{}, fmt.Errorf("%w: %s -> %s", services.ErrInvalidTransition, t.Estado, target)
			}
			s.tareas[i].Estado = target
			return s.tareas[i], nil
		}
	}
	return models.Tarea{}, services.ErrForbidden
}

func validTransition(from, to string) bool {
	switch from {
	case models.EstadoPendiente:
		return to == models.EstadoEnProceso
	case models.EstadoEnProceso:
		return to == models.EstadoPendiente || to == models.EstadoCompletado
	case models.EstadoCompletado:
		return to == models.EstadoEnProceso
	default:
		return false
	}
}

// ── autenticador en memoria ───────────────────────────────────────────────

// authEnMemoria verifica tokens del formato "usuario:id:rol".
// Solo para pruebas: no usa JWT.
type authEnMemoria struct{}

func (authEnMemoria) Authenticate(token string) (services.TokenClaims, error) {
	// token = "nombre:userID:rol"
	partes := strings.SplitN(token, ":", 3)
	if len(partes) != 3 {
		return services.TokenClaims{}, services.ErrInvalidCredentials
	}
	var id uint
	if _, err := fmt.Sscanf(partes[1], "%d", &id); err != nil || id == 0 {
		return services.TokenClaims{}, services.ErrInvalidCredentials
	}
	claims := services.TokenClaims{UserID: id, Role: partes[2]}
	claims.Subject = partes[0] // nombre de usuario, para el log
	return claims, nil
}

// ── helpers de prueba ─────────────────────────────────────────────────────

func servidorMCP(t *testing.T) (string, *svcEnMemoria) {
	t.Helper()
	svc := nuevoSvc()
	srv := httptest.NewServer(Manejador(Nuevo(svc), authEnMemoria{}))
	t.Cleanup(srv.Close)
	return srv.URL + "/mcp", svc
}

// token construye un token legible por authEnMemoria.
func token(nombre string, id uint, rol string) string {
	return fmt.Sprintf("%s:%d:%s", nombre, id, rol)
}

// conBearer agrega la cabecera Authorization a cada petición.
type conBearer struct{ tok string }

func (c conBearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+c.tok)
	return http.DefaultTransport.RoundTrip(r)
}

func conectar(t *testing.T, url, tok string, bearer bool) (*mcp.ClientSession, error) {
	t.Helper()
	tr := &mcp.StreamableClientTransport{Endpoint: url, MaxRetries: -1}
	if bearer {
		tr.HTTPClient = &http.Client{Transport: conBearer{tok}}
	} else if tok != "" {
		tr.Endpoint += "?token=" + tok
	}
	cliente := mcp.NewClient(&mcp.Implementation{Name: "prueba", Version: "1"}, nil)
	sesion, err := cliente.Connect(context.Background(), tr, nil)
	if err == nil {
		t.Cleanup(func() { sesion.Close() })
	}
	return sesion, err
}

func llamar(t *testing.T, s *mcp.ClientSession, nombre string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: nombre, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func texto(r *mcp.CallToolResult) string {
	var b strings.Builder
	for _, c := range r.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

// ── tests ─────────────────────────────────────────────────────────────────

func TestListaLasHerramientasConDescripcionYParametros(t *testing.T) {
	url, _ := servidorMCP(t)
	s, err := conectar(t, url, token("propietaria", 1, models.RolPropietario), true)
	if err != nil {
		t.Fatal(err)
	}
	lista, err := s.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(lista.Tools) < 3 {
		t.Fatalf("hay %d herramientas, se esperaban al menos 3", len(lista.Tools))
	}
	for _, h := range lista.Tools {
		esquema, _ := json.Marshal(h.InputSchema)
		if h.Description == "" || !strings.Contains(string(esquema), `"properties"`) {
			t.Errorf("%s: sin descripción o sin parámetros: %s", h.Name, esquema)
		}
	}
}

func TestCadaQuienVeSoloLoSuyo(t *testing.T) {
	url, _ := servidorMCP(t)
	// Con Bearer y con ?token= para cubrir ambos caminos.
	for _, bearer := range []bool{true, false} {
		tok := token("colaborador", 2, models.RolColaborador)
		s, err := conectar(t, url, tok, bearer)
		if err != nil {
			t.Fatalf("bearer=%v: %v", bearer, err)
		}
		// Colaborador puede listar tareas de su tablero.
		res := llamar(t, s, "mis_tareas", map[string]any{"tablero_id": 1})
		if res.IsError {
			t.Fatalf("bearer=%v colaborador listar: %s", bearer, texto(res))
		}
		// Un usuario sin acceso al tablero recibe 403.
		tokForaneo := token("foraneo", 99, models.RolColaborador)
		sf, err := conectar(t, url, tokForaneo, bearer)
		if err != nil {
			t.Fatalf("bearer=%v foráneo conectar: %v", bearer, err)
		}
		resF := llamar(t, sf, "mis_tareas", map[string]any{"tablero_id": 1})
		if !resF.IsError || !strings.HasPrefix(texto(resF), "403") {
			t.Fatalf("bearer=%v foráneo debería recibir 403, obtuvo: %s", bearer, texto(resF))
		}
	}
}

func TestSinTokenSeRechaza(t *testing.T) {
	url, _ := servidorMCP(t)
	if _, err := conectar(t, url, "", false); err == nil {
		t.Fatal("sin token se conectó")
	}
	if _, err := conectar(t, url, "token-inventado", true); err == nil {
		t.Fatal("con un token inventado se conectó")
	}
}

func TestLaIANoPuedeMasQueLaPersona(t *testing.T) {
	url, svc := servidorMCP(t)

	// Colaborador intenta mover tarea → 403, la tarea no cambia.
	colab, _ := conectar(t, url, token("colaborador", 2, models.RolColaborador), true)
	res := llamar(t, colab, "mover_tarea", map[string]any{"id": 1, "estado": models.EstadoEnProceso})
	if !res.IsError || !strings.HasPrefix(texto(res), "403") || svc.tareas[0].Estado != models.EstadoPendiente {
		t.Fatalf("colaborador: %s · tarea quedó %s", texto(res), svc.tareas[0].Estado)
	}

	// Propietario mueve tarea → ok.
	prop, _ := conectar(t, url, token("propietaria", 1, models.RolPropietario), false)
	if res := llamar(t, prop, "mover_tarea", map[string]any{"id": 1, "estado": models.EstadoEnProceso}); res.IsError {
		t.Fatalf("propietaria mover: %s", texto(res))
	}

	// La misma máquina de estados: pendiente → completado está prohibido.
	res2 := llamar(t, prop, "mover_tarea", map[string]any{"id": 2, "estado": models.EstadoCompletado})
	if !res2.IsError || !strings.HasPrefix(texto(res2), "422") {
		t.Fatalf("transición prohibida: %s", texto(res2))
	}
}
