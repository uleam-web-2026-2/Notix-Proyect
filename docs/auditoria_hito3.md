# Auditoría Hito 3 · Notix · rama `mcp` (HEAD afdf461)

> Generada el 2026-11-xx a partir de la lectura completa del código.
> No se modificó ningún archivo para producirla.
> Referencia: `S11_Hito3_Servidor_Enunciado_y_rubrica.pdf`.
> Leyenda: ✅ cumple · ⚠️ parcial · ❌ no cumple · 📋 depende del equipo · ❓ no verificable sin correr

---

## Pilar 1 · El producto en uso (35 pts)

### 1.1 Terminado — 8 pts

| Comprobación | Estado | Evidencia en el código | Qué falta |
|---|---|---|---|
| ★ Contrato incluye todas las rutas del hito 2 | ✅ | `docs/openapi.yaml` — `/login`, `/ws`, `/tableros/{id}/tareas`, `/tareas`, `/tareas/{id}`, `/tareas/{id}/estado`, `/tableros/{id}/pago`, `/tareas/interpretar`, `/mcp`, `/salud` | — |
| Ninguna ruta dice `(plan)` | ❌ | `openapi.yaml` líneas 167, 188, 233–573 — 11 operaciones con `(plan)` en summary o description | Implementar o eliminar del contrato todas las operaciones `(plan)` |
| Cada ruta existe en la API publicada | ❌ | `internal/httpapi/router.go` — no registra `GET/POST /tableros`, `GET/PATCH/DELETE /tableros/{id}`, `POST /tableros/{id}/columnas`, `PATCH/DELETE /columnas/{id}`, `GET/POST /tableros/{id}/compartidos`, `DELETE /compartidos/{id}`, `GET/POST /tareas/{id}/comentarios`, `GET /usuarios/{id}`, `PATCH /tareas/{id}`, `DELETE /tareas/{id}` | Registrar las rutas en el router |
| `redocly lint` sin errores ni avisos | ❓ | No verificable sin correr | Ejecutar `redocly lint docs/openapi.yaml` con el `redocly.yaml` de la semana 7 |
| Cada POST del contrato tiene `example` válido | ❌ | Solo `POST /tareas/interpretar` (línea 108) y `POST /tableros/{id}/pago` (línea 338) tienen `example`; `POST /tareas`, `POST /login`, `POST /tableros`, `POST /tableros/{id}/columnas`, `POST /tableros/{id}/compartidos`, `POST /tareas/{id}/comentarios` no tienen `example` | Agregar `example` a cada POST |
| Cada ruta de la matriz rol×ruta usada por al menos una pantalla | ❌ | No existe `cliente/` | Pendiente frontend |
| Ninguna palabra prohibida a la vista | ❌ | No existe `cliente/` | Pendiente frontend |

**Núcleo del criterio:** el contrato necesita estar sin `(plan)` y cada ruta existir en la API. Mientras eso no se cumpla, el criterio vale 0.

---

### 1.2 Publicado — 5 pts

| Comprobación | Estado | Evidencia en el código | Qué falta |
|---|---|---|---|
| ★ API, pagos y MCP responden `GET /salud` con 200 por HTTPS | ❓ | Rutas implementadas en `router.go` y `pagos/main.go`; requiere publicación en Render | **Depende del equipo** publicar |
| Contrato abre desde dirección pública | ❓ | `api.html` existe en la raíz; requiere publicación | Publicar y agregar URL en la hoja |
| `og:title`, `og:description`, `og:image` en el cliente o página de entrada | ❌ | No existe `cliente/` | Pendiente frontend |
| Aviso de privacidad con los 6 títulos exactos | ✅ | `PrivacidadPage.tsx` y `docs/aviso_privacidad.md` incluyen los seis apartados y detallan los datos enviados a Gemini/Groq | Desplegar y comprobar `/privacidad` |
| Ruta de registro enlaza al aviso de privacidad | ✅ | `RegistroPage.tsx` enlaza a `/privacidad`; el backend registra en `POST /registro` | Comprobar el enlace en el sitio publicado |

