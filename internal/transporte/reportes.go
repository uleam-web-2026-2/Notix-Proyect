package transporte

import (
	"context"
	"encoding/json"
	"net/http"

	graphql "github.com/graph-gophers/graphql-go"

	"notix/internal/middleware"
	"notix/internal/models"
	"notix/internal/tableros"
)

const esquemaReportesPagos = `
	type Query {
		pagosPorMetodo: [PagoPorMetodo!]!
	}
	type PagoPorMetodo {
		metodo: String!
		cantidad: Int!
		montoCobrado: Int!
	}
`

type queryReportesPagos struct {
	repositorio tableros.RepositorioReportePagos
}

type pagoPorMetodoGraphQL struct {
	metodo       string
	cantidad     int32
	montoCobrado int32
}

func (p pagoPorMetodoGraphQL) Metodo() string      { return p.metodo }
func (p pagoPorMetodoGraphQL) Cantidad() int32     { return p.cantidad }
func (p pagoPorMetodoGraphQL) MontoCobrado() int32 { return p.montoCobrado }

func (q *queryReportesPagos) PagosPorMetodo(context.Context) ([]pagoPorMetodoGraphQL, error) {
	resumen, err := q.repositorio.PagosPorMetodo()
	if err != nil {
		return nil, err
	}
	resultado := make([]pagoPorMetodoGraphQL, 0, len(resumen))
	for _, fila := range resumen {
		resultado = append(resultado, pagoPorMetodoGraphQL{
			metodo: fila.Metodo, cantidad: fila.Cantidad, montoCobrado: fila.MontoCobrado,
		})
	}
	return resultado, nil
}

type solicitudGraphQL struct {
	Query         string                 `json:"query"`
	OperationName string                 `json:"operationName"`
	Variables     map[string]interface{} `json:"variables"`
}

// RegistrarReportesGraphQL publica únicamente la consulta de resumen de pagos.
// El acceso requiere token válido y rol propietario.
func RegistrarReportesGraphQL(mux *http.ServeMux, auth middleware.Authenticator, repo tableros.RepositorioReportePagos) {
	query := &queryReportesPagos{repositorio: repo}
	schema, err := graphql.ParseSchema(esquemaReportesPagos, query, graphql.MaxDepth(8))
	if err != nil {
		panic("crear esquema GraphQL de pagos: " + err.Error())
	}
	mux.Handle("POST /graphql", middleware.RequireAuth(auth, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := middleware.PrincipalFrom(r.Context())
		if !ok {
			writeUnauthorized(w)
			return
		}
		if principal.Role != models.RolPropietario {
			escribirErrorPago(w, http.StatusForbidden, "solo el rol propietario puede ver reportes")
			return
		}
		var request solicitudGraphQL
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024))
		if err := decoder.Decode(&request); err != nil {
			escribirErrorPago(w, http.StatusBadRequest, "el cuerpo GraphQL no es JSON válido")
			return
		}
		response := schema.Exec(r.Context(), request.Query, request.OperationName, request.Variables)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(response)
	})))
}
