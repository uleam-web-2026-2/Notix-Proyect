package services

// Hito 3 · Las reglas de permiso, en el negocio.
// Hasta aquí, «solo el propietario cambia el estado» vivía solo en el
// middleware HTTP (RequireAuth + RoleForBoard en el handler). El servidor MCP
// es otra puerta y no pasa por ese middleware: si la regla se queda ahí,
// la IA se la salta. Por eso el servicio recibe Quien y aplica la regla.
//
// Quien no sabe de tokens ni de roles: solo sabe el ID y el nombre del
// usuario que pide. El permiso por tablero lo resuelve el servicio con
// AccessRepository, igual que antes. Las herramientas MCP solo pasan
// este Quien; el servicio decide.

// Quien es la persona que pide algo, como la ve el negocio.
// No sabe de JWT ni de roles: eso lo traduce quien arma el Quien (el
// handler HTTP o la herramienta MCP), con el mismo token.
type Quien struct {
	ID     uint
	Nombre string // para el log; nunca el token
}
