# Notix · Hito 3 · Contexto y plan de trabajo

> Fuente de información para el agente. Este archivo recoge todo lo decidido y pedido hasta ahora.
> Léelo completo antes de actuar. Si algo de aquí choca con `S11_Hito3_Servidor_Enunciado_y_rubrica.pdf`, manda el PDF y avísame.
> No contiene secretos. No escribas aquí claves ni contraseñas.

---

## 0. Qué hacer al leer este archivo

1. Léelo entero y confírmame, con tus palabras y en pocas líneas, qué entendiste: proyecto, ramas, reglas, lo hecho y lo pendiente.
2. Revisa el estado real del repositorio (`git branch -a`, `git log --graph --oneline --all`, `git status`) y dime en qué fase estamos y si algo no coincide con este archivo.
3. Lo que no sepas, dímelo y te lo paso. No inventes, no simules y no asumas.
4. No escribas código hasta que yo confirme.
5. Guarda un resumen de este archivo en `.kiro/steering/` (sin secretos) para no depender del chat.

---

## 1. El proyecto y la fuente de verdad

- **Notix**: gestor de tableros tipo Kanban, en la web. Hay varios tableros; cada tablero tiene listas (columnas) con nombre; cada lista tiene tareas que se pueden mover. Se puede compartir un tablero y comentar tareas.
- **Documento que manda:** `S11_Hito3_Servidor_Enunciado_y_rubrica.pdf` (Hito 3, ULEAM, Hilo Servidor 2026-2). Todo lo que pide debe cumplirse tal cual.
- **Las guías 1 (pagos), 2 (IA) y 3 (MCP) eran una plantilla**, un ejemplo de cómo dar los pasos. No hay que seguirlas al pie de la letra. Se puede hacer distinto si se cumple el PDF. El ingeniero lo confirmó.
- El Hito 1 contiene el contexto original del sistema. Revisa su documentación en el proyecto.
- Los talleres (por ejemplo el 13) no cuentan para esta revisión.
- **El ingeniero revisa por ramas**, y lo que le importa es el backend y la arquitectura. El frontend lo mira sobre todo por su estética. Aún no sé qué rama abre para los criterios generales del repositorio (integración continua, `gitleaks`, hoja, `docs/`) ni si espera más microservicios que pagos. Son preguntas abiertas que le estoy haciendo.

### Fechas

| Fecha | Qué |
|---|---|
| Viernes 4 de diciembre | Cinco pruebas con usuarios hechas; pagos, IA y MCP funcionando |
| Domingo 6, 08:00 | El docente publica el cambio anunciado |
| Domingo 6, 23:59 | Cierre de la entrega (repositorio dentro de la organización de la materia) |
| Lunes 7, 23:59 | Cierra el pull request «Cambio del cliente» |
| 8 al 11 de diciembre | Demostraciones (doce minutos por pareja) |

---

## 2. Reglas de trabajo con el agente

- No inventes, no simules y no asumas. Si falta información o hay una duda, pregúntame.
- Si algo choca con el PDF del Hito 3, manda el PDF y avísame de la diferencia.
- Trabaja **por fases**. Al terminar cada paso dime qué hiciste, qué comprobaste y con qué resultado, qué quedó completo y qué pendiente. Si algo no se completó, repítelo.
- Al terminar cada fase: commit y push, y espera mi confirmación antes de la siguiente.
- Ejecuta las comprobaciones de verdad (pruebas, `curl`, consultas) y no las des por hechas.
- Los nombres del frontend (entidades, campos, rutas, estados) deben ser exactamente los del backend. Si hay diferencias, repórtalas y no cambies el backend por tu cuenta.
- Ninguna clave, contraseña ni token en el repositorio, en commits, en capturas ni en resúmenes. Las claves reales las pongo yo en mi `.env`. Tú no las generes ni las leas.
- **`pagos/` no se toca** sin avisarme (en el cambio anunciado no puede cambiar ningún archivo de `pagos/`).
- **Las pruebas que ya existen no se modifican, no se mueven ni se borran** (rúbrica 3.1). Las pruebas nuevas van en archivos nuevos.
- No hagas merge a `main`. No borres ni cierres ramas. No reescribas historia.
- Las carpetas de código de las guías (`S13_Hito3_GuiaX_codigo_por_pasos`) están en la raíz del proyecto, en `.gitignore`.
- Si una carpeta o un archivo no existe o falta información, avísame y espera.

