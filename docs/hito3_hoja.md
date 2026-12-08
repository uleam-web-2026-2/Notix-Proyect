# Hoja del Hito 3 — Notix

## Declaración del hito 3 · 2026-11-27

Pareja: (usuario de GitHub) · Producto: Notix

---

## Parte 1 · Direcciones y acceso

| Elemento | Valor |
|---|---|
| API | `https://notix-proyect.onrender.com` |
| Microservicio de pagos | `https://notix-proyect-1.onrender.com` |
| Cliente / página de entrada | `https://notix-mycd.onrender.com` |
| Servidor MCP | `https://notix-proyect.onrender.com/mcp` |
| Contrato publicado | `https://notix-mycd.onrender.com/api.html` |
| Ruta del registro | `POST /registro` |
| Aviso de privacidad | `https://notix-mycd.onrender.com/privacidad` |

**Usuarios de ejemplo:**

| Rol | Correo (en el cliente se muestra solo el nombre, nunca el correo) | Contraseña de ejemplo |
|---|---|---|
| Propietario | propietaria@notix.test | Prop-demo-2026 |
| Colaborador (acceso activo al tablero demo) | colaborador@notix.test | Colab-demo-2026 |
| Segundo colaborador (solo ve lo suyo) | colaborador2@notix.test | colab2-notix |

> Los correos terminan en @notix.test. En el cliente **nunca** se muestran en pantalla: «test» es
> palabra prohibida a la vista. El cliente muestra solo el nombre del usuario.

**Petición que cambia el estado de un registro:**

```
PATCH /tareas/{id}/estado
Authorization: Bearer <token-propietario>
Content-Type: application/json

{"estado": "en_proceso"}
```

Solo el propietario del tablero puede cambiar el estado. El colaborador recibe 403.

**Ruta que el colaborador no puede usar (403):**

```
DELETE /tableros/{id}
Authorization: Bearer <token-colaborador>
```

**Palabras de la lista «Datos creíbles» legítimas en Notix:**

- `prueba` → aparece en el formulario de pago con el texto «Pago de prueba»
  (texto exacto declarado en la hoja del hito 2 y en docs/decisiones.md).
- El plan del backend llamado `prueba` se muestra en pantalla como «Periodo gratuito»,
  nunca como «prueba». El texto «Pago de prueba» es el nombre oficial del formulario
  de demostración, no un dato de relleno.

---

## Parte 2 · El cliente

**Plataforma:** aplicación web (React + TypeScript + Vite).
**Cómo se abre:** `https://notix-mycd.onrender.com`

La tabla refleja rutas y textos del cliente. «—» significa que no aplica a una
pantalla estática o formulario sin consulta de datos.

