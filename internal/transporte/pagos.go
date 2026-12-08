package transporte

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"notix/internal/middleware"
	"notix/internal/models"
	"notix/internal/tableros"
)

// RutasDePago registra las dos rutas del pago en el mux.
// Ambas requieren sesión; que el tablero sea del usuario lo revisa el servicio.
func RutasDePago(mux *http.ServeMux, auth middleware.Authenticator, svc *tableros.Servicio) {
	mux.Handle("POST /tableros/{id}/pago", middleware.RequireAuth(auth, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pagarTablero(w, r, svc)
	})))
	mux.Handle("GET /tableros/{id}/pago", middleware.RequireAuth(auth, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		verPagoTablero(w, r, svc)
	})))
	mux.Handle("POST /tableros/{id}/pago/confirmar", middleware.RequireAuth(auth, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		confirmarPagoLocal(w, r, svc)
	})))
	mux.Handle("DELETE /tableros/{id}/pago", middleware.RequireAuth(auth, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cancelarPago(w, r, svc)
	})))
}

// PagoPeticion: lo que manda el formulario «Pago de prueba».
type PagoPeticion struct {
	Metodo  string `json:"metodo"`
	Tarjeta string `json:"tarjeta"`
	Cupon   string `json:"cupon"`
}

// PagoRespuesta: lo que el cliente necesita para mostrar el estado del pago.
type PagoRespuesta struct {
	TableroID    uint       `json:"tablero_id"`
	Metodo       string     `json:"metodo"`
	Referencia   string     `json:"referencia,omitempty"`
	Estado       string     `json:"estado"` // pendiente, aprobado o rechazado
	Monto        int        `json:"monto"`  // centavos
	Cupon        string     `json:"cupon"`
	MontoCobrado int        `json:"monto_cobrado"`
	Motivo       string     `json:"motivo"`
	ExpiraEn     *time.Time `json:"expira_en,omitempty"`
}

func nuevoPago(s tableros.SolicitudPago) PagoRespuesta {
	return PagoRespuesta{
		TableroID:    s.TableroID,
		Metodo:       s.Metodo,
		Referencia:   s.Referencia,
		Estado:       s.Estado,
		Monto:        s.Monto,
		Cupon:        s.Cupon,
		MontoCobrado: s.MontoCobrado,
		Motivo:       s.Motivo,
		ExpiraEn:     s.ExpiraEn,
	}
}

func pagarTablero(w http.ResponseWriter, r *http.Request, svc *tableros.Servicio) {
	id, ok := leerIDTablero(w, r)
	if !ok {
		return
	}
	var pedido PagoPeticion
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		escribirErrorPago(w, http.StatusBadRequest, "el cuerpo no es JSON válido")
		return
	}
	principal, ok := middleware.PrincipalFrom(r.Context())
	if !ok {
		writeUnauthorized(w)
		return
	}
	sol, err := svc.PagarConMetodo(id, principal.UserID, pedido.Metodo, pedido.Tarjeta, pedido.Cupon)
	if err != nil {
		responderErrorDePago(w, err)
		return
	}
	escribirJSON(w, http.StatusAccepted, nuevoPago(sol))
}