### Formato del commit

```
<descripción concreta de lo que se hizo en esa fase>

Uso de IA - Copilot
```

- Sin `Co-authored-by`, coautores ni otros trailers.
- Sin la línea «Hecho por…» (esa solo se usó en la guía 2).
- La IA no figura como autor.

---

## 3. Ramas

| Rama | Contenido | Estado |
|---|---|---|
| `main` | Rama principal (llegó hasta `ia`) | No se toca sin mi confirmación |
| `pagos` | Guía 1: microservicio de pagos, cola, idempotencia | Hecha. Su mensaje se integró en `mcp` por merge `c28afef` |
| `ia` | Guía 2: función con IA, dos proveedores (commit `40d7bf8`) | Hecha |
| `mcp` | Guía 3: servidor MCP, permisos en el negocio. Contiene `pagos` e `ia` | Hecha (HEAD `afdf461` al hacer la auditoría) |
| `api-completa` | Desde `mcp`. Todo lo que el PDF exige y que no es de esas tres | **En trabajo.** Va por la Fase 2 cerrada (`f9655b1`) |
| `cliente` | Desde `api-completa`. El frontend | Aún no creada |

Notas:
- `api-completa` es provisional. Si el ingeniero confirma que solo abre `pagos`, `ia` y `mcp`, se integra en `mcp` con fast-forward y no se pierde nada.
- Principio de arquitectura: un problema se corrige en la primera rama donde aparece y se propaga hacia adelante con merge. Pero la auditoría mostró que `pagos` e `ia` no tienen defectos de arquitectura, así que no se tocan.
- Render despliega una sola rama por servicio. Para que el programa de revisión automática vea todo (`/mcp`, registro, GraphQL), el despliegue final debe salir de la rama más completa. Revisa qué rama tiene configurada cada servicio.

---

## 4. Decisiones aprobadas

- **Precio del plan pro:** 100 centavos ($1,00), como constante `PrecioPorTablero = 100` en `internal/tableros/pago.go` (ya implementado). El frontend no lo escribe fijo: lo toma del campo `monto` de la API.
- Las guías son plantillas y manda el PDF del Hito 3.
- Estructura de ramas: `api-completa` desde `mcp`; `cliente` desde `api-completa`.
- **D-arq-1:** máquina de estados como mapa en `internal/services/negocio/transiciones.go`. `validTransition` en `tarea_service.go` conserva su firma y delega en `negocio.EsValida`. `TestValidTransition` sigue intacto.
- **D-arq-2:** DTOs por entidad en archivos propios dentro de `handlers/`.
- **D-arq-3:** GraphQL en `internal/graphql/`; los resolvedores llaman al servicio.
- **D-arq-4:** la decisión 4 de `decisiones.md` (GraphQL frente a REST) se escribe ya.
- **D-cors:** CORS por variable `CORS_ORIGEN`, un solo origen, nunca `*`, valor por defecto `http://localhost:5173`.
- **Librería GraphQL:** `graph-gophers/graphql-go`, con versión fija y comprobando que `govulncheck` no reporte nada alcanzable.
- **Reportes GraphQL:** (a) tareas por columna dentro de un tablero; (b) tareas por prioridad. Ambos solo para el rol propietario (el colaborador recibe rechazo).
- **Comando de migración:** se llama `migrate` (no `migrar`). Compose y Render lo usan.

### Decisiones pendientes

- Decisión 5 de `decisiones.md` (plataforma del cliente): se escribe cuando yo confirme el framework del frontend.
- Decisión 6 (qué cambiaron por las pruebas con usuarios): depende de las pruebas reales.
- Qué rama abre el ingeniero para los criterios generales.
- Si el ingeniero espera más microservicios (por ahora, solo pagos).

---

## 5. Modelo de pago por tablero

