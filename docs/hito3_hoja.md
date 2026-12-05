# Hoja del Hito 3

## Parte 1 · Direcciones y acceso

| Elemento | Valor |
|---|---|
| Dirección pública de la API | |
| Dirección pública del microservicio de pagos | |
| Dirección pública del cliente o página de entrada | |
| Dirección pública del servidor MCP | |
| Dirección pública del contrato | |
| Ruta de registro | |
| Ruta del aviso de privacidad | |

### Usuarios de ejemplo

| Usuario | Rol | Contraseña de demostración |
|---|---|---|
| | | |
| | | |
| | | |

### Petición que cambia el estado de un registro

| Método y ruta | Cuerpo | Rol autorizado |
|---|---|---|
| | | |

### Ruta que un rol no puede usar

| Rol | Método y ruta | Respuesta esperada |
|---|---|---|
| | | |

### Palabras legítimas de la lista «Datos creíbles»

| Palabra | Motivo |
|---|---|
| | |

## Parte 2 · El cliente

| Rol | Pantalla | Ruta de pantalla | Rutas de la API utilizadas | Mensaje de carga | Mensaje sin datos | Mensaje de error |
|---|---|---|---|---|---|---|
| | | | | | | |

## Parte 3 · Matriz rol × ruta

| Método y ruta | Sin sesión | Rol 1 | Rol 2 |
|---|---|---|---|
| | | | |

## Parte 4 · Mensajes de pagos

### Cola o tabla de pendientes

| Nombre |
|---|
| |

### Contrato de mensajes

| Nombre del mensaje | Campos | Quién lo publica | Quién lo consume |
|---|---|---|---|
| | | | |

### Idempotencia y prueba

| Clave de idempotencia | Tabla y columna | Nombre de la prueba |
|---|---|---|
| | | |

## Parte 5 · Avisos por WebSocket

| Dirección | Tipo de aviso | Cuándo se emite | Quién lo recibe |
|---|---|---|---|
| | | | |

## Parte 6 · Reportes con GraphQL

### Consultas

| Consulta | Ejemplo GraphQL | Rol autorizado |
|---|---|---|
| 1 | | |
| 2 | | |

### Límite y consulta que lo supera

| Límite configurado | Consulta que lo supera |
|---|---|
| | |

## Parte 7 · IA y servidor MCP

### Función de IA

| Función del negocio | Método y ruta | Cuerpo de ejemplo |
|---|---|---|
| | | |

### Proveedores y límite

| Proveedor | Variable para seleccionarlo | Límite de uso |
|---|---|---|
| | | |

### Herramientas MCP

| Herramienta | Qué hace | Argumentos de ejemplo | Cambia datos | Rol que no puede usarla |
|---|---|---|---|---|
| | | | | |

## Parte 8 · El embudo

| Fecha de publicación | Enlace de la publicación | Analítica web utilizada |
|---|---|---|
| | | |

| Fuente | Llegaron por el enlace | Se registraron | Completaron la operación con cupón | Evidencia |
|---|---:|---:|---:|---|
| Tabla propia | | | | |
| Analítica web | | | | |
| Red social | | | | |

## Parte 9 · El cambio anunciado

| Enlace al pull request |
|---|
| |

| Archivo predicho | Archivo tocado de verdad |
|---|---|
| | |

## Parte 10 · Recuadro de cumplimiento

- [ ] Todo publicado con HTTPS
- [ ] Contrato sin «(plan)»
- [ ] Cliente completo para los dos roles
- [ ] Cinco pruebas con sus cambios
- [ ] Embudo medido con analítica de un tercero
- [ ] Pagos aparte, con su cola
- [ ] Pago pendiente con pagos caído y cobro una sola vez
- [ ] WebSocket con sesión
- [ ] Reportes por GraphQL con límite
- [ ] 401, 403, CORS y 429
- [ ] IA desde el servidor, con dos proveedores
- [ ] Servidor MCP con los permisos del usuario
- [ ] Pull request del cambio con su predicción
- [ ] Integración continua en verde
