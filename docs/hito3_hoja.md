# Hoja del Hito 3

> La declaración original del 27 de noviembre de 2026 se conserva a continuación. El complemento posterior agrega el estado contrastado con el repositorio; los datos que requieren comprobación siguen marcados como pendientes.

## Declaración original · 2026-11-27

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

## Complemento con información del repositorio

> Información contrastada con el código y los documentos del repositorio. Las
> direcciones públicas, mediciones y comprobaciones que no constan se dejan
> pendientes; no se presentan resultados esperados como reales.

## Parte 1 · Direcciones y acceso

| Elemento | Valor |
|---|---|
| Dirección pública de la API | Pendiente de confirmar. `docs/hito3/ws_demo.html` configura `wss://notix-proyect.onrender.com/ws` para WebSocket; el repositorio no confirma que siga activo. En local: `http://localhost:8080`. |
| Dirección pública del microservicio de pagos | Pendiente de confirmar. `compose.yaml` publica el servicio local en `http://localhost:8091`. |
| Dirección pública del cliente o página de entrada | Pendiente de confirmar. En local, Vite usa `http://localhost:5173`. |
| Dirección pública del servidor MCP | Pendiente de confirmar. Está registrado en la API como `/mcp`; en local: `http://localhost:8080/mcp`. |
| Dirección pública del contrato | Pendiente de confirmar. El contrato del repositorio está en [`docs/openapi.yaml`](openapi.yaml). |
| Ruta de registro | `POST /registro`; pantalla del cliente `/registro`. |
| Ruta del aviso de privacidad | Pantalla `/privacidad`; documento [`docs/aviso_privacidad.md`](aviso_privacidad.md). |

### Usuarios de ejemplo

`database/database.go` intenta sembrar estas cuentas al ejecutar `migrate`. En
bases persistentes, el seed no reemplaza los hashes existentes de las dos
primeras cuentas. La tercera recibe una actualización explícita de hash. Confirma
el inicio de sesión en la base de la demostración antes de presentar las dos
primeras claves como funcionales allí.

| Usuario | Rol | Contraseña de demostración |
|---|---|---|
| `propietaria@notix.test` | propietario | `Prop-demo-2026` (seed; confirmar en la base objetivo) |
| `colaborador@notix.test` | colaborador | `Colab-demo-2026` (seed; confirmar en la base objetivo) |
| `colaborador2@notix.test` | colaborador | `colab2-notix` (el seed actualiza su hash) |

### Petición que cambia el estado de un registro

| Método y ruta | Cuerpo | Rol autorizado |
|---|---|---|
| `PATCH /tareas/{id}/estado` | `{"estado":"en_proceso"}`; valores permitidos: `pendiente`, `en_proceso`, `completado`. | Propietario del tablero. Transición inválida: `422`; colaborador: `403`. |

### Ruta que un rol no puede usar

| Rol | Método y ruta | Respuesta esperada |
|---|---|---|
| colaborador | `POST /graphql` | `403`; el handler permite reportes al rol propietario. |

### Palabras legítimas de la lista «Datos creíbles»

La lista fuente no aparece en los archivos revisados. No agrego palabras de
ejemplo; queda pendiente localizar o recibir esa lista.

| Palabra | Motivo |
|---|---|
| Pendiente | No se encontró la lista fuente para elegir palabras. |

## Parte 2 · El cliente

| Rol | Pantalla | Ruta de pantalla | Rutas de la API utilizadas | Mensaje de carga | Mensaje sin datos | Mensaje de error |
|---|---|---|---|---|---|---|
| propietario | Mis tableros | `/tableros` | `GET /tableros`; acciones: `POST /tableros`, `PATCH /tableros/{id}`, `DELETE /tableros/{id}` | “Cargando tableros…” | “Aún no tienes tableros. Crea el primero.” | “No pudimos conectar con el servidor. Inténtalo de nuevo en unos minutos.” |
| colaborador | Mis tableros | `/tableros` | `GET /tableros`; `POST /tableros` crea un tablero propio | “Cargando tableros…” | “Aún no tienes tableros. Crea el primero.” | “No pudimos conectar con el servidor. Inténtalo de nuevo en unos minutos.” |
| propietario | Tablero Kanban | `/tableros/{id}` | `GET /tableros/{id}`, `GET /tableros/{id}/columnas`, `GET /tableros/{id}/tareas`; operaciones de tareas/columnas; `GET /ws?token=…` | “Cargando tablero…” y “Cargando tareas…” | “Este tablero todavía no tiene columnas” | “No tienes acceso a este tablero.”; otras operaciones muestran avisos específicos o genéricos. |
| colaborador | Tablero Kanban | `/tableros/{id}` | Las mismas lecturas; puede crear tareas y comentarios, y editar o borrar sus propias tareas | “Cargando tablero…” y “Cargando tareas…” | “Este tablero todavía no tiene columnas” | “No tienes acceso a este tablero.”; acciones no permitidas: “No tienes permiso para hacer esto.” |
| propietario | Miembros del tablero | `/tableros/{id}/miembros` | `GET /tableros/{id}/compartidos`, `POST /tableros/{id}/compartidos`, `DELETE /compartidos/{id}` | Pendiente de transcribir; código en `cliente/src/pages/MiembrosPage.tsx` | “Aún no hay miembros invitados.” | “No puedes ver los miembros de este tablero.” |
| propietario | Pago del tablero | `/tableros/{id}/pago` | `GET /tableros/{id}/pago`, `POST /tableros/{id}/pago` | Pendiente de transcribir; código en `cliente/src/pages/PagoPage.tsx` | No aplica en la pantalla de pago | Mensajes definidos en `cliente/src/pages/PagoPage.tsx`; pendiente transcribir todos los casos. |
| propietario | Reportes | `/reportes` | `POST /graphql` (`tareasPorColumna`, `tareasPorPrioridad`) | “Cargando reportes…” | “Aún no tienes tareas en tus tableros.” | “Solo el propietario puede ver reportes.” |