---

### 1.3 Pruebas con usuarios — 12 pts

| Comprobación | Estado | Qué falta |
|---|---|---|
| ★ 5 pruebas P1–P5 en tabla con columnas del Anexo B y fecha | ❌ | 📋 Depende del equipo |
| Guion subido antes de la primera prueba | ❌ | 📋 Depende del equipo |
| Consentimiento marcado y declarado que no es del curso | ❌ | 📋 Depende del equipo |
| SUS con 10 respuestas y puntaje recalculado | ❌ | 📋 Depende del equipo |
| ≥3 problemas con commit posterior a la prueba y captura antes/después | ❌ | 📋 Depende del equipo |

> Toda la carpeta `docs/hito3/pruebas/` está vacía (no existe aún).

---

### 1.4 Llegada desde la red social — 10 pts

| Comprobación | Estado | Evidencia en el código | Qué falta |
|---|---|---|---|
| ★ Enlace a publicación con código de origen `?ref=` | ❌ | — | 📋 Depende del equipo publicar en red social |
| Analítica (Cloudflare Web Analytics) en la página, subida antes o el mismo día de la publicación | ❌ | No existe `cliente/` | Pendiente frontend + 📋 depende del equipo |
| Al entrar con `?ref=` aparece elemento `data-cupon` visible | ❌ | No existe `cliente/` | Pendiente frontend |
| Tabla de eventos en `docs/hito3/esquema.sql` con origen y 3 fechas | ❌ | `docs/hito3/esquema.sql` no incluye tabla de eventos del embudo (solo tiene `solicitudes_pago`, `cola.mensajes` y `cobros`) | Agregar tabla de eventos al esquema y al backend |
| Números de las 3 fuentes cuadran y están en la hoja | ❌ | — | 📋 Depende del equipo |

> **Bloqueo crítico:** no hay `POST /registro`, por lo que el embudo (guardar origen en el usuario) no puede funcionar. La tabla de eventos tampoco existe en el esquema.

---

## Pilar 2 · La tecnología (40 pts)

### 2.1 Microservicio de pagos — 9 pts

| Comprobación | Estado | Evidencia en el código | Qué falta |
|---|---|---|---|
| ★ Pagos responde `GET /salud` en su propia dirección | ❓ | `pagos/main.go` línea `http.HandleFunc("GET /salud", ...)` — requiere publicación | 📋 Publicación |
| `pagos/` tiene su propio proyecto y Dockerfile | ✅ | `pagos/go.mod`, `pagos/Dockerfile` | — |
| API principal no nombra tablas de pagos (ni viceversa) | ✅ | `docs/hito3/esquema.sql` — bases separadas; `internal/almacen/pagos.go` no toca tablas de pagos | — |
| Código de la API no hace HTTP a pagos; publica en la cola | ✅ | `internal/almacen/pagos.go` — inserta en `cola.mensajes` | — |
| Mensajes y campos = los de la hoja, ni más ni menos | ✅ | `internal/tableros/pago.go` — `PedidoCobro` y `CobroResuelto` coinciden con la hoja parte 4 | — |
| Al pagar con cupón, monto baja y estado cambia | ✅ | `internal/tableros/pagar.go` + `pagos/internal/cobros/cobros.go` + `TestLasDosTarjetasYElCupon` | Verificar en vivo |

---

### 2.2 Resiliencia — 4 pts