| Rol | Pantalla | Ruta cliente | Rutas API que llama | Mensaje de carga | Mensaje sin datos | Mensaje de error |
|---|---|---|---|---|---|---|
| Público | Bienvenida | `/` | — | — | — | — |
| Público | Registro | `/registro` | `POST /registro` | «Creando tu cuenta…» y «Estamos conectando con el servidor, puede tardar un momento.» | — | 409: «Ese correo ya tiene una cuenta. Inicia sesión.»; 429: «Demasiadas solicitudes. Espera un momento.»; otros: mensaje de API o «No se pudo conectar con el servidor.» |
| Público | Inicio de sesión | `/login` | `POST /login` | «Iniciando sesión…» y «Estamos conectando con el servidor, puede tardar un momento.» | — | 401: «Correo o clave incorrectos.»; 429: «Demasiados intentos seguidos. Espera un momento e inténtalo de nuevo.»; otros: «No pudimos conectar con el servidor. Inténtalo de nuevo en unos minutos.» |
| Público | Aviso de privacidad | `/privacidad` | — | — | — | — |
| Propietario y colaborador | Mis tableros | `/tableros` | `GET /tableros`; `POST /tableros`; `PATCH /tableros/:id`; `DELETE /tableros/:id` | «Cargando tableros…» | «Aún no tienes tableros. Crea el primero.» | «No pudimos conectar con el servidor. Inténtalo de nuevo en unos minutos.»; las mutaciones muestran el mensaje de API o uno específico de la acción |
| Propietario y colaborador | Tablero Kanban | `/tableros/:id` | `GET /tableros/:id`; `GET /tableros/:id/columnas`; `GET /tableros/:id/tareas`; `POST /tableros/:id/columnas`; `PATCH /columnas/:id`; `DELETE /columnas/:id`; `POST /tareas`; `PATCH /tareas/:id`; `PATCH /tareas/:id/estado`; `DELETE /tareas/:id`; `GET /ws` | «Cargando tablero…», «Cargando columnas…» y «Cargando tareas…» | «Este tablero todavía no tiene columnas»; en una columna vacía, «Sin tareas en esta columna.» | Sin acceso: «No tienes acceso a este tablero.»; otro error: «No pudimos cargar el tablero. Inténtalo de nuevo.»; errores de datos: «No pudimos cargar las columnas. Inténtalo de nuevo.» / «No pudimos cargar las tareas. Inténtalo de nuevo.» |
| Propietario y colaborador | Comentarios (panel del tablero) | `/tableros/:id` | `GET /tareas/:id/comentarios`; `POST /tareas/:id/comentarios` | «Cargando comentarios…» | «Sin comentarios aún.» | «No pudimos cargar los comentarios.» (con botón «Reintentar»); crear: mensaje de API o «Error al crear el comentario.» |
| Propietario | Miembros del tablero | `/tableros/:id/miembros` | `GET /tableros/:id/compartidos`; `POST /tableros/:id/compartidos`; `DELETE /compartidos/:id` | «Cargando miembros…» | «Aún no hay colaboradores.» | 401/403: «No puedes ver los miembros de este tablero.»; otros: «No pudimos cargar los miembros. Inténtalo de nuevo.» |
| Propietario | Pago del tablero | `/tableros/:id/pago` | `GET /tableros/:id`; `GET /tableros/:id/pago`; `POST /tableros/:id/pago`; `GET /ws` | «Cargando tablero…» y «Consultando el estado del pago…» | «Sin pagos registrados.» (404 al consultar) | «No pudimos cargar el tablero. Inténtalo de nuevo.» o «No pudimos consultar el estado del pago. Inténtalo de nuevo.» (con botón «Reintentar»); errores al pagar: 409/422 muestran mensaje específico |
| Propietario | Reportes GraphQL | `/reportes` | `POST /graphql` (`tareasPorColumna` y `tareasPorPrioridad`) | «Cargando reportes…» | «Aún no tienes tareas en tus tableros.» | 403: «Solo el propietario puede ver reportes.»; otros: «No pudimos cargar los reportes. Inténtalo de nuevo.» |
| Propietario y colaborador | Mi perfil | `/perfil` | `GET /usuarios/:id` | «Cargando perfil…» | — | «No pudimos cargar tu perfil. Inténtalo de nuevo.» |
| Propietario | Asistente IA (modal del tablero) | `/tableros/:id` | `POST /tareas/interpretar` | «Interpretando tu frase…» | — | 429: «Usaste el asistente demasiadas veces en la última hora. Puedes seguir llenando el formulario a mano.»; 503: «El asistente no está disponible en este momento. Puedes llenar el formulario a mano.»; otros: «No se entendió la frase. Intenta con algo como: «el viernes entregar el informe».» o «No se pudo conectar con el servidor.» |

El colaborador comparte las pantallas de tableros, tablero, comentarios y perfil.
No ve Reportes, Miembros ni el botón de Pago; si intenta abrir directamente
Reportes o Pago, la API rechaza la petición. En el tablero puede crear tareas
y comentarios, pero no gestionar columnas ni cambiar estados.

---

## Parte 3 · Matriz rol × ruta

### Roles globales de cuenta

