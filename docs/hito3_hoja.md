## Declaración del hito 3 · 2026-11-27

Pareja: (usuario de GitHub) · Producto: Notix

### 1. La plataforma del cliente

- **Elegimos:** aplicación web, con React.
- **Por qué, para nuestro negocio:** Notix es un gestor de tableros tipo Kanban
  orientado a equipos de trabajo que operan desde computadoras de escritorio y
  laptops. El navegador es la plataforma natural: no requiere instalación, se
  actualiza de forma transparente y permite acceso desde cualquier dispositivo
  con credenciales. Una app web cubre el caso de uso sin la fricción de
  distribución de una app nativa.
- **Cómo llega una persona desde la publicación de la red social:** el enlace
  abre la página de entrada de la aplicación web con el cupón ya cargado en el
  formulario de pago.

### Servidor MCP

- **Dirección:** `https://notix-proyect.onrender.com/mcp`
- **GET /salud:** es el mismo de la API (`https://notix-proyect.onrender.com/salud` responde `ok`).
- **Autenticación:** `Authorization: Bearer <token>` o `?token=<token>` en la dirección.
  El token se obtiene con `POST /login` (dura una hora).

### 2. El contrato de los mensajes de pagos

- **La cola:** tabla de pendientes `cola.mensajes`.
  Por qué: Notix ya usa PostgreSQL; guardar la solicitud y el mensaje en una
  sola transacción elimina la inconsistencia sin añadir infraestructura. Si el
  microservicio de pagos se cae, el mensaje espera sin perderse y se cobra
  cuando vuelve.

| Mensaje | Campos (nombre: tipo) | Lo publica | Lo consume |
| --- | --- | --- | --- |
| `cobro_pedido` | clave: texto · tablero_id: entero · monto: entero (centavos) · cupon: texto · tarjeta: texto | API | pagos |
| `cobro_resuelto` | clave: texto · tablero_id: entero · estado: aprobado o rechazado · monto_cobrado: entero · motivo: texto | pagos | API |

- **Clave de idempotencia:** el campo `clave`, que es `PRIMARY KEY` de la tabla
  `cobros` de pagos.
- **Prueba que lo comprueba:** `TestMismoPagoDosVecesSeCobraUnaVez`, en
  `pagos/internal/cobros`.
- **Estado de pagado:** el tablero pasa de `prueba` a `pro` cuando llega
  `cobro_resuelto` con `aprobado`.

---

## Parte 4 · Pagos como microservicio

### 4.1 Tabla de la cola

| Campo | Tipo | Notas |
| --- | --- | --- |
| `id` | bigserial PK | orden de llegada |
| `tema` | text | `cobro_pedido` o `cobro_resuelto` |
| `cuerpo` | jsonb | el mensaje completo |
| `creado_en` | timestamptz | automático |
| `procesado_en` | timestamptz | NULL mientras esté pendiente |

Nombre de la tabla: `cola.mensajes`

### 4.2 Clave de idempotencia

Campo `clave` → `PRIMARY KEY` de la tabla `cobros` en la base `pagos`.

### 4.3 Prueba

`TestMismoPagoDosVecesSeCobraUnaVez` en `pagos/internal/cobros`.

---

## Parte 7 · Inteligencia artificial

### 7.1 La función

El asistente convierte una frase en texto libre en una tarea sugerida.
La persona escribe, por ejemplo, «el viernes entregar el informe en la columna
Por hacer» y la API devuelve `{"columna_id": 1, "titulo": "Entregar informe", "contenido": ""}`.
La IA **no guarda nada**: la persona revisa la sugerencia y la confirma con
el `POST /tareas` de siempre.

### 7.2 La ruta y un ejemplo

```
POST /tareas/interpretar
Authorization: Bearer <token>
Content-Type: application/json

{"texto": "el viernes entregar el informe en la columna Por hacer"}
```

Respuesta 200:

```json
{"columna_id": 1, "titulo": "Entregar informe", "contenido": ""}
```

### 7.3 Los dos proveedores

| Proveedor | Variable `PROVEEDOR_IA` | Modelo por defecto |
| --- | --- | --- |
| Google Gemini | `gemini` | `gemini-2.0-flash-lite` |
| Groq | `groq` | `llama-3.3-70b-versatile` |

### 7.4 La variable que los cambia

`PROVEEDOR_IA=gemini` o `PROVEEDOR_IA=groq`. Cambiarla no toca el negocio
(`internal/asistente`): solo cambia el adaptador en `internal/modelos`.

### 7.5 El límite

**10 llamadas por usuario por hora.** Pasado ese límite la API responde 429.

---

## Parte 7 · Herramientas MCP

### 7.1 Las herramientas expuestas

| Herramienta | Qué hace | Cambia algo | Argumento de ejemplo | Rol que no puede usarla |
| --- | --- | --- | --- | --- |
| `mis_tareas` | Lista las tareas del tablero que la persona puede ver. Filtro opcional por estado. | No | `{"tablero_id": 1}` | — (cualquier miembro del tablero) |
| `ver_tarea` | Muestra una tarea por su número, si la persona tiene acceso al tablero. | No | `{"id": 5}` | Alguien sin acceso al tablero (403) |
| `crear_tarea` | Crea una tarea pendiente en la columna indicada, a nombre de quien la pide. | Sí | `{"columna_id": 1, "titulo": "Revisar PR", "prioridad": "alta"}` | — (cualquier miembro del tablero) |
| `mover_tarea` | Cambia el estado de una tarea (iniciar, pausar, completar o reabrir). | Sí | `{"id": 3, "estado": "en_proceso"}` | **colaborador** (403); solo propietario del tablero |

### 7.2 Estados válidos para mover_tarea

`pendiente → en_proceso`, `en_proceso → pendiente`, `en_proceso → completado`, `completado → en_proceso`.
De `pendiente` no se pasa directamente a `completado` (422).

### 7.3 Herramientas dejadas fuera

Ver `docs/decisiones.md`, pregunta 8.