| Comprobación | Estado | Evidencia en el código | Qué falta |
|---|---|---|---|
| ★ Con pagos apagado, API sigue respondiendo y pago queda `pendiente` | ✅ | Diseño asíncrono: `Pagar` devuelve `202` sin esperar a pagos; estado inicial `PagoPendiente` | Verificar en vivo |
| Al encender pagos, se procesa solo en <1 min sin reenviar nada | ✅ | `internal/cola/cola.go` — `Escuchar` con intervalo de 2 s; `FOR UPDATE SKIP LOCKED` | Verificar en vivo |
| Clave de idempotencia en mensaje y columna UNIQUE | ✅ | `internal/tableros/pago.go` — `Clave string \`gorm:"uniqueIndex"\``; `docs/hito3/esquema.sql` — `clave text PRIMARY KEY` en `cobros` | — |
| Prueba nombrada en la hoja que envía el mismo pago 2 veces y cobra 1 | ✅ | `pagos/internal/cobros/cobros_test.go` — `TestMismoPagoDosVecesSeCobraUnaVez` | — |

---

### 2.3 WebSocket — 6 pts

| Comprobación | Estado | Evidencia en el código | Qué falta |
|---|---|---|---|
| ★ Al cambiar el estado, aviso con `id` llega al dueño del registro | ✅ | `internal/transporte/avisos.go` — `Enviar(fmt.Sprint(task.CreadorID), Aviso{Tipo:"estado_cambiado", ID:task.ID, Estado:target})` | Verificar con programa de revisión |
| Sin token, conexión se rechaza | ✅ | `avisos.go` — `Conectar` llama `Authenticate` antes de `websocket.Accept` | — |
| Otro usuario del mismo rol NO recibe ese aviso | ✅ | `avisos.go` — índice `canales` por `userID`, no broadcast; `AvisarCreacion` excluye al creador | Verificar con programa de revisión |
| Cliente muestra aviso sin recargar | ❌ | No existe `cliente/` | Pendiente frontend |
| `docs/decisiones.md` explica por qué WS y no SSE ni sondeo | ✅ | `docs/decisiones.md` — `## Semana 13 · los avisos en tiempo real`, D1 | — |

---

### 2.4 Reportes con GraphQL — 6 pts

| Comprobación | Estado | Evidencia en el código | Qué falta |
|---|---|---|---|
| ★ `/graphql` responde datos a 2 consultas de reportes con el rol correcto | ❌ | **No existe ningún archivo con GraphQL en el código** | Implementar `/graphql` completo |
| Sin token, rechaza | ❌ | No existe | — |
| Con rol incorrecto, rechaza | ❌ | No existe | — |
| Límite de profundidad (≤8) o complejidad configurado en el código | ❌ | No existe | — |
| `docs/esquema.graphql` existe | ❌ | `Test-Path docs/esquema.graphql` → `False` | Crear el archivo |
| Texto de cada consulta vive en `cliente/` | ❌ | No existe `cliente/` | Pendiente frontend |

> **Bloqueo crítico:** GraphQL no existe en ninguna rama. El criterio 2.4 (6 pts) vale 0.

---

### 2.5 Seguridad — 5 pts

| Comprobación | Estado | Evidencia en el código | Qué falta |
|---|---|---|---|
| ★ Sin token 401; con rol equivocado 403 | ✅ | `middleware/auth.go` — `RequireAuth`; `tarea_service.go` — `ErrForbidden` → `403` en `response.go` | — |
| CORS no devuelve `Allow-Origin` a origen ajeno | ✅ | `httpapi/cors.go` — solo responde si `Origin == frontendOrigin`; `TestFrontendCORSDoesNotAllowOtherOrigins` lo prueba | — |
| CORS acepta un único origen (no `*`) | ⚠️ | `cors.go` — origen hardcodeado a `"http://localhost:5173"`; en producción rechazará el origen real del cliente | Cambiar a variable de entorno `CORS_ORIGEN` |
| A más tardar en el intento 20 de login, 429 | ⚠️ | `router.go` — `httprate.LimitBy(5, time.Minute, ...)` en `POST /login`; 20 intentos en <1 min → el 6.° recibe 429 (cumple el criterio); si se espacian puede no llegar | Probable cumplimiento; verificar con el programa de revisión |
| Sin SQL concatenado con `+` o `fmt.Sprintf` | ✅ | Revisión completa de handlers, repositorios y queries sqlc — todos usan `?` o parámetros tipados | — |
| Sin secretos en el repositorio (`gitleaks`) | ✅ | Escaneo local `gitleaks git --redact` de 166 commits: sin hallazgos; CI ejecuta Gitleaks v8.30.1 | Repetir al cambiar historial o credenciales |
| Mínimo privilegio: usuario API ≠ dueño de la base | ⚠️ | `db/migrations/0003_minimum_privileges.sql` y `0004_api_queue_privileges.sql` fijan los permisos; el proceso debe tener configuradas `API_DB_USER` y `API_DB_PASSWORD` para no caer en el fallback `DB_*` | Verificar configuración de Render |