| Rol | Cómo se obtiene |
|---|---|
| `propietario` | Cualquier usuario que se registra por `POST /registro` |
| `colaborador` | Asignado al ser invitado a un tablero con `POST /tableros/{id}/compartidos` (nace activo) |

### Permisos por ruta

| Ruta | Propietario del tablero | Colaborador activo | Sin auth |
|---|:---:|:---:|:---:|
| `POST /registro` | — (pública) | — | 201 |
| `POST /login` | — (pública) | — | 200 / 401 |
| `GET /salud` | — (pública) | — | 200 |
| `GET /tableros` | 200 | 200 | 401 |
| `POST /tableros` | 201 | 201 | 401 |
| `GET /tableros/{id}` | 200 | 200 | 403 / 401 |
| `PATCH /tableros/{id}` | 200 | **403** | 401 |
| `DELETE /tableros/{id}` | 204 (sin pago vivo) / 409 | **403** | 401 |
| `POST /tableros/{id}/columnas` | 201 | **403** | 401 |
| `GET /tableros/{id}/columnas` | 200 | 200 | 401 |
| `PATCH /columnas/{id}` | 200 | **403** | 401 |
| `DELETE /columnas/{id}` | 204 | **403** | 401 |
| `GET /tableros/{id}/compartidos` | 200 | **403** | 401 |
| `POST /tableros/{id}/compartidos` | 201 | **403** | 401 |
| `DELETE /compartidos/{id}` | 204 | **403** | 401 |
| `GET /tableros/{id}/tareas` | 200 | 200 | 401 |
| `POST /tareas` | 201 | 201 | 401 |
| `GET /tareas/{id}` | 200 | 200 | 401 |
| `PATCH /tareas/{id}` | 200 (cualquier tarea) | 200 (solo las suyas) / 403 | 401 |
| `DELETE /tareas/{id}` | 204 (cualquier tarea) | 204 (solo las suyas) / 403 | 401 |
| `PATCH /tareas/{id}/estado` | 200 | **403** | 401 |
| `GET /tareas/{id}/comentarios` | 200 | 200 | 401 |
| `POST /tareas/{id}/comentarios` | 201 | 201 | 401 |
| `GET /usuarios/{id}` | 200 (con correo si es uno mismo) | ídem | 401 |
| `POST /tableros/{id}/pago` | 202 | **403** | 401 |
| `GET /tableros/{id}/pago` | 200 | **403** | 401 |
| `POST /tareas/interpretar` | 200 | 200 | 401 |
| `GET /ws` | (cualquier auth) | (cualquier auth) | rechaza sin token |
| `POST /graphql` | 200 con datos | **403** | 401 |
| `POST /mcp` (herramientas) | según herramienta | según herramienta | 401 |

---

## Parte 4 · Pagos como microservicio

### 4.1 Tabla de la cola

| Campo | Tipo | Notas |
|---|---|---|
| `id` | bigserial PK | orden de llegada |
| `tema` | text | `cobro_pedido` o `cobro_resuelto` |
| `cuerpo` | jsonb | el mensaje completo |
| `creado_en` | timestamptz | automático |
| `procesado_en` | timestamptz | NULL mientras esté pendiente |

Nombre de la tabla: `cola.mensajes` (esquema `cola` en la base principal `notix`).

**Justificación (Decisión 1):** Se eligió una tabla de pendientes en PostgreSQL en lugar de un broker externo (RabbitMQ, Redis, NATS) porque Notix ya usa PostgreSQL. Guardar la solicitud de cobro y el mensaje en la misma transacción elimina la inconsistencia sin añadir infraestructura: si pagos se cae, el mensaje espera en `cola.mensajes` sin perderse y se procesa cuando vuelve. Ver `docs/decisiones.md`.

### 4.2 Contrato de mensajes

