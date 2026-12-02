# Hoja del Hito 3 — Notix

## Declaración del hito 3 · 2026-11-27

Pareja: (usuario de GitHub) · Producto: Notix

---

## Parte 1 · Direcciones y acceso

| Elemento | Valor |
|---|---|
| API | PENDIENTE (URL pública de Render) |
| Microservicio de pagos | PENDIENTE (URL pública de Render) |
| Cliente / página de entrada | PENDIENTE (URL pública del sitio estático) |
| Servidor MCP | PENDIENTE/mcp |
| Contrato publicado | PENDIENTE/api.html |
| Ruta del registro | `POST /registro` |
| Aviso de privacidad | PENDIENTE/privacidad |

**Usuarios de ejemplo:**

| Rol | Correo (en el cliente se muestra solo el nombre, nunca el correo) | Contraseña de ejemplo |
|---|---|---|
| Propietario | propietaria@notix.test | PENDIENTE (anotada por el equipo) |
| Colaborador | colaborador@notix.test | PENDIENTE |
| Segundo colaborador (solo ve lo suyo) | colaborador2@notix.test | PENDIENTE |

> Los correos terminan en @notix.test. En el cliente **nunca** se muestran en pantalla: «test» es palabra prohibida a la vista. El cliente muestra solo el nombre del usuario.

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
```

**Palabras de la lista «Datos creíbles» legítimas en Notix:**

- `prueba` → aparece en el formulario de pago con el texto «Pago de prueba» (declarado en la hoja como legítimo).
- Los planes del backend se llaman `prueba` y `pro`; en pantalla se muestran como «Periodo gratuito» y «Pro».

---

## Parte 2 · El cliente

PENDIENTE (lo completa el equipo una vez publicado el frontend).

Tabla de pantallas: por cada pantalla de cada rol, su ruta, las rutas de la API que llama y los mensajes exactos de cargando, sin datos y error.

---

## Parte 3 · Matriz rol × ruta

### Roles globales de cuenta

| Rol | Cómo se obtiene |
|---|---|
| `propietario` | Cualquier usuario que se registra por `POST /registro` |
| `colaborador` | Solo las cuentas seed del demo; se asigna al ser invitado a un tablero con `POST /tableros/{id}/compartidos` (nace activo, con rol colaborador) |

### Permisos por ruta

| Ruta | Propietario del tablero | Colaborador activo | Sin tablero compartido / sin auth |
|---|:---:|:---:|:---:|
| `POST /registro` | — (pública) | — | 201 |
| `POST /login` | — (pública) | — | 200 / 401 |
| `GET /salud` | — (pública) | — | 200 |
| `GET /tableros` | 200 (propios + compartidos) | 200 (los que comparte) | 401 |
| `POST /tableros` | 201 | 201 (nace propietario del nuevo) | 401 |
| `GET /tableros/{id}` | 200 | 200 | 403 / 401 |
| `PATCH /tableros/{id}` | 200 | **403** | 403 / 401 |
| `DELETE /tableros/{id}` | 204 (sin pago vivo) / 409 | **403** | 403 / 401 |
| `POST /tableros/{id}/columnas` | 201 | **403** | 403 / 401 |
| `PATCH /columnas/{id}` | 200 | **403** | 403 / 401 |
| `DELETE /columnas/{id}` | 204 | **403** | 403 / 401 |
| `GET /tableros/{id}/compartidos` | 200 | **403** | 403 / 401 |
| `POST /tableros/{id}/compartidos` | 201 | **403** | 403 / 401 |
| `DELETE /compartidos/{id}` | 204 | **403** | 403 / 401 |
| `GET /tableros/{id}/tareas` | 200 | 200 | 403 / 401 |
| `POST /tareas` | 201 | 201 | 403 / 401 |
| `GET /tareas/{id}` | 200 | 200 | 403 / 401 |
| `PATCH /tareas/{id}` | 200 (cualquier tarea) | 200 (solo las suyas) / 403 | 403 / 401 |
| `DELETE /tareas/{id}` | 204 (cualquier tarea) | 204 (solo las suyas) / 403 | 403 / 401 |
| `PATCH /tareas/{id}/estado` | 200 | **403** | 403 / 401 |
| `GET /tareas/{id}/comentarios` | 200 | 200 | 403 / 401 |
| `POST /tareas/{id}/comentarios` | 201 | 201 | 403 / 401 |
| `GET /usuarios/{id}` | 200 (con correo si es uno mismo) | ídem | 403 / 401 |
| `POST /tableros/{id}/pago` | 202 | **403** | 403 / 401 |
| `GET /tableros/{id}/pago` | 200 | **403** | 403 / 401 |
| `POST /tareas/interpretar` | 200 | 200 | 401 |
| `GET /ws` | (cualquier auth) | (cualquier auth) | rechaza sin token |
| `POST /graphql` | 200 con datos | **403** | 401 |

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

Nombre de la tabla: `cola.mensajes` (esquema `cola` en la base `notix`).

### 4.2 Contrato de los mensajes

| Mensaje | Campos (nombre: tipo) | Lo publica | Lo consume |
|---|---|---|---|
| `cobro_pedido` | clave: texto · tablero_id: entero · monto: entero (centavos) · cupon: texto · tarjeta: texto | API | pagos |
| `cobro_resuelto` | clave: texto · tablero_id: entero · estado: aprobado\|rechazado · monto_cobrado: entero · motivo: texto | pagos | API |

### 4.3 Clave de idempotencia

Campo `clave` → `PRIMARY KEY` de la tabla `cobros` en la base `pagos`.  
Si el mismo mensaje llega dos veces, `ON CONFLICT DO NOTHING` en pagos evita el segundo cobro.

### 4.4 Prueba

`TestMismoPagoDosVecesSeCobraUnaVez` en `pagos/internal/cobros/cobros_test.go`.

### 4.5 Estado del tablero al pagar

El tablero pasa de `prueba` a `pro` cuando llega `cobro_resuelto` con `estado: aprobado`.  
Ningún `PATCH` puede cambiar el plan directamente; el campo solo lo escribe `ResolverPago`.

---

## Parte 5 · Avisos por WebSocket

**Ruta:** `GET /ws?token=<token>` (el navegador no deja poner cabeceras en WebSocket).  
Sin token válido: la conexión se rechaza.  
Cada aviso es un JSON con al menos `tipo` e `id`.

| Tipo de aviso | Campo `tipo` | Campo `id` | Campo `estado` | Quién lo recibe |
|---|---|---|---|---|
| Estado de tarea cambiado | `estado_cambiado` | id de la tarea | nuevo estado | El creador de la tarea |
| Pago aprobado | `pago_aprobado` | id del tablero | `pro` | El dueño del tablero |
| Pago rechazado | `pago_rechazado` | id del tablero | `prueba` | El dueño del tablero |
| Tarea nueva | `tarea_creada` | id de la tarea | — | El creador |

Solo el creador del registro conectado recibe su aviso; otro usuario del mismo rol conectado **no** lo recibe.

---

## Parte 6 · GraphQL

**Endpoint:** `POST /graphql`  
**Autenticación:** Bearer token requerido. Sin token: 401. Con `colaborador@notix.test` (rol colaborador): 403.  
**MaxDepth:** 8. Una consulta que lo supere devuelve `errors` y `data: null`.  
**Introspección:** desactivada (`DisableIntrospection()`). El esquema está publicado en `docs/esquema.graphql` y `docs/api.html`. El programa de revisión envía las consultas de la hoja, no consultas de introspección.  
**Nota técnica:** el campo `ColumnaConTareas.tablero` crea el ciclo que permite construir consultas de profundidad arbitraria y demostrar el rechazo en vivo con la configuración real (MaxDepth=8).

### Consulta 1 — Tareas por columna

```graphql
{
  tareasPorColumna {
    id
    titulo
    columnas {
      id
      nombre
      tareas {
        id
        titulo
        estado
        prioridad
      }
    }
  }
}
```

### Consulta 2 — Tareas por prioridad

```graphql
{
  tareasPorPrioridad {
    id
    titulo
    prioridades {
      prioridad
      total
    }
  }
}
```

### Consulta que supera el límite (depth 9, rechazada con MaxDepth=8)

Con el campo `ColumnaConTareas.tablero` (referencia hacia atrás) se puede anidar sin límite. `graph-gophers/graphql-go` cuenta cada nivel de selección. Esta consulta alcanza depth 9 y es rechazada con `errors` y `data: null`:

```graphql
{
  tareasPorColumna {
    columnas {
      tablero {
        columnas {
          tablero {
            columnas {
              tablero {
                columnas {
                  id
                }
              }
            }
          }
        }
      }
    }
  }
}
```

Respuesta que devuelve el servidor:
```json
{"errors":[{"message":"Field \"id\" has depth 9 that exceeds max depth 8"}],"data":null}
```

La consulta de depth 8 (misma estructura pero sin el último nivel `columnas { id }`, terminando en `tablero { id }`) **sí pasa** sin errores.

---

## Parte 7 · Inteligencia artificial y herramientas MCP

### 7.1 La función de IA

El asistente convierte una frase en una tarea sugerida.  
Ruta: `POST /tareas/interpretar`  
La IA **no guarda nada**; la persona confirma con `POST /tareas`.  
Límite: **10 llamadas por usuario por hora** (configurable con `LIMITE_IA_POR_HORA`). Pasado el límite: 429.

Ejemplo de petición:

```json
{"texto": "el viernes entregar el informe en la columna Por hacer"}
```

Respuesta 200:

```json
{"columna_id": 1, "titulo": "Entregar informe", "contenido": ""}
```

### 7.2 Los dos proveedores

| Proveedor | Variable `PROVEEDOR_IA` | Modelo por defecto |
|---|---|---|
| Google Gemini | `gemini` | `gemini-2.0-flash-lite` |
| Groq | `groq` | `qwen/qwen3.8-27b` |

Cambiar de proveedor: cambiar `PROVEEDOR_IA` en la variable de entorno. No toca `internal/asistente`.

### 7.3 Herramientas MCP

**Dirección del servidor:** `PENDIENTE/mcp`  
**Autenticación:** `Authorization: Bearer <token>` o `?token=<token>`.

| Herramienta | Qué hace | Cambia algo | Rol que la rechaza |
|---|---|---|---|
| `mis_tareas` | Lista las tareas del tablero que la persona puede ver | No | — |
| `ver_tarea` | Muestra una tarea por id si tiene acceso | No | Alguien sin acceso (403) |
| `crear_tarea` | Crea una tarea pendiente en la columna indicada | Sí | — |
| `mover_tarea` | Cambia el estado de una tarea | Sí | Colaborador (403) |

Herramientas dejadas fuera: `eliminar_tarea` (irreversible) y `pagar_tablero` (exige número de tarjeta que no debe pasar por un LLM).

---

## Parte 8 · El embudo

PENDIENTE (lo completa el equipo después de publicar).

| Campo | Valor |
|---|---|
| Fecha de publicación en la red social | PENDIENTE |
| Analítica web | PENDIENTE (Cloudflare Web Analytics u otra de la lista) |
| Usuarios llegados (tabla propia) | PENDIENTE |
| Visitas desde la red social (analítica) | PENDIENTE |
| Clics en el enlace (red social) | PENDIENTE |
| Usuarios que se registraron | PENDIENTE |
| Usuarios que completaron la operación con cupón | PENDIENTE |

---

## Parte 9 · El cambio anunciado

PENDIENTE (se completa el lunes 7 de diciembre).

| Archivo predicho | Archivo tocado de verdad |
|---|---|
| (se anota en `docs/hito3/prediccion.md` antes del commit del cambio) | (se completa el lunes 7) |

---

## Parte 10 · Recuadro de cumplimiento

- [ ] Todo publicado con HTTPS — PENDIENTE (depende de la publicación)
- [x] Contrato sin «(plan)» — ✅ cumple
- [ ] Cliente completo de los dos roles — PENDIENTE
- [ ] Cinco pruebas con sus cambios — PENDIENTE
- [ ] Embudo medido con analítica de un tercero — PENDIENTE
- [x] Pagos aparte, con su cola — ✅ cumple
- [x] Pendiente con pagos caído y cobro una sola vez — ✅ cumple
- [x] WebSocket con sesión — ✅ cumple (backend); falta cliente
- [x] Reportes por GraphQL con límite — ✅ cumple (MaxDepth=8, introspección desactivada)
- [x] 401, 403, CORS y 429 — ✅ cumple
- [x] IA desde el servidor, con dos proveedores — ✅ cumple
- [x] Servidor MCP con herramientas — ✅ cumple (backend)