> **Nota sobre CORS:** cuando el cliente se publique en Render con un dominio real, el hardcode `localhost:5173` rechazará todas sus peticiones. Es un fallo bloqueante para la comprobación automática 2.5.

---

### 2.6 El producto usa IA — 4 pts

| Comprobación | Estado | Evidencia en el código | Qué falta |
|---|---|---|---|
| ★ Función de negocio usa modelo; llamada sale del servidor con clave en variables de entorno | ✅ | `internal/transporte/asistente.go` — `POST /tareas/interpretar`; claves en `GEMINI_API_KEY` / `GROQ_API_KEY` | — |
| Interfaz + 2 adaptadores elegidos con variable de entorno | ✅ | `internal/modelos/elegir.go` — `PROVEEDOR_IA=gemini\|groq`; interfaz `asistente.Modelo` | — |
| Con proveedor fallando, responde en <15 s con mensaje para el usuario | ✅ | `TIEMPO_ESPERA_SEGUNDOS` tiene máximo 15 s y reserva 2 s; el modelo recibe hasta 13 s por defecto; `ErrNoDisponible → 503` | Confirmar variable y despliegue en Render |
| Pasado el límite de uso (≤20 llamadas), 429 | ✅ | `httprate.Limit(h.Limite, time.Hour, ...)` por `userID`; límite default 10 (≤20) | Verificar con programa de revisión |
| Aviso de privacidad explica el tratamiento de datos del asistente | ✅ | `PrivacidadPage.tsx` y `docs/aviso_privacidad.md` explican el texto/contexto enviados y las condiciones publicadas de Gemini API y GroqCloud | Confirmar el plan/proveedor configurado y comprobar la página pública |

---

### 2.7 Servidor MCP — 6 pts

| Comprobación | Estado | Evidencia en el código | Qué falta |
|---|---|---|---|
| ★ Servidor MCP en su dirección con ≥3 herramientas, cada una con descripción y parámetros | ✅ | `internal/herramientas/herramientas.go` — 4 herramientas: `mis_tareas`, `ver_tarea`, `crear_tarea`, `mover_tarea` | Verificar con programa de revisión |
| Con token, herramienta de consulta devuelve sus datos | ✅ | `herramientas_test.go` prueba con servidor real vía SDK | Verificar con programa de revisión |
| Sin token, rechaza | ✅ | `herramientas/puerta.go` — `auth.RequireBearerToken` → `401` | — |
| Herramienta que cambia algo, con rol que no puede → rechaza y registro no cambia | ✅ | `mover_tarea` → `MoverParaQuien` → `ChangeState` → `ErrForbidden (403)` | Verificar con programa de revisión |
| Paquete `herramientas` no importa GORM, `database/sql` ni sqlc | ✅ | Revisión de imports en `herramientas.go` y `puerta.go` — ninguno | — |
| Cada herramienta escribe con `log/slog` | ✅ | `herramientas.go` — `registrar()` llama `slog.Info("mcp", ...)` | — |
| Desde asistente en lenguaje natural, acción llega por WebSocket | ❌ | No existe `cliente/` ni demostración con asistente real | Pendiente demostración en vivo |

---

## Pilar 3 · Arquitectura (25 pts)

### 3.1 El cambio anunciado — 10 pts

