// Package graphql expone el endpoint /graphql de Notix.
// Solo el rol propietario (cuenta.rol = 'propietario') puede usar los
// reportes. Sin token: 401. Con rol colaborador: rechazo.
// El esquema vive en docs/esquema.graphql (fuente de verdad) y se embebe
// en el binario desde esta carpeta. Una prueba verifica que la copia sea
// idéntica al archivo en docs/.
package graphql

import (
	_ "embed"
)

//go:embed esquema.graphql
var SchemaString string
