// cmd/ws_pago_test/main.go — herramienta de verificación manual del aviso WebSocket pago_aprobado.
// Uso: go run ./cmd/ws_pago_test  (con la API y pagos corriendo)
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/coder/websocket"
)

const (
	apiBase  = "http://localhost:8080"
	correo   = "propietaria@notix.test"
	clave    = "Prop-demo-2026"
	tablero  = 4 // plan=prueba creado para esta prueba
	tarjeta  = "4242424242424242"
	wsOrigin = "http://localhost:5173"
)

func main() {
	// 1. Login
	token := login()
	fmt.Printf("✓ Login OK  token=%.20s…\n", token)

	// 2. Conectar WebSocket
	wsURL := "ws://localhost:8080/ws?token=" + url.QueryEscape(token)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	conn, _, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{wsOrigin}},
	})
	if err != nil {
		log.Fatalf("websocket.Dial: %v", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "")
	fmt.Println("✓ WebSocket conectado")

	// 3. Lanzar el pago en segundo plano (sin esperar la resolución)
	go func() {
		time.Sleep(500 * time.Millisecond) // dar tiempo al WS para estar listo
		pagar(token, tablero, tarjeta)
	}()

	// 4. Esperar el aviso pago_aprobado (hasta 25 s)
	fmt.Println("⏳ Esperando aviso pago_aprobado …")
	for {
		typ, msg, err := conn.Read(ctx)
		if err != nil {
			log.Fatalf("WS read: %v", err)
		}
		if typ != websocket.MessageText {
			continue
		}
		var aviso struct {
			Tipo   string `json:"tipo"`
			ID     uint   `json:"id"`
			Estado string `json:"estado"`
		}
		if err := json.Unmarshal(msg, &aviso); err != nil {
			fmt.Printf("  mensaje (no JSON): %s\n", msg)
			continue
		}
		fmt.Printf("  aviso recibido: tipo=%s id=%d estado=%s\n", aviso.Tipo, aviso.ID, aviso.Estado)
		if aviso.Tipo == "pago_aprobado" {
			fmt.Printf("✓ pago_aprobado recibido por WS  tablero_id=%d  plan=%s\n", aviso.ID, aviso.Estado)
			return
		}
		if aviso.Tipo == "pago_rechazado" {
			log.Fatal("✗ pago rechazado — verificar tarjeta")
		}
	}
}

func login() string {
	body, _ := json.Marshal(map[string]string{"correo": correo, "clave": clave})
	resp, err := http.Post(apiBase+"/login", "application/json", bytes.NewReader(body))
	if err != nil {
		log.Fatalf("login: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var r struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(raw, &r); err != nil || r.Token == "" {
		log.Fatalf("login no devolvió token: %s", raw)
	}
	return r.Token
}

func pagar(token string, tableroID int, tarjeta string) {
	body, _ := json.Marshal(map[string]string{"tarjeta": tarjeta, "cupon": ""})
	req, _ := http.NewRequest("POST", fmt.Sprintf("%s/tableros/%d/pago", apiBase, tableroID), bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("POST /pago error: %v", err)
		return
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	fmt.Printf("  POST /tableros/%d/pago → %d %s\n", tableroID, resp.StatusCode, raw)
}