| Mensaje | Campos | Lo publica | Lo consume |
|---|---|---|---|
| `cobro_pedido` | clave: texto · tablero_id: entero · monto: entero (centavos) · cupon: texto · tarjeta: texto | API (`internal/almacen/pagos.go`) | Microservicio `pagos` |
| `cobro_resuelto` | clave: texto · tablero_id: entero · estado: `aprobado`\|`rechazado` · monto_cobrado: entero · motivo: texto | Microservicio `pagos` | API (`internal/transporte/pagos.go` → `tableros.ResolverPago`) |

### 4.3 Clave de idempotencia

Campo `clave` → `PRIMARY KEY` de la tabla `cobros` en la base `pagos`.
Si el mismo mensaje `cobro_pedido` llega dos veces, la segunda inserción falla con `ON CONFLICT DO NOTHING` y el cobro no se repite.

### 4.4 Prueba de idempotencia

`TestMismoPagoDosVecesSeCobraUnaVez` en `pagos/internal/cobros/cobros_test.go`.

### 4.5 Estado del tablero al pagar

El tablero pasa de `prueba` a `pro` cuando llega `cobro_resuelto` con `estado: aprobado`.
Ningún `PATCH` puede cambiar el plan directamente; solo `tableros.ResolverPago` lo escribe.

### 4.6 Tarjetas de demostración

| Número | Resultado |
|---|---|
| `4242 4242 4242 4242` | Aprobado |
| `4000 0000 0000 0002` | Rechazado |

---

## Parte 5 · Avisos por WebSocket

**Ruta:** `GET /ws?token=<token>` (el navegador no deja poner cabeceras en WebSocket).
Sin token válido: la conexión se rechaza con 401.
Cada aviso es un JSON con al menos `tipo` e `id`.

| Campo `tipo` | Campo `id` | Campo `estado` | Quién lo recibe |
|---|---|---|---|
| `estado_cambiado` | id de la tarea | nuevo estado | El creador de la tarea |
| `pago_aprobado` | id del tablero | `pro` | El dueño del tablero |
| `pago_rechazado` | id del tablero | `prueba` | El dueño del tablero |
| `tarea_nueva` | id de la tarea | — | Propietarios conectados (excepto el creador) |

Solo el creador del registro conectado recibe su aviso; otro usuario del mismo rol conectado **no** lo recibe.

**Decisión (D3):** Se usa WebSocket (y no SSE ni sondeo) porque el punto 3 del taller lo exige y porque los avisos de cambio de estado necesitan llegar en el momento, sin que el cliente tenga que preguntar. SSE bastaría para el flujo de un solo sentido, pero WebSocket cumple los mismos requisitos y es el que el enunciado pide. Ver `docs/decisiones.md`.

---

## Parte 6 · Reportes con GraphQL

**Endpoint:** `POST /graphql`
**Autenticación:** Bearer token requerido.
- Sin token: 401
- Con rol `colaborador`: 403 (o `errors` sin datos)

**MaxDepth:** 8 (configurado con `graph-gophers/graphql-go` v1.11.2).
**Introspección:** desactivada (`DisableIntrospection()`).
**Esquema:** `docs/esquema.graphql`

**Decisión (D4):** Los reportes van por GraphQL porque permiten que el cliente pida exactamente los campos que necesita (tablero, columnas, tareas) en una sola petición, con profundidad controlada. El resto de la API sigue siendo REST porque los recursos del negocio (crear tarea, cambiar estado) tienen contratos fijos que no se benefician de la flexibilidad de GraphQL. Ver `docs/decisiones.md`.

### Consulta 1 — Tareas por columna (rol propietario)

```graphql
{ tareasPorColumna { id titulo columnas { id nombre tareas { id titulo estado prioridad } } } }
```

### Consulta 2 — Tareas por prioridad (rol propietario)

```graphql
{ tareasPorPrioridad { id titulo prioridades { prioridad total } } }
```

### Consulta 3 — Pagos agrupados por método (rol propietario)

La misma ruta `POST /graphql` consulta los totales en el esquema principal. Cada método aparece en una fila independiente.