- Pago único por tablero. Sin suscripción ni cobros recurrentes.
- Cada tablero tiene 10 días de prueba gratis. Al pagar pasa al plan **pro**.
- Monto fijo de 100 centavos (int, centavos, nunca decimales). No se cobra extra por colaborador.
- Cupón `BIENVENIDA10` (10 %): 100 pasa a 90. Se aplica en el microservicio de pagos.
- Estado `pro` solo lo pone el pago aprobado. Ninguna ruta ni `PATCH` puede marcarlo.
- `Pagar` revisa: que el tablero sea de quien paga (si no, 403), que su plan pueda pasar a `pro` (si no, 422) y que no haya otro pago pendiente o aprobado (409).
- Mensajes entre la API y pagos: `cobro_pedido` y `cobro_resuelto`, con una tabla de pendientes en PostgreSQL (`cola.mensajes`), y su campo `clave` como clave de idempotencia (`PRIMARY KEY` de `cobros`).
- Pasarela simulada: dos tarjetas fijas. `4242 4242 4242 4242` se aprueba; `4000 0000 0000 0002` se rechaza. Nunca se pide una tarjeta real ni se cobra dinero real. El formulario dice «Pago de prueba».
- Prueba de idempotencia: `TestMismoPagoDosVecesSeCobraUnaVez`, en `pagos/internal/cobros`.
- Con pagos apagado, la API sigue respondiendo y el pago queda «pendiente» (en texto). Al encender pagos se procesa solo, en menos de un minuto.
- Equivalencias con la guía de ejemplo: reserva → tablero, `confirmada` → `prueba`, `pagada` → `pro`, `Monto = Horas × PrecioPorHora` → `Monto = PrecioPorTablero`.

---

## 6. IA (rama `ia`)

- Función: crear una tarea a partir de una frase (`POST /tareas/interpretar`). La IA no guarda nada: devuelve una sugerencia y la persona confirma con el endpoint normal.
- Interfaz `Modelo` y dos adaptadores (Gemini y Groq), elegidos con `PROVEEDOR_IA` (`gemini` o `groq`).
- Claves en `GEMINI_API_KEY` y `GROQ_API_KEY`. Nunca en el código.
- Frase de máximo 300 letras. Lo que responde el modelo se revisa siempre (`ErrNoEntendio` → 422).
- Hora de Ecuador con `time.FixedZone` (no `LoadLocation`).
- Si el modelo falla o tarda: 503 con mensaje para el usuario, en menos de 15 segundos (`TiempoIA` = un segundo menos que `TIEMPO_ESPERA_SEGUNDOS`).
- Límite por usuario con `httprate`: 10 por hora por defecto (el PDF pide 20 o menos), después de `Autenticar`. Pasado el límite: 429.
- Aviso de privacidad con el título «Inteligencia artificial».
- Al modelo se le envía solo lo que necesita.

---

## 7. MCP (rama `mcp`)

- El servidor MCP va **dentro de la API**, en `/mcp`. No es un tercer servicio: el aviso por WebSocket vive en la memoria de la API y las reglas deben estar en un solo lugar.
- SDK oficial `github.com/modelcontextprotocol/go-sdk@v1.8.0`.
- Herramientas actuales: `mis_tareas`, `ver_tarea`, `crear_tarea`, `mover_tarea`.
- Las herramientas llaman al servicio, que aplica las reglas con `Quien` (nombre y si administra). Ninguna consulta la base ni copia reglas. El paquete `herramientas` no importa GORM, `database/sql` ni sqlc.
- Cada herramienta escribe con `slog` la herramienta, el usuario y el resultado. Nunca el token.
- Puerta: `auth.RequireBearerToken` + `tokenEnLaDireccion` (`?token=`) + Streamable HTTP, `Stateless: true`, `DisableLocalhostProtection: true`.
- Cuidado con el `Logger` de chi si se usa `?token=`: debe escribir `r.URL.Path`, no `r.URL`.
- Se dejaron fuera borrar (no se deshace) y pagar (pide datos de tarjeta).

---

## 8. Arquitectura (pilar 3, 25 puntos)

El ingeniero pedirá un cambio de lógica de negocio y mide cuánto código se mueve. Cuatro señales en el diff: la predicción acierta, se agrega mucho más de lo que se borra, `pagos/` no se toca y las pruebas existentes no se modifican.

Estructura aprobada para la API:
- Dependencia en una sola dirección: `handlers` y `herramientas` → `services` → interfaces de `repository`. Los paquetes de manejadores y de herramientas no importan GORM, `database/sql` ni sqlc.
- Reglas de negocio ampliables: la máquina de estados como mapa (una regla nueva = una línea o un archivo nuevo).
- DTOs de entrada y de respuesta separados de las entidades.
- Pagos genérico: cobra lo que dice el mensaje. Las reglas de precio y elegibilidad viven en la API.
- Configuración por variables de entorno.

### Simulación de los cambios sorpresa (apartado 5.2)

