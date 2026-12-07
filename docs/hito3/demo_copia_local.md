# Guion de la demostración · copia local + copia publicada

Minuto a minuto del tramo 5:00–6:30 del enunciado (IA y MCP), con la copia
local (`docker compose`) y la publicada (Render). Cada paso dice qué abrir,
qué enviar y qué debe verse, para evidenciarlo en la presentación.

Verificado el 6 de diciembre de 2026 contra la copia local levantada con
`docker compose --env-file .env.docker up -d` y contra
`https://notix-proyect.onrender.com`.

---

## 0 · Antes de la clase (checklist)

1. **Copia local arriba** (desde la raíz del proyecto):
   ```
   docker compose --env-file .env.docker up -d
   ```
   Comprobar: `http://localhost:8080/salud` responde `ok`.
   El `compose.yaml` fija `GEMINI_API_KEY: clave-invalida-demo` a propósito:
   la IA de la copia local SIEMPRE falla, que es lo que el enunciado pide
   demostrar.
2. **Cliente apuntando a la copia local**: en `cliente/.env.local`,
   `VITE_API_URL=http://localhost:8080`, luego `npm run dev`
   → http://localhost:5173. Iniciar sesión como `propietaria@notix.test`.
3. **Bruno** con la carpeta `docs/hito3_bruno`, entorno **Local**.
4. **Visor del WebSocket**: abrir `http://localhost:5173/ws_demo.html`
   (copiado en `cliente/public`), campo URL en
   `ws://localhost:8080/ws`, token de la propietaria pegado, **Conectar**
   (debe quedar «Conectado»).
   El token sale de `POST /login` (la petición 0 de Bruno lo obtiene; para
   copiarlo, abrir la consola de Bruno o correr en PowerShell el login).
5. **Asistente MCP**: Claude (conector a `http://localhost:8080/mcp` o a
   `https://notix-proyect.onrender.com/mcp`, cabecera
   `Authorization: Bearer <token de la propietaria>`) o el MCP Inspector:
   ```
   npx @modelcontextprotocol/inspector
   ```
   (transporte Streamable HTTP, misma URL, mismo Bearer).

## 1 · IA funcionando (copiada publicada, clave buena)

- Desde el cliente publicado, abrir el tablero y el **asistente de IA**.
  Frase: «el viernes entregar el informe, prioridad alta».
- Qué se ve: la sugerencia llega (título, prioridad alta, fecha del
  viernes) y **cuánto tardó** (medido el 6-dic: **12,9 s**; la respuesta
  200 con `fecha_limite` correcta).
- Alternativa con Bruno: entorno `Render`, petición `4 IA interpretar`
  (200). La columna de tiempo de Bruno queda a la vista.
- Señalar el código: `internal/asistente/asistente.go` es la función del
  negocio (`Interpretar`); el proveedor es un adaptador
  (`internal/modelos/`), elegido por `PROVEEDOR_IA`.

## 2 · IA con el proveedor fallando (copia local, clave inválida)

El enunciado: «la misma con el proveedor fallando (clave inválida en su
compose). Dejen a la vista lo que responde y cuánto tardó».

- La clave inválida ya vive en el `compose.yaml`:
  `GEMINI_API_KEY: clave-invalida-demo`.
- Enviar **la misma función del negocio** contra la copia local:
  - con el cliente local (mismo modal, sesión abierta), o
  - con Bruno, entorno `Local`, petición `4 IA interpretar`.
- Qué se ve (verificado):
  - **Respuesta**: 503 `{"error":{"code":"no_disponible","message":"El
    asistente no está disponible en este momento. Puede llenar el
    formulario a mano."}}` — la API NO se cae, la persona puede seguir
    trabajando.
  - **Cuánto tardó**: 552 ms (Bruno lo muestra junto a la petición; el
    modal del cliente lo muestra en la pestaña de red del navegador).
  - Respaldo en el registro: `docker compose --env-file .env.docker logs api`
    muestra la línea `ia no disponible` con
    `gemini: respondió 400: API key not valid` y su `duracion_ms`.
- El guion de qué decir: misma función, otro resultado: el servidor
  responde controlado y el formulario a mano sigue disponible.

## 3 · Acción por MCP en lenguaje natural (el aviso llega por WebSocket)

- Con el visor del WebSocket ya conectado (paso 0.4) y la tarea a la vista,
  pedir al asistente, en lenguaje natural:
  «Pon en proceso la tarea "Tarea WS"» (o el título real de la tarea).
- El asistente llama a la herramienta `mover_tarea` del servidor MCP
  (`POST /mcp`, el token de la propietaria en `Authorization: Bearer`).
- Qué se ve: en el visor, en verde, sin recargar:
  `🔔 AVISO: {"tipo":"estado_cambiado","id":9,"estado":"en_proceso"}`
  (verificado: llega en el mismo segundo).
- Con el cliente: abrir el tablero en la otra ventana; el aviso llega sin
  recargar.
- Señalar el código: `internal/herramientas/` (el servidor MCP pasa el
  token del usuario al negocio: no puede hacer más de lo que la
  propietaria puede).

## 4 · Pagos y resiliencia (pasos 4 y 5 de la copia local, Bruno)

1. Bruno, entorno `Local`, `0 Preparar demo` → 201 (crea su propio
   tablero, columna y tarea; no toca datos de usuarios).
2. `1 Pago con cupón` → 202, `monto 100`, cupón `BIENVENIDA10`.
3. `2 Ver pago` → 200. Con pagos encendido, a los ~2 s pasa a
   `aprobado` con `monto_cobrado 90` (verificado).
4. Resiliencia: `docker compose --env-file .env.docker stop pagos`,
   repetir 0+1: 202 y estado `pendiente` (verificado), la API sigue
   respondiendo; `docker compose --env-file .env.docker start pagos`;
   repetir `2 Ver pago` → `aprobado`, cobrado una sola vez (verificado:
   estado=aprobado, cobrado=90).
5. `3 Cambio de estado` → 200; el aviso llega al visor del WebSocket
   (verificado) — es el paso 5 del enunciado.

## 5 · Qué decir si preguntan «¿y si el modelo falla?»

- La función del negocio (`asistente.Interpretar`) impone un límite de
  15 s; el error del proveedor se convierte en `ErrNoDisponible` y el
  handler responde 503. El servidor no se cae ni cuelga la petición
  (552 ms en la copia local).
