// Package herramientas es el servidor MCP: la puerta por la que un
// asistente de IA usa el negocio con los permisos de la persona.
//
// Es otra puerta, como los handlers HTTP: llama al servicio y nunca a
// la base. Por eso no importa gorm, database/sql ni el código de sqlc.
package herramientas

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"notix/internal/models"
	"notix/internal/repository"
	"notix/internal/services"
)

// Tarea es lo que ve el asistente: equivalente al DTO de respuesta HTTP.
type Tarea struct {
	ID          uint       `json:"id"`
	Titulo      string     `json:"titulo"`
	Contenido   string     `json:"contenido"`
	Estado      string     `json:"estado"`
	Prioridad   string     `json:"prioridad"`
	FechaLimite *time.Time `json:"fecha_limite,omitempty"`
	ColumnaID   uint       `json:"columna_id"`
	CreadorID   uint       `json:"creador_id"`
}

func deTarea(t models.Tarea) Tarea {
	return Tarea{
		ID:          t.ID,
		Titulo:      t.Titulo,
		Contenido:   t.Contenido,
		Estado:      t.Estado,
		Prioridad:   t.Prioridad,
		FechaLimite: t.FechaLimite,
		ColumnaID:   t.ColumnaID,
		CreadorID:   t.CreadorID,
	}
}

// Parámetros de cada herramienta. La etiqueta jsonschema es la descripción
// que lee el asistente: escrita para él, no para un programador.
type (
	FiltroTareas struct {
		TableroID uint   `json:"tablero_id" jsonschema:"el número del tablero cuyas tareas se quieren listar"`
		Estado    string `json:"estado,omitempty" jsonschema:"opcional: pendiente, en_proceso o completado"`
	}
	ConID struct {
		ID uint `json:"id" jsonschema:"el número de la tarea"`
	}
	NuevaTarea struct {
		ColumnaID   uint   `json:"columna_id" jsonschema:"el número de la columna donde se crea la tarea"`
		Titulo      string `json:"titulo" jsonschema:"título de la tarea, máximo 150 caracteres"`
		Contenido   string `json:"contenido,omitempty" jsonschema:"descripción opcional, máximo 5000 caracteres"`
		Prioridad   string `json:"prioridad,omitempty" jsonschema:"opcional: baja, media o alta; por defecto media"`
	}
	CambioDeEstado struct {
		ID     uint   `json:"id" jsonschema:"el número de la tarea"`
		Estado string `json:"estado" jsonschema:"el estado nuevo: en_proceso o completado (o pendiente para pausar)"`
	}
	ListaDeTareas struct {
		Tareas []Tarea `json:"tareas"`
	}
)

// servicio es la interfaz mínima que usan las herramientas.
// Nunca importan gorm ni sqlc: llaman al servicio, que aplica las reglas.
type servicio interface {
	ListarParaQuien(q services.Quien, boardID uint) ([]models.Tarea, error)
	VerParaQuien(q services.Quien, taskID uint) (models.Tarea, error)
	CrearPorQuien(q services.Quien, columnID uint, title, content, prioridad string, fechaLimite *time.Time) (models.Tarea, error)
	MoverParaQuien(q services.Quien, taskID uint, target string) (models.Tarea, error)
}

// Nuevo arma el servidor MCP con las cuatro herramientas de Notix.
func Nuevo(s servicio) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "notix", Version: "1.0.0"}, nil)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "mis_tareas",
		Description: "Lista las tareas del tablero que la persona puede ver. Requiere tablero_id. Filtro opcional por estado.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in FiltroTareas) (*mcp.CallToolResult, ListaDeTareas, error) {
		q := quien(req)
		lista, err := s.ListarParaQuien(q, in.TableroID)
		salida := ListaDeTareas{Tareas: []Tarea{}}
		for _, t := range lista {
			salida.Tareas = append(salida.Tareas, deTarea(t))
		}
		return nil, salida, registrar("mis_tareas", q, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "ver_tarea",
		Description: "Muestra una tarea por su número, si la persona tiene acceso al tablero donde está.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ConID) (*mcp.CallToolResult, Tarea, error) {
		q := quien(req)
		t, err := s.VerParaQuien(q, in.ID)
		return nil, deTarea(t), registrar("ver_tarea", q, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "crear_tarea",
		Description: "Crea una tarea en la columna indicada, pendiente, a nombre de la persona que la pide.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in NuevaTarea) (*mcp.CallToolResult, Tarea, error) {
		q := quien(req)
		t, err := s.CrearPorQuien(q, in.ColumnaID, in.Titulo, in.Contenido, in.Prioridad, nil)
		return nil, deTarea(t), registrar("crear_tarea", q, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "mover_tarea",
		Description: "Cambia el estado de una tarea (iniciar, pausar, completar o reabrir). Solo quien es propietario del tablero puede hacerlo.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in CambioDeEstado) (*mcp.CallToolResult, Tarea, error) {
		q := quien(req)
		t, err := s.MoverParaQuien(q, in.ID, in.Estado)
		return nil, deTarea(t), registrar("mover_tarea", q, err)
	})

	return srv
}

// quien saca la sesión del token que revisó el guardia (ver puerta.go).
// La herramienta pasa este Quien al servicio; el servicio decide.
// La herramienta no tiene ningún if de permisos.
func quien(req *mcp.CallToolRequest) services.Quien {
	info := req.Extra.TokenInfo
	if info == nil {
		return services.Quien{}
	}
	id, _ := info.Extra["user_id"].(uint)
	subject, _ := info.Extra["subject"].(string)
	return services.Quien{ID: id, Nombre: subject}
}

// registrar deja constancia de lo que hizo la IA, para quién y con qué
// resultado. Traduce el error del negocio al mismo código que daría la API.
// Nunca registra el token.
func registrar(herramienta string, q services.Quien, err error) error {
	resultado := "ok"
	if err != nil {
		resultado = err.Error()
	}
	slog.Info("mcp", "herramienta", herramienta, "usuario", q.Nombre, "resultado", resultado)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, services.ErrForbidden):
		return errors.New("403: " + err.Error())
	case errors.Is(err, repository.ErrNotFound):
		return errors.New("404: tarea no encontrada")
	case errors.Is(err, services.ErrInvalidTransition):
		return errors.New("422: " + err.Error())
	case errors.Is(err, services.ErrInvalidInput):
		return errors.New("422: " + err.Error())
	default:
		return errors.New("500: no se pudo completar la operación")
	}
}
