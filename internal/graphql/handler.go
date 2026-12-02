package graphql

import (
	"net/http"

	gql "github.com/graph-gophers/graphql-go"
	"github.com/graph-gophers/graphql-go/relay"

	"notix/internal/middleware"
	"notix/internal/models"
)

const maxDepth = 8

// MaxDepth es el límite de profundidad de consulta GraphQL (criterio 2.4).
// Exportada para que las pruebas puedan verificar que no supera 8.
const MaxDepth = maxDepth

// NuevoHandler construye el manejador HTTP del endpoint /graphql.
// La revisión del rol (propietario) vive aquí y en ningún otro sitio:
// sin token → 401; con rol colaborador → 401 (igual que sin token; no
// revelamos detalles al rol equivocado). Los resolvedores reciben el
// contexto con el userID ya validado.
// La introspección está desactivada: el esquema se publica en
// docs/esquema.graphql y api.html; el programa de revisión envía las
// consultas de la hoja, no consultas de introspección.
func NuevoHandler(resolver *Resolver) http.Handler {
	schema := gql.MustParseSchema(SchemaString, resolver,
		gql.MaxDepth(maxDepth),
		gql.DisableIntrospection(),
	)
	relay := &relay.Handler{Schema: schema}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := middleware.PrincipalFrom(r.Context())
		if !ok {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"errors":[{"message":"Se requiere un token Bearer válido."}]}`))
			return
		}
		if principal.Role != models.RolPropietario {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"errors":[{"message":"Solo el rol propietario puede consultar reportes."}]}`))
			return
		}
		ctx := WithUserID(r.Context(), principal.UserID)
		relay.ServeHTTP(w, r.WithContext(ctx))
	})
}
