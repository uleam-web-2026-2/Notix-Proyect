package graphql

import (
	gql "github.com/graph-gophers/graphql-go"
)

// newSchemaForTest parsea el esquema con el resolver dado. Se usa en las
// pruebas unitarias para verificar el esquema sin levantar un servidor HTTP.
func newSchemaForTest(resolver *Resolver) *gql.Schema {
	return gql.MustParseSchema(SchemaString, resolver,
		gql.MaxDepth(maxDepth),
	)
}