| Comprobación | Estado | Qué falta |
|---|---|---|
| ★ PR «Cambio del cliente» existe el lunes 7 a las 23:59 | ❌ | El docente publica el cambio el dom 6 a las 08:00 |
| `docs/hito3/prediccion.md` en commit anterior a los del cambio | ❌ | Futuro |
| ≥80 % de archivos tocados estaban predichos; ≥50 % de los predichos se tocaron | ❌ | Depende de la arquitectura |
| Líneas borradas < mitad de las agregadas | ❌ | Depende de la arquitectura |
| Ningún archivo de `pagos/` cambia | ❌ | Depende de la arquitectura |
| Tests existentes no se modifican y CI verde | ❌ | Depende de la arquitectura |

> Este criterio es completamente futuro. La arquitectura propuesta en este documento busca que se cumpla.

---

### 3.2 El cambio sorpresa — 4 pts

| Comprobación | Estado | Qué falta |
|---|---|---|
| ★ Abren un archivo por cada parte del cambio sorteado y señalan la línea | ❌ | Futuro (demostración en vivo) |
| Para cada parte dicen si sería agregar o modificar | ❌ | Futuro |

---

### 3.3 Pruebas que protegen — 6 pts

| Comprobación | Estado | Evidencia en el código | Qué falta |
|---|---|---|---|
| ★ CI corre `go test ./...` y está verde en el último commit antes del cierre | ⚠️ | `.github/workflows/pruebas.yml` corre `go test ./... -v` para la API y para pagos | CI existe pero **falta `govulncheck`** (ver 3.4) |
| Prueba del negocio que no importa GORM/sql/sqlc, con repositorio falso | ✅ | `internal/services/tarea_service_test.go` — `fakeTareaStore`, `fakeAccessStore`, `fakeAvisador`; no importa GORM | — |
| Prueba del negocio con `net/http/httptest` contra el router | ✅ | `internal/httpapi/router_integration_test.go` — `TestTaskAPIIntegration` con `httptest.NewRecorder` | — |
| Prueba de idempotencia del pago | ✅ | `pagos/internal/cobros/cobros_test.go` — `TestMismoPagoDosVecesSeCobraUnaVez` | — |
| Integración continua: GitHub Actions corre `go test ./...` en cada PR | ✅ | `.github/workflows/pruebas.yml` — trigger `push` y `pull_request` | — |

---

### 3.4 Mantenimiento — 5 pts

| Comprobación | Estado | Evidencia en el código | Qué falta |
|---|---|---|---|
| ★ CI corre `govulncheck ./...` sin vulnerabilidades alcanzables | ❌ | `.github/workflows/pruebas.yml` — **`govulncheck` no está en ningún step** | Agregar `go install golang.org/x/vuln/cmd/govulncheck@latest && govulncheck ./...` al workflow |
| Registros con `slog.NewJSONHandler`; sin atributos `password`, `contrasena`, `token`, `authorization`, `secreto` | ✅ | `main.go` — `slog.NewJSONHandler(os.Stdout, nil)`; revisión de todas las llamadas `slog.*` — ninguna expone tokens ni contraseñas | — |
| En todas las entidades, paquetes de manejadores no importan GORM/sql/sqlc | ✅ (parcial) | `internal/handlers/` — ninguna importación de GORM o sql; `internal/herramientas/` — ídem | Solo existen handlers de tareas y auth; cuando se implementen los de tableros/columnas/etc. hay que mantener la regla |
| `docs/decisiones.md` sección «Hito 3» con las 8 preguntas del apartado 5.4 | ❌ | Situación actual en `docs/decisiones.md`: | Ver tabla siguiente |

**Estado de las 8 preguntas del apartado 5.4:**