- **A · Campo nuevo en la entidad principal** (la tarea): migración nueva, entidad, DTOs de entrada y respuesta, consulta del repositorio (y archivos de sqlc si aplica), contrato. El agente debe rehacer esta lista sobre la tarea, no sobre el tablero.
- **B · Estado nuevo:** mapa de transiciones, su prueba en un archivo de prueba nuevo (nunca en uno existente), restricción en la base mediante una migración nueva, contrato, aviso del WebSocket si aplica.
- **C · Reporte nuevo:** esquema GraphQL, resolvedor, consulta a la base, revisión del rol.

### Microservicios

El PDF exige un solo microservicio: pagos. No separes más servicios sin mi confirmación. Si ves una razón de arquitectura, dímela.

---

## 9. Auditoría contra la rúbrica (estado al hacerla, rama `mcp`)

Estimado entonces: ~19 de 100 sin cliente ni publicación.

| Criterio | Estado |
|---|---|
| 2.1 Pagos | Núcleo cumple (falta verificar en vivo y publicar) |
| 2.2 Resiliencia | Núcleo cumple |
| 2.3 WebSocket | Parcial (falta cliente) |
| 2.4 GraphQL | No cumple: no existe |
| 2.5 Seguridad | Parcial (CORS arreglado después) |
| 2.6 IA | Núcleo cumple |
| 2.7 MCP | Parcial (falta demostración con asistente) |
| 1.1 Terminado | No cumple: rutas `(plan)`, faltan `example`, sin cliente |
| 1.2 Publicado | No cumple: aviso incompleto (arreglado después), sin cliente, sin registro |
| 1.3 Pruebas con usuarios | Depende del equipo |
| 1.4 Red social | Bloqueado: sin registro ni tabla de eventos |
| 3.1 / 3.2 | Futuro |
| 3.3 Pruebas | Parcial (faltaba `govulncheck`, arreglado después) |
| 3.4 Mantenimiento | No cumple al principio (faltaba `govulncheck` y la sección «Hito 3»; ya hecho) |

---

## 10. Backend: fases

### Hecho (rama `api-completa`)

- **Fase 1:** mapa de transiciones, `validTransition` delega, 10 pruebas nuevas, DTOs por entidad. 23 pruebas en verde, ninguna modificada.
- **Fase 2** (commit `f9655b1`): `govulncheck` v1.10.0 en la integración continua para API y `pagos/` (cero vulnerabilidades alcanzables); aviso de privacidad con los seis títulos; CORS por `CORS_ORIGEN`; sección «Hito 3» de `decisiones.md` con las preguntas 1 a 4, 7 y 8 (la 5 y la 6 pendientes). `pagos/` intacto.

### Fase 3 · Migraciones, registro y embudo (en curso)

**`RunMigrations` con alcance reducido:**
- No reemplaces lo existente. `AutoMigrate` sigue creando las tablas actuales. `GrantAPIPrivileges` y `GrantColPrivileges` se quedan (mínimo privilegio, criterio 2.5).
- `RunMigrations` va después de `AutoMigrate`, solo para lo nuevo.
- Tabla `migraciones (nombre text PRIMARY KEY, aplicada_en timestamptz)`.
- SQL embebido en el binario con `go:embed` en un paquete dentro de `db/migrations/`.
- Una transacción por archivo; si falla, rollback y abort con el nombre del archivo.
- Solo con el usuario dueño en `migrate`, nunca con `notix_api`. Los `GRANT` de cada tabla nueva van dentro de su SQL.
- Cambios de esquema futuros = archivo SQL nuevo, idempotente (`IF NOT EXISTS`, `DROP CONSTRAINT IF EXISTS`).
- `docs/hito3/esquema.sql` refleja siempre el estado final, con los `GRANT` de `notix_api` solo sobre sus tablas.
- Pruébalo de verdad: `migrate` dos veces seguidas y sobre una base creada con la versión anterior del código.
- sqlc: no sustituyas modelos GORM ni repositorios. Regenera localmente con `sqlc generate` solo si agregas consultas, haz commit del resultado y fija la versión realmente usada. No edites a mano los archivos generados.

**Migración `0001_cuentas_origen_contacto.sql`** (ajusta el nombre real de la tabla):
```sql
ALTER TABLE cuentas ADD COLUMN IF NOT EXISTS origen varchar(40) NOT NULL DEFAULT '';
ALTER TABLE cuentas ADD COLUMN IF NOT EXISTS acepta_contacto boolean NOT NULL DEFAULT false;
```
Con los permisos de columna para `notix_api` con el mismo patrón de las demás tablas. Las cuentas seed quedan con origen vacío y sin contacto.