## Parte 3 · Matriz rol × ruta

`propietario` y `colaborador` son roles de cuenta. En rutas de tablero, el acceso
también depende de que la persona sea dueña o miembro activo de ese tablero. `—`
indica que el código no exige sesión. Se anotan las respuestas de éxito para una
petición válida, salvo cuando se indique otra condición.

| Método y ruta | Sin sesión | Propietario | Colaborador |
|---|---|---|---|
| `GET /salud`, `GET /health` | `200` | `200` | `200` |
| `POST /login` | `200` credenciales válidas; `401` inválidas | Igual | Igual |
| `POST /registro` | `201`; `409` correo existente; `422` datos inválidos; `429` límite | Igual | Igual |
| `GET /ws?token=…` | `401` sin token válido | `101` con token y origen aceptados | `101` con token y origen aceptados |
| `GET /tableros` | `401` | `200` | `200` |
| `POST /tableros` | `401` | `201` | `201` |
| `GET /tableros/{id}` | `401` | `200` si dueña; `403` si ajena | `200` si miembro activo; `403` si ajeno |
| `PATCH /tableros/{id}` | `401` | `200` si dueña | `403` |
| `DELETE /tableros/{id}` | `401` | `204` si dueña y sin pago pendiente/aprobado; `409` si lo hay | `403` |
| `GET /tableros/{id}/columnas` | `401` | `200` si miembro | `200` si miembro |
| `POST /tableros/{id}/columnas` | `401` | `201` si dueña | `403` |
| `PATCH /columnas/{id}`, `DELETE /columnas/{id}` | `401` | `200` / `204` si dueña | `403` |
| `GET /tableros/{id}/tareas` | `401` | `200` si miembro | `200` si miembro |
| `GET /tareas/{id}` | `401` | `200` si miembro | `200` si miembro |
| `POST /tareas` | `401` | `201` si miembro | `201` si miembro |
| `PATCH /tareas/{id}` | `401` | `200` si miembro | `200` solo si creó la tarea; si no, `403` |
| `DELETE /tareas/{id}` | `401` | `204` si miembro | `204` solo si creó la tarea; si no, `403` |
| `PATCH /tareas/{id}/estado` | `401` | `200` si transición válida; `422` si no | `403` |
| `GET /tableros/{id}/compartidos` | `401` | `200` si dueña | `403` |
| `POST /tableros/{id}/compartidos` | `401` | `201` si dueña | `403` |
| `DELETE /compartidos/{id}` | `401` | `204` si dueña del tablero relacionado | `403` |
| `GET /tareas/{id}/comentarios` | `401` | `200` si miembro | `200` si miembro |
| `POST /tareas/{id}/comentarios` | `401` | `201` si miembro | `201` si miembro |
| `GET /usuarios/{id}` | `401` | `200` para sí misma o persona con tablero compartido; si no, `403` | Igual |
| `POST /tableros/{id}/pago` | `401` | `202` si el tablero es suyo; si no, `403` | `403` si no es dueña |
| `GET /tableros/{id}/pago` | `401` | `200` si el tablero es suyo; sin pagos, `404` | `403` si no es dueña |
| `POST /tareas/interpretar` | `401` | `200`, `422`, `429` o `503` según resultado | `200`, `422`, `429` o `503` según resultado |
| `POST /graphql` | `401` | `200` para consulta válida | `403` |
| `/mcp` (HTTP con Bearer) | `401` sin token válido | Token válido; permiso según herramienta y tablero | Token válido; permiso según herramienta y tablero; `mover_tarea` rechaza con `403` |

