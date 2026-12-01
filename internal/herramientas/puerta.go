package herramientas

import (
	"context"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"notix/internal/services"
)

// autenticador es la interfaz mínima que necesita el guardia del MCP.
// La implementa *services.AuthService sin que este paquete importe GORM.
type autenticador interface {
	Authenticate(token string) (services.TokenClaims, error)
}

// Manejador es la ruta /mcp: el guardia del SDK con el mismo token de la API
// y el transporte Streamable HTTP.
func Manejador(srv *mcp.Server, tokens autenticador) http.Handler {
	verificar := func(_ context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
		claims, err := tokens.Authenticate(token) // misma firma y vencimiento que la API
		if err != nil {
			return nil, auth.ErrInvalidToken // 401
		}
		return &auth.TokenInfo{
			UserID: claims.Subject,
			Extra: map[string]any{
				"user_id": claims.UserID,
				"subject": claims.Subject, // ID como string, para el log
				"rol":     claims.Role,
			},
		}, nil
	}
	guardia := auth.RequireBearerToken(verificar, &auth.RequireBearerTokenOptions{
		AllowMissingExpiration: true, // Authenticate ya revisó el vencimiento
	})
	transporte := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return srv },
		&mcp.StreamableHTTPOptions{
			// Sin sesiones en memoria: cada petición trae su token y se
			// atiende sola. Si Render reinicia la API, el asistente sigue.
			Stateless: true,
			// En Render, el proxy entrega la petición desde ::1 con el Host
			// público: la protección de DNS rebinding del SDK la rechazaría
			// con 403. Aquí cada petición lleva su token, que suple eso.
			DisableLocalhostProtection: true,
		},
	)
	return tokenEnLaDireccion(guardia(transporte))
}

// tokenEnLaDireccion acepta también …/mcp?token=<token> porque el plan
// gratuito del asistente no siempre deja poner cabeceras. Si la petición
// no trae Authorization, copia el token de la dirección a la cabecera y
// el guardia lo revisa igual que siempre.
func tokenEnLaDireccion(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if t := r.URL.Query().Get("token"); t != "" && r.Header.Get("Authorization") == "" {
			r = r.Clone(r.Context())
			r.Header.Set("Authorization", "Bearer "+t)
		}
		siguiente.ServeHTTP(w, r)
	})
}