**Migración `0002_eventos_embudo.sql`:**
```sql
CREATE TABLE IF NOT EXISTS eventos_embudo (
  id            bigserial PRIMARY KEY,
  usuario_id    bigint NOT NULL UNIQUE REFERENCES <tabla_de_usuarios>(id),
  origen        text NOT NULL DEFAULT ''
                CHECK (origen ~ '^[a-z0-9_-]{0,40}$'),
  llegada_en    timestamptz NOT NULL,
  registrado_en timestamptz NOT NULL DEFAULT now(),
  operacion_en  timestamptz,
  CHECK (llegada_en <= registrado_en)
);
CREATE INDEX IF NOT EXISTS eventos_embudo_origen_idx ON eventos_embudo (origen);
GRANT SELECT, INSERT, UPDATE ON eventos_embudo TO notix_api;
GRANT USAGE ON SEQUENCE eventos_embudo_id_seq TO notix_api;
```

**`POST /registro`:**
- Recibe nombre, correo, contraseña, `ref` (opcional), `llegada_en` (opcional) y `acepta_contacto` (opcional; la pregunta es «¿Podemos escribirte para una pregunta corta sobre tu experiencia?»).
- `ref` limpio: máximo 40 caracteres, solo `a-z`, `0-9`, `_` y `-`; si no cumple, queda vacío.
- `llegada_en`: la guarda el cliente al ver `?ref=` por primera vez. El servidor la valida (no futura, no más de 30 días); si falta o no es válida, usa el momento del registro. Nunca se copia `registrado_en` en `llegada_en`.
- Cuenta y fila de `eventos_embudo` en la misma transacción. Una fila por usuario.
- Contraseña cifrada como en el login. Correo duplicado: 409. Sin cédula ni datos extra. Limitación de tasa como el login. 201 sin la contraseña.
- Pendiente de decidir con el agente: si devuelve token o el cliente llama después a `/login`, y qué rol recibe un usuario nuevo (que le permita usar el producto completo).
- Las cuentas seed no entran en `eventos_embudo` ni cuentan en el embudo.

**`operacion_en`:** se escribe en `ResolverPago` cuando el pago se aprobó y el descuento se aplicó (`monto_cobrado` menor que `monto`), con `UPDATE … WHERE usuario_id = ? AND operacion_en IS NULL`, mediante la interfaz `RepositorioEmbudo`, idealmente en la misma transacción que el cambio de estado. Se usa al dueño del tablero (el único que puede pagar). Si no hay fila (seed), no afecta nada y no es error. `pagos/` no se toca.

**Pruebas (archivos nuevos):** registro con repositorio falso (origen limpio, llegada inválida, correo duplicado, contacto opcional, seed sin embudo); que la acción con cupón rellena `operacion_en` una sola vez; `migrate` dos veces y sobre base vieja.

### Fase 4 · Rutas `(plan)`

Registrar en el router, con servicio, repositorio, DTOs, pruebas y contrato (`docs/openapi.yaml`):
- `GET/POST /tableros`, `GET/PATCH/DELETE /tableros/{id}`
- `POST /tableros/{id}/columnas`, `PATCH/DELETE /columnas/{id}`
- `PATCH/DELETE /tareas/{id}`
- `GET/POST /tableros/{id}/compartidos`, `DELETE /compartidos/{id}`
- `GET/POST /tareas/{id}/comentarios`
- `GET /usuarios/{id}`

Requisitos del PDF (1.1): ningún «(plan)» en el contrato; cada ruta existe en la API publicada (los GET dan 200, los que reciben datos dan 400 o 422 con `{}`); cada POST con un `example` válido (el programa de revisión lo usa para crear registros); `redocly lint` sin errores ni avisos con el `redocly.yaml` de la semana 7. No quites rutas del contrato para evitar implementarlas. Los paquetes de manejadores no importan GORM, `database/sql` ni sqlc.

### Fase 5 · GraphQL