## Parte 4 · Mensajes de pagos

### Cola o tabla de pendientes

| Nombre |
|---|
| `cola.mensajes` en la base `notix` (definida en `database/database.go`). |

### Contrato de mensajes

| Nombre del mensaje | Campos | Quién lo publica | Quién lo consume |
|---|---|---|---|
| `cobro_pedido` | `clave`, `tablero_id`, `monto` (centavos), `cupon`, `tarjeta` | API | Microservicio `pagos` |
| `cobro_resuelto` | `clave`, `tablero_id`, `estado`, `monto_cobrado`, `motivo` | Microservicio `pagos` | API |

### Idempotencia y prueba

| Clave de idempotencia | Tabla y columna | Nombre de la prueba |
|---|---|---|
| `clave` única por solicitud | Base `pagos`, tabla `cobros`, columna `clave` (clave primaria) | `TestMismoPagoDosVecesSeCobraUnaVez` en `pagos/internal/cobros/cobros_test.go` (existe; no se ejecutó para esta hoja). |

## Parte 5 · Avisos por WebSocket

| Dirección | Tipo de aviso | Cuándo se emite | Quién lo recibe |
|---|---|---|---|
| `GET /ws?token=<JWT>` (local: `ws://localhost:8080/ws?token=…`; demo: `wss://notix-proyect.onrender.com/ws`) | `estado_cambiado` | Al cambiar el estado de una tarea | Conexiones del creador de la tarea; incluye ID de tarea y estado nuevo. |
| La misma conexión autenticada | `tarea_nueva` | Al crear una tarea | El código lo envía a conexiones de rol propietario, excluyendo el ID de quien creó la tarea; incluye ID de tarea. |
| La misma conexión autenticada | `pago_aprobado` / `pago_rechazado` | Al resolverse un pago | Dueño del tablero; el ID es el tablero e incluye el plan en `estado`. |

El endpoint valida el token antes de aceptar la conexión. La URL pública actual y
el funcionamiento del despliegue quedan pendientes de comprobar.

## Parte 6 · Reportes con GraphQL

En esta rama, `POST /graphql` requiere una sesión válida y solo permite el rol
`propietario`. El esquema está en `internal/transporte/reportes.go` y limita la
profundidad a 8.

### Consulta de pagos por método

| Consulta | Ejemplo GraphQL | Rol autorizado |
|---|---|---|
| Pagos agrupados por método | `{ pagosPorMetodo { metodo cantidad montoCobrado } }` | propietario |

La respuesta incluye una fila por método con el número de solicitudes y la suma
de `monto_cobrado` en centavos. La agregación se hace en
`internal/almacen/pagos.go`. `TestCriterio7_GraphQLAgrupaLosReportesPorMetodo`
comprueba que DeUna y efectivo aparezcan separados y que el rol colaborador
reciba `403`.

### Límite

| Límite configurado | Verificación |
|---|---|
| Profundidad máxima 8 (`graphql.MaxDepth(8)`) | Configurada en `internal/transporte/reportes.go`. La prueba de criterio 7 verifica agrupación y permiso; no hay una prueba específica de profundidad en esta rama. |

## Parte 7 · IA y servidor MCP

### Función de IA

| Función del negocio | Método y ruta | Cuerpo de ejemplo |
|---|---|---|
| Interpreta una frase y devuelve una sugerencia de tarea; no la guarda. La persona confirma con `POST /tareas`. | `POST /tareas/interpretar` | `{"texto":"el viernes entregar el informe en la columna Por hacer"}` |

### Proveedores y límite

| Proveedor | Variable para seleccionarlo | Límite de uso |
|---|---|---|
| Google Gemini (`gemini-2.0-flash-lite` por defecto) | `PROVEEDOR_IA=gemini`; clave `GEMINI_API_KEY` | 10 llamadas por usuario y hora por defecto; configurable de 1 a 20 con `LIMITE_IA_POR_HORA`. |
| Groq (`qwen/qwen3.8-27b` por defecto) | `PROVEEDOR_IA=groq`; clave `GROQ_API_KEY` | Mismo límite por usuario y hora. |

### Herramientas MCP

| Herramienta | Qué hace | Argumentos de ejemplo | Cambia datos | Rol que no puede usarla |
|---|---|---|---|---|
| `mis_tareas` | Lista tareas accesibles de un tablero; filtro `estado` opcional. | `{"tablero_id":1,"estado":"pendiente"}` | No | Persona sin acceso al tablero. |
| `ver_tarea` | Consulta una tarea si la persona puede acceder al tablero. | `{"id":1}` | No | Persona sin acceso a la tarea. |
| `crear_tarea` | Crea una tarea pendiente en una columna accesible. | `{"columna_id":1,"titulo":"Preparar informe","prioridad":"media"}` | Sí | Persona sin acceso al tablero de la columna. |
| `mover_tarea` | Cambia el estado de una tarea mediante el servicio de negocio. | `{"id":1,"estado":"en_proceso"}` | Sí | colaborador (`403`); solo propietario del tablero. |