| # | Pregunta requerida | Estado | Dónde vive actualmente |
|---|---|---|---|
| 1 | Broker o tabla de pendientes para la cola | ❌ | No está en `docs/decisiones.md` bajo la sección «Hito 3» |
| 2 | Cómo se evita cobrar dos veces | ❌ | No está bajo «Hito 3» |
| 3 | WebSocket frente a SSE y sondeo | ✅ | `## Semana 13 · los avisos en tiempo real`, D1 — tiene «Qué elegimos», «Qué descartamos», «Por qué» |
| 4 | Por qué los reportes van por GraphQL y el resto por REST | ❌ | No existe (GraphQL no está implementado) |
| 5 | La plataforma del cliente | ❌ | Declarada en `docs/hito3_hoja.md` parte 1, pero no en `docs/decisiones.md` con el formato requerido |
| 6 | Qué cambiaron por las pruebas con usuarios | ❌ | No existe (pruebas con usuarios no realizadas) |
| 7 | Los dos proveedores de IA y cómo se cambia de uno a otro | ✅ | `## Semana 13 · hito 3 · IA`, D1/D2/D3 — tiene el formato correcto |
| 8 | Qué herramientas expone el servidor MCP y cuáles dejaron fuera | ✅ | `## Hito 3 · Guía 3 · MCP`, D1/D2 — tiene el formato correcto |

> El PDF exige que cada una tenga exactamente los títulos: «Qué elegimos», «Qué descartamos» y «Por qué» (la 6, «Qué cambiamos» y «Por qué»), **bajo una sección llamada «Hito 3»**. Las respuestas 3, 7 y 8 existen pero están dispersas en secciones de semana/guía, no consolidadas bajo «Hito 3».

---

## Resumen ejecutivo

| Estado | Criterio | Pts | Motivo principal |
|---|---|---|---|
| ✅ Núcleo cumple | 2.1 | 9 | Falta verificación en vivo |
| ✅ Núcleo cumple | 2.2 | 4 | Falta verificación en vivo |
| ⚠️ Parcial | 2.3 | 3/6 | Falta cliente |
| ❌ No cumple | 2.4 | 0 | GraphQL no existe |
| ⚠️ Parcial | 2.5 | 2/5 | CORS hardcodeado |
| ✅ Núcleo cumple | 2.6 | 4 | Falta verificación en vivo |
| ⚠️ Parcial | 2.7 | 3/6 | Falta cliente para demostración |
| ❌ No cumple | 1.1 | 0 | Rutas `(plan)` sin implementar |
| ❌ No cumple | 1.2 | 0 | Aviso incompleto, sin cliente |
| ❌ No cumple | 1.3 | 0 | 📋 Depende del equipo |
| ❌ No cumple | 1.4 | 0 | Sin registro, sin embudo |
| ❌ No cumple | 3.1 | 0 | Futuro |
| ❌ No cumple | 3.2 | 0 | Futuro (demostración) |
| ⚠️ Parcial | 3.3 | 3/6 | Falta `govulncheck` en CI |
| ❌ No cumple | 3.4 | 0 | Falta `govulncheck`, decisiones incompletas |

**Puntuación estimada actual (sin cliente, sin publicación):** ~19 / 100

**Problemas críticos que bloquean criterios completos:**

1. **GraphQL no existe** → 2.4 = 0 (6 pts perdidos)
2. **Rutas `(plan)` sin implementar** → 1.1 no puede ser nivel 2 (8 pts en riesgo)
3. **`govulncheck` no está en CI** → 3.4 no puede ser nivel 2 (5 pts en riesgo)
4. **No hay `POST /registro`** → embudo (1.4) bloqueado (10 pts en riesgo)
5. **CORS hardcodeado** → 2.5 falla en producción
6. **Aviso de privacidad**: el contenido visible fue completado; falta confirmar la página desplegada y que el proveedor/plan activo coincide con lo informado
7. **`docs/decisiones.md`** no tiene la sección «Hito 3» con las 8 preguntas en el formato requerido → 3.4 no puede ser nivel 2
8. **`docs/hito3/esquema.sql`** no incluye la tabla de eventos del embudo → 1.4 falla

---

## Lo que depende exclusivamente del equipo (no es código)

