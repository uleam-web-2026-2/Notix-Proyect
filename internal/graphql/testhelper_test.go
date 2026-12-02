package graphql

import (
	gql "github.com/graph-gophers/graphql-go"
)

// newSchemaForTest parsea el esquema con el resolver dado (MaxDepth real).
func newSchemaForTest(resolver *Resolver) *gql.Schema {
	return gql.MustParseSchema(SchemaString, resolver,
		gql.MaxDepth(maxDepth),
	)
}

// newSchemaForTestWithDepth parsea el esquema con un MaxDepth personalizado.
func newSchemaForTestWithDepth(depth int) *gql.Schema {
	return gql.MustParseSchema(SchemaString, NewResolver(nil),
		gql.MaxDepth(depth),
	)
}
