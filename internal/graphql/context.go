package graphql

import "context"

// contextKey es el tipo de clave de contexto de este paquete.
type contextKey int

const userIDKey contextKey = 1

// WithUserID almacena el ID del usuario autenticado en el contexto de la
// petición GraphQL. El handler HTTP lo llama antes de ejecutar la consulta.
func WithUserID(ctx context.Context, userID uint) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

// UserIDFrom extrae el ID del usuario del contexto. Devuelve (0, false) si
// no está, lo que solo ocurre si el handler dejó pasar la petición sin token
// (no debería: RequireAuth lo bloquea antes).
func UserIDFrom(ctx interface{ Value(any) any }) (uint, bool) {
	id, ok := ctx.Value(userIDKey).(uint)
	return id, ok && id != 0
}