- `/graphql` con `graph-gophers/graphql-go` (versión fija, sin vulnerabilidades alcanzables).
- `docs/esquema.graphql` es la fuente. La imagen distroless no tiene archivos sueltos: el binario necesita el esquema embebido (`go:embed` no sale del paquete: un paquete pequeño en `docs/` que lo embeba, o una prueba que compare la copia).
- `MaxDepth` de 8 o menos, configurado en el código, con una prueba de consulta anidada que lo supere.
- Dos reportes (tareas por columna en un tablero; tareas por prioridad), solo para el rol propietario, sin argumentos obligatorios: devuelven los datos de los tableros del usuario que los pide, para que el programa de revisión ejecute la consulta de ejemplo sin conocer ids.
- Sin token, 401. Con el otro rol, rechazo (401, 403 o `errors` sin datos).
- Resolvedores llaman al servicio, no a la base. La revisión del rol, en un único lugar.
- Confirma qué roles globales existen hoy; si el permiso solo existe por tablero, avísame antes de implementar.

### Fase 6 · Entrega en el repositorio

- `docs/hito3_hoja.md` con las diez partes (apartado 8 del PDF).
- `docs/hito3/esquema.sql` completo: tablas de la API, de pagos, de la cola, de eventos, usuarios y `GRANT`.
- `docs/decisiones.md`, sección «Hito 3», con las ocho preguntas y sus títulos exactos: «Qué elegimos», «Qué descartamos», «Por qué» (la 6: «Qué cambiamos» y «Por qué»). Escribe solo lo que yo aprobé. Las decisiones propuestas de arquitectura se registran cuando yo las apruebe.
- `docs/hito3/capturas/`, `docs/hito3/pruebas/`, `docs/hito3/red_social/` (esto último lo hago yo).
- Repetir la auditoría, `go vet`, `go test`, `govulncheck` y `gitleaks` en verde, y `docker compose up --build` con el flujo completo.

---

## 11. Frontend (rama `cliente`, desde `api-completa`)

El código va en `cliente/`, con un `LEEME.md`. Dirección de la API por variable de entorno. Ningún secreto en el cliente.

### Prioridad

El backend es lo que se revisa. El cliente primero con lo mínimo para que se vea y funcione bien, y publicado cuanto antes, porque las pruebas con usuarios (12 puntos) y el embudo (10 puntos) necesitan el cliente publicado:
1. Bienvenida, registro, inicio de sesión, tableros con listas y tareas, formulario de pago, estética Notix.
2. Función con IA, avisos por WebSocket.
3. Después, y preguntándome antes: aviso de privacidad, etiquetas `og:`, analítica, `data-cupon`, pantalla de reportes.

### Qué construir (según el PDF)

1. **Bienvenida:** contexto y propósito de Notix, imagen o plantilla atractiva, botón «Iniciar» que lleva al registro o inicio de sesión.
2. **Registro e inicio de sesión** con los dos roles y sus permisos. Cuentas de ejemplo: una por rol y un segundo usuario del rol que solo ve lo suyo (inventadas, nunca contraseñas reales). El registro enlaza al aviso de privacidad, guarda el origen desde `?ref=`, guarda la fecha de llegada, pregunta por el contacto (opcional) y no pide cédula.
3. **Pantallas de los dos roles.** Cada ruta de la matriz rol × ruta la usa al menos una pantalla, con ruta estable (el programa de revisión inicia sesión con cada rol y las abre). Eso incluye pantallas para compartir tableros y para comentarios.
4. **Tableros, listas y tareas:** crear varios tableros, listas con nombre, renombrarlas, agregar, editar y mover tareas (arrastrar y soltar), según las entidades reales del backend.
5. **Pago por tablero:** formulario «Pago de prueba», dos tarjetas de prueba, cupón, «Pago pendiente» en texto (nunca solo con color). Con 202, pendiente; con 409, 403 o 422, el mensaje de la API en lenguaje del usuario. El resultado llega por WebSocket.
6. **Cupón por origen:** al entrar con cualquier `?ref=<valor>`, un elemento visible con el atributo `data-cupon`.
7. **WebSocket:** `wss://…/ws?token=<token>`. El aviso se muestra sin recargar.
8. **Función con IA:** con su mensaje claro si el servicio falla (503) o se pasa el límite (429).
9. **Reportes con GraphQL:** pantalla solo para el rol propietario. El texto de cada consulta vive dentro de `cliente/`.
10. **Aviso de privacidad** en una vista propia, con los seis títulos exactos: «Qué datos pedimos», «Para qué los usamos», «Quién los ve», «Analítica», «Inteligencia artificial», «Contacto».
11. **Página pública:** `og:title`, `og:description` y `og:image` (la imagen tiene que abrir), y **Cloudflare Web Analytics** puesta desde el día de la publicación.
12. **Tres momentos por pantalla:** cargando, sin datos y error, con un mensaje en lenguaje del usuario, nunca un error técnico. Los textos exactos van en el código y los anoto para la hoja (parte 2).

