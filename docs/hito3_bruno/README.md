# Colección Bruno · Hito 3 (Notix)

Peticiones para la demostración sobre la **copia local** (docker compose) y
sobre la copia publicada (Render). Cada petición declara sus códigos
esperados en la pestaña Tests; la columna de tiempo de Bruno queda a la
vista, que es lo que pide el enunciado para la IA.

## Entornos

- `Local`: `http://localhost:8080` — la copia local (`docker compose up`).
- `Render`: `https://notix-proyect.onrender.com` — la copia publicada.

## Peticiones

| # | Petición | Para qué sirve en la demo |
|---|---|---|
| 0 | Preparar demo | Sesión de la propietaria + tablero, columna y tarea propios. No toca datos de usuarios. |
| 1 | Pago con cupón | 202 con el descuento 100→90. Con pagos apagado queda «pendiente» (paso 4). |
| 2 | Ver pago | El estado del pago: pendiente con pagos caído, aprobado al volver. |
| 3 | Cambio de estado | Dispara el aviso del WebSocket (paso 5): conecte antes el visor. |
| 4 | IA interpretar | La función del negocio que llama al modelo: 200 con clave buena, 503 controlado con la clave inválida del compose. |

## Cómo se corre

En Bruno (aplicación): carpeta `docs/hito3_bruno`, entorno `Local`, y
ejecutar en orden 0 → 4. En la copia local, la IA responde 503 porque el
`compose.yaml` fija `GEMINI_API_KEY` inválida a propósito (así lo pide el
enunciado: «clave inválida en su compose»).

Con la CLI (evidencia repetible, como en el hito 2):

```
npx --yes @usebruno/cli@4.3.0 run --env Local
```

desde `docs/hito3_bruno`.

## Qué no está aquí

Las comprobaciones de GraphQL, 401/403/CORS y 429: se demuestran en el
repositorio y en vivo con la hoja; esta colección cubre los pasos de la
copia local (pagos, WebSocket, IA).