```graphql
{ pagosPorMetodo { metodo cantidad montoCobrado } }
```

La prueba `TestCriterio7_GraphQLAgrupaLosReportesPorMetodo` verifica que la respuesta conserve separados `deuna` y `efectivo`.

### Consulta que supera MaxDepth=8 (rechazada)

```graphql
{
  tareasPorColumna {
    columnas { tablero {
      columnas { tablero {
        columnas { tablero {
          columnas { id }
        }
      } }
    } }
  }
}
```

Respuesta:
```json
{"errors":[{"message":"Field \"id\" has depth 9 that exceeds max depth 8"}],"data":null}
```

---

## Parte 7 · Inteligencia artificial y herramientas MCP

### 7.1 La función de IA

El asistente convierte una frase en texto libre en una tarea sugerida.
La IA **no guarda nada**; la persona confirma con `POST /tareas`.

**Ruta:** `POST /tareas/interpretar`
**Límite:** 10 llamadas por usuario por hora (`LIMITE_IA_POR_HORA`). Pasado el límite: 429.

Ejemplo de petición:
```json
{"texto": "el viernes entregar el informe en la columna Por hacer"}
```

Respuesta 200:
```json
{"columna_id": 1, "titulo": "Entregar informe", "contenido": "", "prioridad": "media", "fecha_limite": "2026-12-05"}
```

### 7.2 Los dos proveedores

| Proveedor | Variable `PROVEEDOR_IA` | Modelo por defecto |
|---|---|---|
| Google Gemini | `gemini` | `gemini-2.0-flash-lite` |
| Groq | `groq` | `qwen/qwen3.8-27b` |

Cambiar de proveedor: cambiar `PROVEEDOR_IA` en Render. No toca `internal/asistente`.

**Decisión (D7):** Se eligieron dos adaptadores (Gemini y Groq) que cumplen la interfaz `asistente.Modelo` declarada en `internal/asistente`. El negocio no importa `net/http` ni `internal/modelos`: solo conoce la interfaz. Cambiar de proveedor es cambiar la variable de entorno. Para agregar un tercero basta con un archivo nuevo en `internal/modelos/` y un `case` en `Elegir`; `internal/asistente` no se toca. Ver `docs/decisiones.md`.

### 7.3 Herramientas del servidor MCP

**Dirección:** `https://notix-proyect.onrender.com/mcp`
**Autenticación:** `Authorization: Bearer <token>` o `?token=<token>` en la dirección.
**GET /salud:** mismo endpoint de la API (`/salud` responde `ok`).

| Herramienta | Qué hace | Cambia algo | Argumento de ejemplo | Rol que la rechaza |
|---|---|---|---|---|
| `mis_tareas` | Lista las tareas del tablero que la persona puede ver. Requiere `tablero_id`. Filtro opcional por `estado`. | No | `{"tablero_id": 1}` | — (cualquier miembro) |
| `ver_tarea` | Muestra una tarea por su número si tiene acceso al tablero. | No | `{"id": 5}` | Alguien sin acceso (403) |
| `crear_tarea` | Crea una tarea pendiente en la columna indicada, a nombre de quien la pide. | Sí | `{"columna_id": 1, "titulo": "Revisar PR", "prioridad": "alta"}` | — (cualquier miembro) |
| `mover_tarea` | Cambia el estado de una tarea (iniciar, pausar, completar, reabrir). | Sí | `{"id": 3, "estado": "en_proceso"}` | **Colaborador** (403) |

**Herramientas dejadas fuera (Decisión 8 — ver `docs/decisiones.md`):**
- `eliminar_tarea`: no se deshace; la IA puede malinterpretar la intención del usuario.
- `pagar_tablero`: requiere número de tarjeta que no debe pasar por un modelo de lenguaje.

---

## Parte 8 · El embudo