## Parte 8 · El embudo

El repositorio contiene la tabla de eventos del embudo y la plantilla de respaldo,
pero no registra fecha/enlace de publicación ni resultados de analítica o conteos.
No sustituyo estas mediciones con las pruebas de usabilidad.

| Fecha de publicación | Enlace de la publicación | Analítica web utilizada |
|---|---|---|
| Pendiente | Pendiente | Pendiente |

| Fuente | Llegaron por el enlace | Se registraron | Completaron la operación con cupón | Evidencia |
|---|---:|---:|---:|---|
| Tabla propia | Pendiente de consultar `eventos_embudo` | Pendiente | Pendiente | No hay resultados de consulta guardados. |
| Analítica web | Pendiente | Pendiente | Pendiente | No consta proveedor ni captura. |
| Red social | Pendiente | Pendiente | Pendiente | [`docs/hito3/red_social/README.md`](hito3/red_social/README.md) está sin datos. |

## Parte 9 · El cambio anunciado

El pull request [#2 · Cambio del cliente](https://github.com/uleam-web-2026-2/Notix-Proyect/pull/2) está abierto y sin fusionar. La predicción para los criterios 8 y 9 está en [`docs/hito3/prediccion.md`](hito3/prediccion.md), en el commit `415d392`, anterior a la implementación.

La siguiente tabla compara la predicción con los archivos tocados para los criterios 8 y 9, hasta el commit `d7df25c` que los marca listos.

| Archivo predicho | Archivo tocado de verdad en los criterios 8 y 9 |
|---|---|
| `internal/tableros/pago.go` | Sí, `4657f5d` |
| `internal/tableros/pagar.go` | Sí, `4657f5d` |
| `internal/almacen/pagos.go` | Sí, `4657f5d` |
| `internal/transporte/pagos.go` | Sí, `4657f5d` |
| `internal/httpapi/router.go` | No |
| `internal/transporte/pagos_criterios_test.go` | Sí, `4657f5d` |

De los cinco archivos contados para la métrica, los cinco estaban predichos; se tocaron cinco de los seis predichos. `docs/` se excluye de esa métrica según el PDF. La etapa 8–9 agregó 657 líneas y eliminó 36. Ningún archivo de `pagos/` ni prueba preexistente fue modificado en el pull request.

## Parte 10 · Recuadro de cumplimiento

- [ ] Todo publicado con HTTPS — las direcciones públicas actuales no están verificadas.
- [x] Contrato sin «(plan)» — la búsqueda en `docs/openapi.yaml` no encontró esa marca.
- [ ] Cliente completo para los dos roles — hay pantallas y permisos en código, pero falta comprobar el criterio completo en despliegue.
- [ ] Cinco pruebas con sus cambios — el README de pruebas registra cinco filas y tres problemas, pero no están anotados los commits ni toda la relación de evidencias.
- [ ] Embudo medido con analítica de un tercero — no consta fuente ni medición.
- [x] Pagos aparte, con su cola — existen el servicio `pagos` y `cola.mensajes` en el código y en `compose.yaml`.
- [ ] Pago pendiente con pagos caído y cobro una sola vez — existe una prueba de idempotencia; no encontré evidencia de probar la caída del servicio de pagos.
- [x] WebSocket con sesión — el endpoint valida el token antes de aceptar la conexión; falta verificar el despliegue público.
- [x] Reportes por GraphQL con límite — `/graphql` configura `MaxDepth = 8`; las pruebas están en el repositorio, sin ejecutarlas para esta hoja.
- [x] 401, 403, CORS y 429 — implementados en middleware/handlers y con pruebas en código; no se afirma una prueba en producción.
- [x] IA desde el servidor, con dos proveedores — Gemini y Groq se seleccionan en servidor con `PROVEEDOR_IA`.
- [x] Servidor MCP con los permisos del usuario — valida Bearer y entrega la identidad al servicio de negocio compartido.
- [x] Pull request del cambio con su predicción — [PR #2 «Cambio del cliente»](https://github.com/uleam-web-2026-2/Notix-Proyect/pull/2) está abierto; `docs/hito3/prediccion.md` precede a la implementación y la parte 9 registra el contraste.
- [x] Integración continua en verde — el PR tiene ejecución de GitHub Actions con los trabajos `pagos` y `api` completados correctamente en su último commit.