func confirmarPagoLocal(w http.ResponseWriter, r *http.Request, svc *tableros.Servicio) {
	principal, ok := middleware.PrincipalFrom(r.Context())
	if !ok {
		writeUnauthorized(w)
		return
	}
	if principal.Role != models.RolPropietario {
		escribirErrorPago(w, http.StatusForbidden, "solo el rol propietario puede confirmar un pago")
		return
	}
	id, ok := leerIDTablero(w, r)
	if !ok {
		return
	}
	var pedido struct {
		Comprobante string `json:"comprobante"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&pedido); err != nil && err != io.EOF {
		escribirErrorPago(w, http.StatusBadRequest, "el cuerpo JSON no es válido")
		return
	}
	sol, err := svc.ConfirmarPago(id, principal.UserID, pedido.Comprobante)
	if err != nil {
		responderErrorDePago(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, nuevoPago(sol))
}

func cancelarPago(w http.ResponseWriter, r *http.Request, svc *tableros.Servicio) {
	principal, ok := middleware.PrincipalFrom(r.Context())
	if !ok {
		writeUnauthorized(w)
		return
	}
	if principal.Role != models.RolPropietario {
		escribirErrorPago(w, http.StatusForbidden, "solo el rol propietario puede cancelar un pago")
		return
	}
	id, ok := leerIDTablero(w, r)
	if !ok {
		return
	}
	if _, err := svc.CancelarPago(id, principal.UserID); err != nil {
		responderErrorDePago(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func verPagoTablero(w http.ResponseWriter, r *http.Request, svc *tableros.Servicio) {
	id, ok := leerIDTablero(w, r)
	if !ok {
		return
	}
	principal, ok := middleware.PrincipalFrom(r.Context())
	if !ok {
		writeUnauthorized(w)
		return
	}
	sol, err := svc.VerPago(id, principal.UserID)
	if err != nil {
		responderErrorDePago(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, nuevoPago(sol))
}

func leerIDTablero(w http.ResponseWriter, r *http.Request) (uint, bool) {
	raw := r.PathValue("id")
	id, err := strconv.ParseUint(raw, 10, 32)
	if err != nil || id == 0 {
		escribirErrorPago(w, http.StatusBadRequest, "el id debe ser un número entero positivo")
		return 0, false
	}
	return uint(id), true
}

func responderErrorDePago(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, tableros.ErrInvalido):
		escribirErrorPago(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, tableros.ErrNoEsSuyo):
		escribirErrorPago(w, http.StatusForbidden, "este tablero no es suyo")
	case errors.Is(err, tableros.ErrPagoEnCurso):
		escribirErrorPago(w, http.StatusConflict, "este tablero ya tiene un pago pendiente o aprobado")
	case errors.Is(err, tableros.ErrSinPagos):
		escribirErrorPago(w, http.StatusNotFound, "este tablero todavía no tiene pagos")
	case errors.Is(err, tableros.ErrTransicion):
		escribirErrorPago(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, tableros.ErrInvalido):
		escribirErrorPago(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, tableros.ErrPagoVencido), errors.Is(err, tableros.ErrPagoAnulado):
		escribirErrorPago(w, http.StatusConflict, err.Error())
	case errors.Is(err, tableros.ErrNoExiste):
		escribirErrorPago(w, http.StatusNotFound, "tablero no encontrado")
	default:
		slog.Error("error en pago", "err", err.Error())
		escribirErrorPago(w, http.StatusInternalServerError, "error interno")
	}
}

func escribirJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func escribirErrorPago(w http.ResponseWriter, status int, msg string) {
	type errBody struct {
		Error string `json:"error"`
	}
	escribirJSON(w, status, errBody{Error: msg})
}

// AtenderCobros es la puerta de la cola para cobro_resuelto.
// Recibe el cuerpo del mensaje y lo pasa al servicio, igual que un manejador HTTP.
func AtenderCobros(svc *tableros.Servicio) func(context.Context, []byte) error {
	return func(_ context.Context, cuerpo []byte) error {
		var m tableros.CobroResuelto
		if err := json.Unmarshal(cuerpo, &m); err != nil {
			slog.Warn("cobro_resuelto descartado", "motivo", "JSON roto")
			return nil // un mensaje roto no se arregla reintentando: se descarta
		}
		err := svc.ResolverPago(m)
		if errors.Is(err, tableros.ErrNoExiste) || errors.Is(err, tableros.ErrInvalido) || errors.Is(err, tableros.ErrPagoAnulado) || errors.Is(err, tableros.ErrPagoVencido) {
			slog.Warn("cobro_resuelto descartado", "clave", m.Clave, "motivo", err.Error())
			return nil
		}
		if err == nil {
			slog.Info("cobro_resuelto", "clave", m.Clave, "tablero", m.TableroID, "estado", m.Estado)
		}
		return err // error de base: se reintenta
	}
}