- Publicar la API, pagos y el cliente en Render con HTTPS
- Realizar las 5 pruebas con usuarios (P1–P5) con el formato del Anexo B
- Publicar en red social (TikTok / Instagram / Facebook / LinkedIn) con el enlace `?ref=`
- Agregar Cloudflare Web Analytics antes o el mismo día de la publicación
- Completar la hoja `docs/hito3_hoja.md` con las 10 partes requeridas
- Registrar en la hoja los números del embudo (tabla, analítica, red social)

---

## Propuesta de arquitectura para `api-completa`

> Esta sección propone la estructura. **Ningún cambio se hace hasta que el equipo confirme.**

### Principios (derivados del PDF apartado 5)

1. **Dependencia en una sola dirección:** `handlers` y `herramientas` → `services` → interfaces de repositorio. Los paquetes de manejadores y herramientas no importan `gorm.io`, `database/sql` ni código de sqlc.
2. **Reglas de negocio localizadas:** la máquina de estados como mapa registrado en un archivo propio. Agregar un estado nuevo = añadir una entrada al mapa, sin tocar `tarea_service.go`.
3. **DTOs separados de las entidades GORM:** ya existe para tareas (`handlers/tarea_dtos.go`). Se mantiene y extiende para tableros, columnas, etc.
4. **GraphQL en paquete propio:** `internal/graphql/` — sus resolvers llaman al servicio, no a la base.
5. **Pagos genérico:** el microservicio cobra lo que dice el mensaje. Las reglas de precio y de elegibilidad viven en la API (`tableros/pago.go`). No se toca `pagos/`.

### Estructura de paquetes propuesta

```
internal/
  handlers/
    auth_handler.go          (existe)
    tarea_handler.go         (existe — añadir PATCH y DELETE)
    tablero_handler.go       (nuevo)
    columna_handler.go       (nuevo)
    compartido_handler.go    (nuevo)
    comentario_handler.go    (nuevo)
    usuario_handler.go       (nuevo)
    tarea_dtos.go            (existe)
    tablero_dtos.go          (nuevo)
    columna_dtos.go          (nuevo)
    compartido_dtos.go       (nuevo)
    comentario_dtos.go       (nuevo)
  services/
    auth_service.go          (existe)
    tarea_service.go         (existe — extraer validTransition)
    registro_service.go      (nuevo)
    tablero_service.go       (nuevo)
    negocio/
      transiciones.go        (nuevo — mapa de transiciones válidas)
  repository/
    access_repository.go     (existe)
    account_repository.go    (existe — añadir Create para registro)
    tarea_repository.go      (existe)
    tarea_sqlc.go            (existe)
    tablero_repository.go    (nuevo)
    columna_repository.go    (nuevo)
    compartido_repository.go (nuevo)
    comentario_repository.go (nuevo)
  graphql/
    handler.go               (nuevo)
    schema.go                (nuevo)
    resolvers.go             (nuevo)
  herramientas/              (existe, no se toca)
  transporte/                (existe, no se toca)
  models/                    (existe — añadir campos origen y acepta_contacto a Cuenta)
  almacen/                   (existe — añadir implementaciones nuevas)
```

### Simulación de los tres cambios sorpresa (PDF apartado 5.2)

#### Cambio A — Un campo nuevo en la entidad principal (ej.: `telefono_contacto` en `Tablero`)

| Archivo | Acción |
|---|---|
| `db/schema.sql` | Modificar — ADD COLUMN |
| `internal/models/models.go` | Modificar — añadir campo |
| `internal/handlers/tablero_dtos.go` | Modificar — añadir campo a DTO entrada y respuesta |
| `internal/repository/tablero_repository.go` | Modificar — incluir campo en la consulta |
| `docs/openapi.yaml` | Modificar — añadir propiedad al schema |

**Total: 5 archivos. `tarea_service.go`, `tableros/pago.go` y `pagos/` no se tocan.**

#### Cambio B — Un estado nuevo en la máquina de estados (ej.: `archivado`)