### Datos creíbles y la palabra «prueba»

Ninguna de estas palabras puede verse en pantalla, como palabra completa y sin importar mayúsculas: «prueba», «test», «asdf», «qwerty», «lorem», «ipsum», «xxx». Aplica también a datos de ejemplo, marcadores de posición y nombres de tableros de muestra.
- El PDF exige el texto «Pago de prueba». Por eso «prueba» se declara como palabra legítima en la parte 1 de la hoja.
- Si el plan del tablero se llama `prueba` en el backend, en pantalla se muestra otra etiqueta («Gratis» o «Periodo gratuito»), sin tocar el backend.

### Estética

Inspirada en Trello, solo en lo visual: fondo del tablero, listas como columnas con tarjetas redondeadas, sombras suaves, arrastrar y soltar. No copies su logo, nombre ni recursos. La identidad es **Notix**. Funcionalidades: solo las descritas arriba.

### Arquitectura del frontend

Debe absorber el cambio sorpresa agregando piezas. Antes de construir, propón y confírmame:
- Una única capa de acceso a la API, el único lugar que conoce rutas y formatos.
- Tipos y modelos que reflejan los DTOs del backend.
- Módulos por funcionalidad (tableros, listas, tareas, pagos, IA, reportes).
- Medios de pago intercambiables.
- Componentes de interfaz separados de la lógica.
Dime qué framework propones y por qué (aún no está decidido; si el proyecto ya tiene uno, úsalo).

### Al terminar el frontend

Entrégame la tabla para la parte 2 de la hoja: por cada pantalla de cada rol, su ruta, las rutas de la API que llama y el texto exacto de sus mensajes de carga, sin datos y error.

### Preguntas que debes hacerme antes de programar el frontend

1. Roles del backend y usuarios de ejemplo.
2. Si la API ya tiene registro, `/login`, `/ws` y `/graphql`.
3. Dominio donde se publica el cliente.
4. Nombres finales de los estados del plan.

---

## 12. Publicación (Render)

- La API y el microservicio de pagos van como **servicios web**. Mi backend ya está publicado así.
- Pagos necesita su propio servicio web: Root Directory `pagos`, variables `DATABASE_URL` (base `pagos`) y `COLA_URL` (base de la API, con el usuario `pagos_cola`). Sin `PORT`: lo pone Render.
- Variables de la IA en el servicio de la API: `PROVEEDOR_IA`, `GEMINI_API_KEY`, `GROQ_API_KEY`.
- El MCP no necesita servicio propio: va en `/mcp`.
- El cliente va como **sitio estático nuevo** (no se puede convertir un servicio web): Root Directory `cliente`, comando de build y carpeta de publicación según el framework, y una regla de reescritura `/*` hacia `/index.html`.
- La dirección del cliente va en `CORS_ORIGEN` del servicio de la API.
- Los servicios gratuitos se duermen a los 15 minutos. Antes de la demostración, abrir `/salud` de cada servicio. No usar un servicio que los despierte cada pocos minutos (las 750 horas son de toda la cuenta).
- `GET /salud` debe responder 200 por HTTPS en la API, pagos y MCP.

---

## 13. Lo que hago yo (no es código)

- Crear en Render el servicio de pagos y el sitio estático, y configurar variables, `CORS_ORIGEN` y la rama que despliega cada servicio.
- Poner Cloudflare Web Analytics antes o el mismo día de la publicación en la red social.
- Hacer las **cinco pruebas con usuarios** (P1 a P5, sin nombres, personas que no son del curso) con el formato del anexo B del PDF: guion de tareas, tabla de resultados, tabla del SUS y tabla de problemas con al menos 3 cambios (commit posterior a la prueba, capturas del antes y después).
- Publicar en una red social con el enlace `?ref=`, y guardar capturas de las estadísticas, de la analítica y de la consulta del embudo en `docs/hito3/red_social/`. Los números de las tres fuentes (mi tabla, la analítica, la red social) deben cuadrar. Lo que cuenta ante el ingeniero son las fuentes que no controlo; mi tabla solo las ordena. Inventar registros es una falta académica.
- Capturas de cada demostración en `docs/hito3/capturas/`.
- Confirmar con el ingeniero qué rama abre y si espera más microservicios.
- **El domingo 6 (08:00):** esperar el cambio, hacer primero un commit con `docs/hito3/prediccion.md` (lista de archivos que creo que tocaré y por qué), implementarlo en la rama `cambio-del-cliente` y abrir el pull request «Cambio del cliente» antes del lunes 7 a las 23:59, con el contrato al día y las pruebas `TestCriterio<número>`.
- Ensayar la demostración con reloj, en menos de once minutos.

