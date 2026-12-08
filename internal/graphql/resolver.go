package graphql

import (
	"context"
	"fmt"

	gql "github.com/graph-gophers/graphql-go"

	"notix/internal/models"
	"notix/internal/services"
)

func idStr(id uint) gql.ID { return gql.ID(fmt.Sprintf("%d", id)) }

// Resolver: los dos reportes comparten la
// misma revisión de rol (en el handler HTTP, no aquí). Los resolvedores solo
// llaman al servicio y adaptan los tipos.
type Resolver struct {
	reportes *services.ReporteService
}

func NewResolver(reportes *services.ReporteService) *Resolver {
	return &Resolver{reportes: reportes}
}

// ── tareasPorColumna ───────────────────────────────────────────────────────

func (r *Resolver) TareasPorColumna(ctx context.Context) ([]*TableroConColumnasResolver, error) {
	userID, ok := UserIDFrom(ctx)
	if !ok {
		return nil, nil
	}
	filas, err := r.reportes.TareasPorColumna(userID)
	if err != nil {
		return nil, err
	}
	var out []*TableroConColumnasResolver
	for _, f := range filas {
		f := f
		out = append(out, &TableroConColumnasResolver{fila: f})
	}
	return out, nil
}

// ── tareasPorPrioridad ─────────────────────────────────────────────────────

func (r *Resolver) TareasPorPrioridad(ctx context.Context) ([]*TableroConPrioridadesResolver, error) {
	userID, ok := UserIDFrom(ctx)
	if !ok {
		return nil, nil
	}
	filas, err := r.reportes.TareasPorPrioridad(userID)
	if err != nil {
		return nil, err
	}
	var out []*TableroConPrioridadesResolver
	for _, f := range filas {
		f := f
		out = append(out, &TableroConPrioridadesResolver{fila: f})
	}
	return out, nil
}

// PagosPorMetodo resuelve el resumen agregado de solicitudes por método.
func (r *Resolver) PagosPorMetodo(ctx context.Context) ([]*PagoPorMetodoResolver, error) {
	if _, ok := UserIDFrom(ctx); !ok {
		return nil, nil
	}
	filas, err := r.reportes.PagosPorMetodo()
	if err != nil {
		return nil, err
	}
	resultado := make([]*PagoPorMetodoResolver, 0, len(filas))
	for _, fila := range filas {
		resultado = append(resultado, &PagoPorMetodoResolver{fila: fila})
	}
	return resultado, nil
}

// ── Tipos de respuesta ─────────────────────────────────────────────────────

type TableroConColumnasResolver struct {
	fila services.FilaTablaCols
}

func (r *TableroConColumnasResolver) ID() gql.ID     { return idStr(r.fila.Tablero.ID) }
func (r *TableroConColumnasResolver) Titulo() string { return r.fila.Tablero.Titulo }
func (r *TableroConColumnasResolver) Columnas() []*ColumnaConTareasResolver {
	var out []*ColumnaConTareasResolver
	for _, c := range r.fila.Columnas {
		c := c
		out = append(out, &ColumnaConTareasResolver{cc: c, padre: r})
	}
	return out
}

type ColumnaConTareasResolver struct {
	cc    services.ColConTareas
	padre *TableroConColumnasResolver // referencia hacia atrás para Columna.tablero
}

func (r *ColumnaConTareasResolver) ID() gql.ID     { return idStr(r.cc.Columna.ID) }
func (r *ColumnaConTareasResolver) Nombre() string { return r.cc.Columna.Nombre }
func (r *ColumnaConTareasResolver) Orden() int32   { return int32(r.cc.Columna.Orden) }

// Tablero: referencia hacia atrás. Devuelve el mismo objeto padre ya cargado:
// los datos son los mismos que ya vio el nivel superior, sin consulta extra.
func (r *ColumnaConTareasResolver) Tablero() *TableroConColumnasResolver { return r.padre }
func (r *ColumnaConTareasResolver) Tareas() []*TareaResumenResolver {
	var out []*TareaResumenResolver
	for _, t := range r.cc.Tareas {
		t := t
		out = append(out, &TareaResumenResolver{t: t, col: r})
	}
	return out
}

type TableroConPrioridadesResolver struct {
	fila services.FilaTablaProps
}

func (r *TableroConPrioridadesResolver) ID() gql.ID     { return idStr(r.fila.Tablero.ID) }
func (r *TableroConPrioridadesResolver) Titulo() string { return r.fila.Tablero.Titulo }
func (r *TableroConPrioridadesResolver) Prioridades() []*GrupoPrioridadResolver {
	var out []*GrupoPrioridadResolver
	for _, g := range r.fila.Prioridades {
		g := g
		out = append(out, &GrupoPrioridadResolver{g: g})
	}
	return out
}

type GrupoPrioridadResolver struct {
	g services.GrupoPrioridad
}

func (r *GrupoPrioridadResolver) Prioridad() string { return r.g.Prioridad }
func (r *GrupoPrioridadResolver) Total() int32      { return int32(r.g.Total) }

type PagoPorMetodoResolver struct {
	fila services.PagoPorMetodo
}

func (r *PagoPorMetodoResolver) Metodo() string      { return r.fila.Metodo }
func (r *PagoPorMetodoResolver) Cantidad() int32     { return r.fila.Cantidad }
func (r *PagoPorMetodoResolver) MontoCobrado() int32 { return r.fila.MontoCobrado }

type TareaResumenResolver struct {
	t   models.Tarea
	col *ColumnaConTareasResolver // referencia hacia atrás para Tarea.columna
}

func (r *TareaResumenResolver) ID() gql.ID        { return idStr(r.t.ID) }
func (r *TareaResumenResolver) Titulo() string    { return r.t.Titulo }
func (r *TareaResumenResolver) Estado() string    { return r.t.Estado }
func (r *TareaResumenResolver) Prioridad() string { return r.t.Prioridad }

// Columna: referencia hacia atrás. Devuelve la columna padre ya cargada,
// sin consulta extra a la base.
func (r *TareaResumenResolver) Columna() *ColumnaConTareasResolver { return r.col }