| Archivo | Acción |
|---|---|
| `internal/services/negocio/transiciones.go` | Modificar — añadir entradas al mapa |
| `internal/services/negocio/transiciones_test.go` | Modificar — añadir casos |
| `db/schema.sql` | Modificar — ampliar CHECK constraint |
| `docs/openapi.yaml` | Modificar — añadir valor al enum |
| `internal/transporte/avisos.go` | Modificar (solo si el nuevo estado tiene aviso especial) |

**Total: 4–5 archivos. `tarea_service.go` no se toca porque la lógica de transición vive en `negocio/transiciones.go`. `pagos/` no se toca.**

#### Cambio C — Un reporte nuevo (ej.: tareas por fecha límite)

| Archivo | Acción |
|---|---|
| `docs/esquema.graphql` | Modificar — añadir campo al schema |
| `internal/graphql/resolvers.go` | Modificar — añadir función resolvedor |
| `internal/repository/reporte_repository.go` | Crear o modificar — añadir consulta |
| `cliente/src/api/graphql/queries.ts` | Modificar — añadir texto de la consulta |

**Total: 3–4 archivos. `tarea_service.go`, `tablero_service.go` y `pagos/` no se tocan.**

### Decisión clave: máquina de estados como mapa registrado

**Situación actual:** `validTransition` es un `switch` en `internal/services/tarea_service.go`. Agregar un estado nuevo obliga a abrir ese archivo.

**Propuesta:** mover la lógica a `internal/services/negocio/transiciones.go`:

```go
// transiciones.go
var transicionesValidas = map[string]map[string]bool{
    models.EstadoPendiente:  {models.EstadoEnProceso: true},
    models.EstadoEnProceso:  {models.EstadoPendiente: true, models.EstadoCompletado: true},
    models.EstadoCompletado: {models.EstadoEnProceso: true},
}

func EsValida(from, to string) bool {
    return transicionesValidas[from][to]
}
```

`tarea_service.go` llama `negocio.EsValida(from, to)` y no cambia cuando se agrega un estado.

**Por qué:** el cambio sorpresa B es exactamente "un estado nuevo"; con este diseño el diff del PR solo toca `transiciones.go`, que es predecible. La predicción acertaría en el 100 % para ese cambio.

**Condición:** los tests existentes (`TestValidTransition` en `services/tarea_service_test.go`) no se modifican; se mueven a `negocio/transiciones_test.go` y el test original sigue pasando al llamar `negocio.EsValida`.

---

## Decisiones pendientes de aprobación

Las siguientes decisiones están propuestas pero **no se registran en `docs/decisiones.md` ni se implementan** hasta que el equipo las apruebe:

| # | Decisión | Estado |
|---|---|---|
| D-arq-1 | Máquina de estados como mapa registrado en `negocio/transiciones.go` | Pendiente aprobación |
| D-arq-2 | DTOs de tableros, columnas, compartidos y comentarios en archivos propios dentro de `handlers/` | Pendiente aprobación |
| D-arq-3 | GraphQL en paquete separado `internal/graphql/`; resolvers llaman al servicio | Pendiente aprobación |
| D-arq-4 | Decisión 4 del PDF (GraphQL vs REST) y decisión 5 (plataforma del cliente) en `docs/decisiones.md` bajo sección «Hito 3» | Pendiente aprobación |
| D-cors | CORS por variable de entorno `CORS_ORIGEN`; valor por defecto `http://localhost:5173` | Pendiente aprobación |

### Decisiones ya aprobadas (registradas para referencia)

| # | Decisión |
|---|---|
| — | Precio del plan pro: 100 centavos (`PrecioPorTablero = 100` en `internal/tableros/pago.go`) ✅ implementado |
| — | Las guías son plantillas; manda el PDF del Hito 3 |
| — | Estructura de ramas: `api-completa` desde `mcp`, `cliente` desde `api-completa` (pendiente de confirmar la rama `api-completa`) |

---

*Fin de la auditoría. Ningún archivo fue modificado para producirla.*