| Campo | Valor |
|---|---|
| Fecha de publicación en la red social | PENDIENTE |
| Analítica web | Cloudflare Web Analytics (`VITE_CF_TOKEN` en Render) |
| Enlace de publicación | `https://notix-mycd.onrender.com/?ref=tiktok` (u otro `?ref=`) |
| Usuarios llegados por enlace (tabla `eventos_embudo`) | PENDIENTE |
| Visitas desde la red social (Cloudflare) | PENDIENTE |
| Clics en el enlace (red social) | PENDIENTE |
| Usuarios que se registraron con `ref` | PENDIENTE |
| Usuarios que completaron el pago con cupón | PENDIENTE |

---

## Parte 9 · El cambio anunciado

El pull request [#2 · Cambio del cliente](https://github.com/uleam-web-2026-2/Notix-Proyect/pull/2) está abierto y dirigido a `cliente`. La predicción de los criterios 8 y 9 ya está en [`docs/hito3/prediccion.md` de la rama `main`](https://github.com/uleam-web-2026-2/Notix-Proyect/blob/main/docs/hito3/prediccion.md); su commit es anterior a la implementación.

La tabla contrasta esa predicción con los archivos que se tocaron al implementar efectivo y cancelación (criterios 8 y 9):

| Archivo predicho | Archivo tocado en los criterios 8 y 9 |
|---|---|
| `internal/tableros/pago.go` | Sí |
| `internal/tableros/pagar.go` | Sí |
| `internal/almacen/pagos.go` | Sí |
| `internal/transporte/pagos.go` | Sí |
| `internal/httpapi/router.go` | No |
| `internal/transporte/pagos_criterios_test.go` | Sí |

De los cinco archivos de código contados para la comparación, los cinco estaban previstos; se tocaron cinco de los seis archivos predichos. La documentación se excluye de esa métrica. La etapa de efectivo y cancelación añadió 655 líneas y eliminó 34.

La continuación añade DeUna y los reportes GraphQL agrupados por método. La ruta GraphQL principal y la interfaz muestran los métodos por separado; la prueba `TestCriterio7_GraphQLAgrupaLosReportesPorMetodo` comprueba la respuesta del esquema principal.

## Parte 10 · Recuadro de cumplimiento

- [x] ☑ Todo publicado con HTTPS — API: `https://notix-proyect.onrender.com` · Cliente: `https://notix-mycd.onrender.com`; pagos PENDIENTE de publicar
- [x] ☑ Contrato sin «(plan)» — `docs/openapi.yaml` y `docs/api.html`
- [x] ☑ Cliente completo de los dos roles — pantallas de propietario y colaborador implementadas
- [ ] ☐ Cinco pruebas con usuarios — PENDIENTE (`docs/hito3/pruebas/`)
- [ ] ☐ Embudo medido con analítica de un tercero — Cloudflare instalado; PENDIENTE publicación y datos
- [x] ☑ Pagos aparte, con su cola — `pagos/` con `go.mod` y `Dockerfile` propios; `cola.mensajes`
- [x] ☑ Pendiente con pagos caído y cobro una sola vez — diseño asíncrono + `TestMismoPagoDosVecesSeCobraUnaVez`
- [x] ☑ WebSocket con sesión — `GET /ws?token=` · sin token: rechaza
- [x] ☑ Reportes por GraphQL con límite — MaxDepth=8 · `pagosPorMetodo` separado por medio · `docs/esquema.graphql`
- [x] ☑ 401, 403, CORS y 429 — implementados en `internal/httpapi/router.go` y middleware
- [x] ☑ IA desde el servidor, con dos proveedores — Gemini y Groq · interfaz `asistente.Modelo`
- [x] ☑ Servidor MCP con los permisos del usuario — 4 herramientas · `Bearer` y `?token=`
- [x] ☑ Pull request del cambio — [PR #2](https://github.com/uleam-web-2026-2/Notix-Proyect/pull/2) abierto hacia `cliente`; la predicción está en `main` y precede a la implementación.
- [x] ☑ Integración continua en verde — `.github/workflows/pruebas.yml`