---

## 14. Resumen de la rúbrica (13 % de la nota, 100 puntos)

| Pilar | Criterios |
|---|---|
| 1 · Producto en uso (35) | 1.1 Terminado (8) · 1.2 Publicado (5) · 1.3 Pruebas con usuarios (12) · 1.4 Red social (10) |
| 2 · Tecnología (40) | 2.1 Pagos (9) · 2.2 Resiliencia (4) · 2.3 WebSocket (6) · 2.4 GraphQL (6) · 2.5 Seguridad (5) · 2.6 IA (4) · 2.7 MCP (6) |
| 3 · Arquitectura (25) | 3.1 Cambio anunciado (10) · 3.2 Cambio sorpresa (4) · 3.3 Pruebas que protegen (6) · 3.4 Mantenimiento (5) |

Cada criterio tiene un núcleo (★). Sin el núcleo, el criterio vale 0; con el núcleo y no todo lo demás, la mitad.

### Preguntas de la defensa (cada integrante responde una, 60 segundos, abriendo el archivo)

1. ¿Por qué una cola y no una llamada directa a pagos? Mostrar dónde la API deja el mensaje.
2. Si el mismo mensaje llega dos veces, ¿qué pasa? Mostrar dónde pagos revisa la clave.
3. ¿Por qué WebSocket y no SSE ni sondeo? Mostrar dónde se decide quién recibe cada aviso.
4. ¿Por qué los reportes por GraphQL y el resto por REST? Mostrar el resolvedor y la revisión del rol.
5. ¿Qué impide una consulta tan anidada que tumbe el servidor? Mostrar el límite.
6. ¿Dónde se rechaza otro origen y dónde se cuenta para el 429? Mostrar CORS y el límite de tasa.
7. ¿Qué problema de las pruebas con usuarios tenía su raíz en la API? Mostrar el commit.
8. ¿Qué impide que la IA, por MCP, haga algo que el usuario no puede? Mostrar dónde la herramienta pasa el token al servicio.
9. Si mañana cambian de proveedor de IA, ¿qué tocan? Mostrar la interfaz y dónde se elige el adaptador.

---

## 15. Orden de trabajo recomendado

1. Terminar la Fase 3 (migraciones, registro, embudo) y confirmar.
2. Fase 4 (rutas), Fase 5 (GraphQL), Fase 6 (entrega y auditoría repetida).
3. Frontend mínimo en `cliente`, publicado cuanto antes para las pruebas con usuarios y el embudo.
4. Resto del cliente y pulido.
5. Verificación final con `docker compose`, CI en verde, `gitleaks` y `docs/hito3/` completo.
6. El domingo 6: el cambio anunciado, en `cambio-del-cliente`.

---

## 16. Cuentas seed y el cliente

### Cuentas seed (correos sin contraseñas — las contraseñas las anota el dueño en la hoja)

| Correo | Rol global |
|--------|-----------|
| propietaria@notix.test | propietario |
| colaborador@notix.test | colaborador |
| colaborador2@notix.test | colaborador |

Estas cuentas las crea SeedDemoData cada vez que corre migrate (también en Render). El programa de revisión inicia sesión con ellas en las direcciones públicas: deben existir en la base publicada.

### El cliente NO debe mostrar los correos @notix.test

La palabra «test» está prohibida a la vista (criterio «Datos creíbles» del PDF). Los correos de las cuentas seed terminan en @notix.test. El cliente debe mostrar solo el **nombre** del usuario, nunca el correo de las cuentas seed en pantalla. En la hoja se pueden listar como usuarios de ejemplo.

### Rol global y GraphQL

El rol propietario lo recibe todo usuario que se registra por POST /registro. El único rol colaborador existente en la seed es colaborador@notix.test y colaborador2@notix.test. Los reportes de GraphQL solo los devuelven a cuentas con ol = 'propietario'; colaborador@notix.test recibirá el rechazo.

