# Decisiones de arquitectura · Notix

## Arquitectura observada

El backend usa **capas clásicas** con separación por responsabilidad, organizadas bajo el paquete interno de Go. No es una implementación completa de arquitectura limpia ni de puertos y adaptadores. En la fase 1 del taller, `TareaService` pasó a depender de las interfaces `TareaRepository` y `BoardAccessRepository`, declaradas en `internal/services`; el router recibe la primera como dependencia. Esta frontera permite sustituir el adaptador de tareas, aunque las demás dependencias y el modelo siguen acoplados a GORM y a los modelos persistentes.

## Estructura relevante

| Ruta | Responsabilidad observada |
| --- | --- |
| `main.go` | Punto de entrada: carga configuración; con el argumento `migrate` conecta, migra/siembra y asigna permisos, y en el modo normal conecta como usuario de la API y levanta el servidor HTTP. |
| `config/` | Carga variables de entorno, aplica valores por defecto a la configuración no secreta y valida credenciales, puerto, TTL y secreto JWT. |
| `database/` | Conexión PostgreSQL con GORM, migración de modelos y creación idempotente de cuentas/datos demo. |
| `internal/models/` | Structs persistentes, relaciones GORM, nombres de tabla y constantes de roles, invitaciones y estados. |
| `internal/repository/` | Consultas y escrituras de persistencia: tareas, cuentas y autorización/acceso a tablero. Traduce ausencia/conflicto en errores de dominio del repositorio. |
| `internal/repository/filas/` | Código generado por sqlc v1.31.1 para las consultas declaradas en `db/consultas.sql`. |
| `db/` y `sqlc.yaml` | Esquema acotado de `tareas`, consultas sqlc y configuración de generación de código. |
| `internal/services/` | Reglas de negocio: autenticación y JWT, autorización de pertenencia al tablero, validación de tareas y transiciones; emite avisos de dominio sin depender del transporte WebSocket. |
| `internal/handlers/` | Adaptadores HTTP: leen path/body, llaman al servicio y serializan respuestas JSON y errores con códigos HTTP. |
| `internal/middleware/` | Exige el esquema Bearer, valida el JWT y pasa el principal autenticado en el contexto de la petición. |
| `internal/httpapi/` | Compone repositorios, servicios y handlers en el `ServeMux`; aplica límite de login y CORS, y contiene la prueba de integración del router. |
| `internal/transporte/` | Autentica las conexiones WebSocket y entrega avisos a los usuarios o roles correspondientes. |
| `docs/` | OpenAPI, colección Bruno de demostración y documentación del proyecto/hitos. `docs/openapi.yaml` incluye explícitamente operaciones planeadas además de las disponibles. |
| `go.mod` | Módulo y dependencias Go: JWT, godotenv, bcrypt vía `x/crypto`, GORM y driver PostgreSQL. |
| `docker-compose.yml` | Servicio local de PostgreSQL para desarrollo, según el README. |
| `compose.yaml` | Stack de entrega local: PostgreSQL, inicialización de roles, migración de una sola ejecución y API con credenciales separadas. |
| `docker/postgres/01-roles.sh` | Script de inicialización de PostgreSQL que crea el usuario de migración y el usuario limitado de la API, y asigna la propiedad del esquema. |
| `.env.example` / `.env` | Plantilla de nombres de configuración y valores locales (el archivo `.env` se indica como ignorado por Git). |

La estructura de carpetas se describe a partir de los archivos consultados; no se atribuyen a la API handlers para comentarios, tableros o columnas porque no están conectados al router.

## Flujo de una petición

1. `main.go migrate` conecta con el usuario de migración, ejecuta las migraciones GORM, crea los datos demo y asigna permisos al usuario de la API. En el modo normal, el servidor conecta como usuario de ejecución y construye el repositorio compuesto de tareas con sqlc y GORM.
2. `internal/httpapi/router.go` recibe el repositorio de tareas por interfaz, crea los repositorios de acceso/cuentas y servicios, conecta el servicio de tareas con `Avisos`, y registra rutas HTTP y WebSocket. También aplica CORS y limita los intentos de login.
3. En rutas protegidas, `middleware.RequireAuth` lee `Authorization: Bearer ...`, valida JWT y adjunta el identificador/rol al contexto. Sin token válido responde `401`.
4. El handler valida/decodifica datos HTTP y llama al servicio correspondiente.
5. El servicio aplica reglas de acceso y negocio mediante la interfaz del repositorio. El adaptador compuesto `TareaSqlcRepository` usa sqlc para `FindByID` y `UpdateState`; delega `ListByBoard`, `Create` y `FindColumn` al repositorio GORM embebido. La consulta por ID complementa la tarea con la columna usando ese repositorio, necesaria para comprobar el tablero.
6. El handler convierte el resultado o error conocido en JSON y código HTTP; el router devuelve la respuesta al cliente.

En autenticación, `POST /login` sigue el camino handler → servicio de autenticación → repositorio de cuentas; el servicio compara bcrypt y firma un JWT HS256. En las demás rutas protegidas, el middleware autentica primero y el servicio autoriza el acceso al tablero/tarea.

## Decisiones respaldadas por el código

- **Autenticación:** JWT firmado HS256; claims de usuario, rol, emisor, sujeto y vencimiento. El TTL por defecto es 8 horas y puede configurarse. Las contraseñas demo se generan y comparan con bcrypt. `JWT_SECRET` debe definirse mediante el entorno y tener al menos 32 caracteres en todos los entornos.
- **Autorización:** la pertenencia al tablero se comprueba en servicios/repositorios para consultar o crear tareas. Solo el rol `propietario` puede cambiar el estado; un colaborador recibe `403`.
- **Validación:** los handlers exigen JSON válido, rechazan claves desconocidas y limitan el cuerpo a 64 KiB. Los servicios validan título, longitud del contenido, columna y transiciones. El modelo de tarea incluye una restricción de estados permitidos en base de datos.
- **Persistencia:** PostgreSQL con migración automática de GORM y relaciones/índices declarados en structs. En la configuración ejecutada por `main.go`, sqlc v1.31.1 genera la búsqueda por ID y la actualización condicional de estado; el adaptador GORM conserva las demás operaciones de tarea. La actualización condiciona la escritura al estado anterior para detectar conflictos concurrentes.
- **Errores:** handlers centralizan conversión de errores conocidos a JSON y estados HTTP (400, 401, 403, 404, 409 y 422). Errores no clasificados se registran en servidor y se exponen como 500 genérico.

## Motivos y efectos para mantenimiento

La separación permite cambiar el formato HTTP en handlers sin mezclar reglas de negocio, concentrar reglas de tareas/autorización en servicios y mantener consultas en repositorios. Los DTOs de tarea mantienen el contrato JSON separado de los structs persistentes. La interfaz del repositorio de tareas permite alternar su implementación sin cambiar las reglas del servicio. La composición explícita del router deja visible el cableado de dependencias. La prueba de integración construye el router contra una transacción de PostgreSQL.

La contrapartida observada es que los servicios aún usan modelos persistentes y no toda dependencia está abstraída; por ello no se afirma que el dominio esté aislado como en arquitectura limpia. El adaptador sqlc también mezcla una consulta generada con la carga GORM de la columna requerida para autorización.

## Semana 10 · transacciones

### D1 · Caso que requiere atomicidad

Las operaciones actuales de `TareaService` no escriben en dos tablas dentro de un mismo caso de uso: `Create` inserta una fila de `tareas` y `ChangeState` actualiza esa fila. Por tanto, el código real no necesita hoy una transacción que coordine dos escrituras. El fragmento de referencia `ConfirmarYCobrar` sí muestra el problema hipotético: primero guarda el cambio de estado de una reserva y luego crea un pago; si falla el segundo paso, queda una reserva confirmada sin pago. En el dominio Notix, un ejemplo futuro sería crear una tarea y también su primer comentario, pero el API actual no implementa esa operación conjunta.

### D2 · Alternativas consideradas

1. Ejecutar ambas llamadas al repositorio por separado. Es simple, pero si la segunda escritura falla deja persistido solo el primer cambio; incumple la atomicidad del caso hipotético.
2. Iniciar una transacción en el handler o en `TareaService`, pasando directamente `*gorm.DB` o `*sql.Tx`. Puede agrupar las escrituras, pero acopla la capa de negocio a GORM o `database/sql` y dificulta sustituir adaptadores y probar el caso con un repositorio falso.
3. Definir una unidad de trabajo/interfaz transaccional en la capa de negocio e implementarla en cada adaptador. La operación completa se ejecutaría mediante repositorios vinculados a una misma transacción; el servicio expresaría el caso de uso sin conocer el motor. Es la opción conceptual preferible si Notix incorpora una operación con varias escrituras.

### D3 · Diseño previsto si aparece ese caso

Si se implementara el caso futuro de crear tarea y comentario de forma atómica, el servicio recibiría una abstracción de transacción de negocio (por ejemplo, `WithinTransaction(func(TareaRepository, ComentarioRepository) error) error`). El adaptador GORM la implementaría con `db.Transaction`; el adaptador sqlc abriría `BeginTx`, construiría `filas.New(tx)` mediante `Queries.WithTx(tx)`, confirmaría al terminar sin error y revertiría ante error. Ambos repositorios usados dentro de la operación tendrían que compartir la misma transacción. El servicio mantendría las reglas y el orden del caso; handler, servicio y entidades no importarían GORM ni `database/sql`.

Este diseño es una decisión razonada para un requisito futuro, no código implementado en el taller: las operaciones reales no requieren coordinar dos escrituras. La generación sqlc actual incluye únicamente búsqueda por ID y actualización de estado.

### D4 · Alternativa descartada

Se descarta abrir/confirmar/revertir la transacción directamente desde el handler o hacer que el servicio importe `gorm.DB` o `sql.Tx`. Eso trasladaría persistencia al transporte o filtraría el motor a la capa de negocio, acoplaría el caso de uso a un adaptador y haría más difícil probarlo sin PostgreSQL.

### D5 · Condición para sqlc

En una futura operación transaccional, todas las consultas sqlc del caso tendrían que ejecutarse con el mismo `*sql.Tx`, mediante un único conjunto de `Queries` ligado con `WithTx`. No se debe combinar una escritura sqlc fuera de la transacción con otra GORM dentro de ella (ni crear una transacción independiente por adaptador), porque ante un fallo volverían a existir resultados parciales.

### D6 · Alcance de esta entrega

No se añadieron tablas, entidades ni código transaccional: el caso actual no contiene una operación de dos escrituras que lo justifique. Esta sección documenta el análisis y la opción para un requisito futuro; no afirma que `ConfirmarYCobrar`, pagos, comentarios automáticos ni una unidad de trabajo existan en Notix.
## Semana 11 · el contenedor

### D1 · Qué entra en la imagen

La imagen final `notix:latest` ocupa 33,4 MB en disco (9,86 MB de contenido) e incluye el binario estático de 17,8 MB y los archivos mínimos de Distroless. Las herramientas de Go, las dependencias descargadas y el código fuente quedan en la etapa `compilacion`, que ocupa 1,62 GB en disco (386 MB de contenido). Sin `.dockerignore`, `.env` se enviaría en el contexto de construcción y quedaría en `/src` dentro de la etapa de compilación; no se copiaría a la imagen final, porque la etapa final solo copia `/servidor`. Excluirlo evita exponer el secreto en el contexto y en las capas/cache de compilación.

### D2 · Dónde está la base, vista desde el contenedor

Dentro de un contenedor, `localhost` apunta al propio contenedor, donde no corre PostgreSQL. La base del proyecto está publicada en el puerto `5434` de la máquina anfitriona; por eso el contenedor usa `host.docker.internal` como `DB_HOST` y conserva `DB_PORT=5434`. En un servidor, se configuraría el nombre DNS o dirección de la base accesible desde ese entorno, junto con sus credenciales y reglas de red; no se dependería de `host.docker.internal`.

### D3 · Los puertos

Se ejecutó `-p 8080:8080`: el primer `8080` es el puerto de la máquina al que se conecta Bruno y el segundo es el puerto dentro del contenedor. El segundo debe coincidir con `PORT=8080`, donde escucha la API. Si no coincide, Docker dirige el tráfico a un puerto sin servidor y la API no será accesible por ese mapeo.

### D4 · La hora

Las fechas de la respuesta 3 conservan el mismo instante: por ejemplo, `2026-10-24T11:54:47.280102-05:00` con `go run` y `2026-10-24T16:54:47.280102Z` en el contenedor. Distroless entrega UTC y la API serializa el instante con su zona/offset, por lo que cambió la representación, no la hora real. Se mantiene la fecha en UTC en el contenedor y los clientes deben interpretar el offset para mostrarla en su zona local.

### Registro de peticiones HTTP

El middleware de logging escribe en la salida estándar el método, la ruta y el código HTTP de cada petición, de modo que `docker logs` permite verificar las respuestas atendidas por el contenedor. No registra parámetros de consulta ni tokens.

## Semana 11 · reto: la API y la base, juntas

### D5 · Cómo encuentra la API a la base

Compose pone ambos servicios en su red privada. La API usa `DB_HOST=postgres`, que es el nombre del servicio de la base, y `DB_PORT=5432`, el puerto interno de PostgreSQL. No usa `host.docker.internal` ni el puerto `5434`, que pertenece al acceso desde la máquina anfitriona configurado en `docker-compose.yml` para desarrollo.

### D6 · El orden de arranque

El servicio `postgres` tiene un `healthcheck` con `pg_isready`; `api` depende de que la base esté `service_healthy`. Así, Compose espera a que PostgreSQL acepte conexiones antes de iniciar la API y ejecutar sus migraciones y semillas. El 12 de noviembre de 2026 se probó desde volumen vacío tres veces seguidas con `docker compose down -v` y `docker compose up -d --build`; en las tres, PostgreSQL pasó a `healthy` y la API arrancó sin cambios al código Go.

### D7 · Dónde quedan los datos

El servicio PostgreSQL monta el volumen nombrado `notix-compose-data` en `/var/lib/postgresql/data`. `docker compose down` elimina contenedores y red, pero conserva ese volumen; `docker compose down -v` también lo elimina. Se comprobó el 12 de noviembre: la tabla `tareas` tenía 2 registros antes de `down`, y conservó los mismos 2 después de `up -d --build` sin `-v`.

### D8 · Los secretos

`compose.yaml` no contiene claves ni contraseñas literales. Tanto Compose como la aplicación exigen que `DB_PASSWORD` y `JWT_SECRET` estén definidas en el entorno; se pueden proporcionar desde el `.env` local o desde la terminal, y Compose las pasa a los servicios mediante interpolación. `JWT_SECRET` debe tener al menos 32 caracteres. `.env` está ignorado por Git; `.env.example` solo contiene los nombres de las variables, no sus valores. Para las pruebas de esta fase se usaron valores de desarrollo proporcionados al proceso Compose, sin crear un archivo `.env`.

### D9 · Lo que se publica en la máquina

Solo se publica el puerto de la API: `${PORT:-8080}` en la máquina hacia el mismo puerto en el contenedor. PostgreSQL no publica ningún puerto del host, por lo que no choca con el contenedor de la semana 3 en `5434`. Para consultar la base de Compose se puede usar `docker compose exec postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"'`.

## Semana 12 · CORS, inyección y límite de login

### D1 · SQL e intento de inyección

La búsqueda revisó 22 coincidencias y clasificó 16 operaciones que construyen
o ejecutan SQL. Los valores variables llegan a GORM mediante `?` o como
identificadores numéricos ya validados; la auditoría no encontró una consulta
que concatenara texto del cliente. La respuesta guardada en
`docs/taller12/inyeccion.txt` fue `400 invalid_id`. Por ello no se cambió una
consulta: el código ya separaba los valores del SQL.

### D2 · Origen CORS

La API permite `http://localhost:5173`, junto con GET, POST y PATCH y los
encabezados Authorization y Content-Type. No usa `*` porque solo se configuró
el origen conocido del frontend durante este taller. `main.go` envuelve el
router con el handler CORS; las solicitudes OPTIONS no permitidas se contestan
sin `Access-Control-Allow-Origin`. La evidencia `cors_no_permitido.txt`
muestra que el servidor puede responder HTTP 200 a una petición previa, pero
sin ese encabezado el navegador no entrega la respuesta al origen. En un
despliegue habría que configurar el origen real del frontend.

### D3 · Límite de intentos

`POST /login` admite cinco intentos por IP en una ventana de un minuto. El
sexto intento fue el primero en recibir `429 Too Many Requests`, con
`Retry-After: 60`; el séptimo también recibió 429. Las cinco primeras
respuestas fueron 401, con `X-RateLimit-Remaining` de 4 a 0. La evidencia
completa está en `docs/taller12/rafaga.txt`. El límite se instala solo en
`POST /login`, porque protege la comprobación de credenciales sin restringir
las demás operaciones autenticadas.

### D4 · IP usada por el limitador

El middleware `ClientIPFromRemoteAddr` de chi lee la dirección de la conexión
TCP y la coloca en el contexto; `httprate` la normaliza con
`CanonicalizeIP` para identificar el contador por cliente. No se usa
`X-Forwarded-For`, que podría ser enviado o alterado por el cliente. Si la API
se publica detrás de un proxy, `RemoteAddr` identifica al proxy; el despliegue
deberá configurar una resolución de IP que confíe únicamente en los proxies
conocidos antes de esperar límites independientes por cliente.

## Semana 12 · reto de mínimo privilegio

### D5 · Usuario y permisos de la API

Compose crea roles separados: `notix_admin` administra el clúster, el usuario
de migración es dueño del esquema y de las tablas, y `notix_api` ejecuta el
servidor. A `notix_api` se le concede `USAGE` en `public`, `SELECT` en
`cuentas`, `usuarios`, `tableros`, `tableros_compartidos`, `columnas` y
`tareas`, además de `INSERT` y `UPDATE` solo en `tareas` y `USAGE, SELECT` en
`tareas_id_seq`. No tiene permiso de crear objetos ni es dueño de las tablas.
Los seis estados de la columna «Con el usuario de la API (reto)» se
conservaron; el resultado real de intentar `DROP TABLE tareas` fue
`must be owner of table tareas`, registrado en `docs/taller12/reto_drop.txt`.

### D6 · Quién crea y modifica las tablas

La imagen de PostgreSQL ejecuta `docker/postgres/01-roles.sh` en el primer
arranque de un volumen para crear los roles y separar la propiedad del
esquema. Luego el servicio de una sola ejecución `migrate` conecta con el
usuario de migración, corre `AutoMigrate`, aplica la siembra demo y otorga los
permisos específicos de la API. El contenedor de la API espera a que esa tarea
termine; durante sus reinicios solo conecta con `notix_api` y no intenta
migrar. `docker compose down -v` y `docker compose up -d --build` se probaron
desde cero el 19 de noviembre de 2026. Los secretos se pasaron al entorno de
Compose; no se añadieron contraseñas al repositorio.

### D7 · Alcance de una inyección bajo este rol

La auditoría no halló una consulta vulnerable: el correo, los identificadores
y el estado se envían a GORM como parámetros o valores tipados. Por tanto, las
pruebas guardadas no lograron convertir esos datos en SQL ejecutable. Además,
el usuario de la API no es dueño de los objetos y no puede ejecutar DDL como
`DROP TABLE`; su alcance de escritura queda limitado a insertar y actualizar
tareas. El usuario de administración conserva la capacidad de administrar
roles y objetos y se usa solo para inicializar PostgreSQL.
`docs/taller12/reto_usuarios.txt` registra los roles observados con `\du`.
## Semana 13 · los avisos en tiempo real

### D1 · Por qué WebSocket y no SSE ni sondeo

Notix avisa al creador de una `Tarea` cuando cambia su estado. El mensaje viaja del servidor al navegador e incluye `tipo`, `id` y `estado`; el navegador no envía mensajes de aplicación por el WebSocket. El sondeo podría detectar el cambio después de su siguiente intervalo, con una demora máxima aproximada de ese intervalo, y generaría peticiones aunque no haya cambios. SSE bastaría para este flujo de un solo sentido: el navegador recibe eventos y las modificaciones siguen usando HTTP. Se usa WebSocket porque el punto 3 del taller lo exige, no porque el flujo actual necesite comunicación bidireccional. Su costo es mantener conexiones abiertas y gestionar su ciclo de vida, concurrencia, búferes y autorización por origen y token.

### D2 · Quién recibe cada aviso

La llave de `Avisos.canales` en `internal/transporte/avisos.go` es el ID del usuario convertido a texto decimal. `Conectar` la obtiene de `claims.UserID` y la convierte con `strconv.FormatUint`. El dueño del registro es `Tarea.CreadorID`, asignado en `TareaService.Create` desde el `userID` autenticado que recibe `TareaHandler.Create`. Después de guardar el cambio de estado, `TareaService.ChangeState` llama a `Enviar(fmt.Sprint(task.CreadorID), aviso)`. Ambas rutas producen la misma representación del ID, por lo que el aviso se busca en el canal del creador y no se difunde a todos los colaboradores.

Cada cliente tiene un búfer de 16 avisos. Si está lento y el canal está lleno, `Enviar` no espera y descarta ese aviso por el `default`; así una conexión lenta no bloquea el cambio guardado. Si hubiera dos copias de la API, cada proceso tendría su propio mapa en memoria: una instancia no encontraría los WebSockets conectados a la otra. Haría falta distribuir los avisos mediante un componente compartido, por ejemplo un publicador/suscriptor; actualmente no existe esa distribución.

### D3 · El token en la dirección

`GET /ws` está registrado sin `RequireAuth` en `internal/httpapi/router.go` porque el WebSocket del navegador no permite establecer el encabezado `Authorization` como lo hace una petición HTTP normal. Por eso `Avisos.Conectar`, en `internal/transporte/avisos.go`, lee el token de la query y lo valida con `AuthService.Authenticate` antes de llamar a `websocket.Accept`; un token ausente o inválido recibe `401` antes del cambio de protocolo. `OriginPatterns` permite únicamente `http://localhost:5173`: el origen limita qué página puede abrir la conexión desde un navegador, pero no sustituye la autenticación del usuario.

`middleware.LogRequests` registra `r.URL.Path`, no la query, para evitar que el token aparezca en el log de peticiones de la aplicación. La expiración JWT se valida al conectar; el código no vuelve a autenticar una conexión ya aceptada, así que el vencimiento del token no la cierra por sí solo. La conexión termina cuando se cierra el WebSocket o falla su lectura/escritura.

## Semana 13 · reto: lo nuevo, al negocio

### D4 · Cómo sabe a quién avisar

`Avisos.Conectar` valida el JWT y obtiene el rol de `TokenClaims.Role`. Al registrar la conexión, conserva ese rol en un índice adicional por rol, además del índice por usuario que ya se usa para los avisos de cambio de estado. `TareaService.Create` notifica la creación después de guardar y solo pasa el ID del creador y el de la `Tarea`; no conoce WebSocket ni decide qué rol debe recibir el evento. `Avisos.AvisarCreacion` decide el destino: envía `tarea_nueva` con el ID a las conexiones del rol `propietario` y excluye al creador. El aviso `estado_cambiado` sigue dirigiéndose únicamente al canal asociado a `Tarea.CreadorID`.

El rol se toma de los claims al conectar. Si el rol de una cuenta cambia mientras su WebSocket sigue abierto, el índice conserva el rol del token usado en esa conexión hasta que se desconecte; el nuevo rol se aplica al volver a autenticar y conectar. Esta decisión mantiene la difusión fuera del servicio, aunque no revoca de inmediato una conexión abierta si cambia el rol.

## Semana 13 · hito 3 · IA: dos proveedores con una interfaz

### D1 · Qué elegimos

Dos adaptadores: **Google Gemini** (PROVEEDOR_IA=gemini) y **Groq** (PROVEEDOR_IA=groq).
Ambos cumplen la interfaz sistente.Modelo declarada en internal/asistente.
El negocio (Asistente.Interpretar) no importa 
et/http ni internal/modelos:
solo conoce la interfaz. Cambiar de proveedor es cambiar la variable de entorno.
Para agregar un tercero basta con un archivo nuevo en internal/modelos/ y un
case en Elegir; internal/asistente no se toca.

### D2 · Qué descartamos

- **SDK oficial de Gemini para Go:** agrega una dependencia grande, acopla el
  código al proveedor y hace más difícil sustituirlo. La API REST con un cliente
  HTTP estándar es suficiente y más portable.
- **Llamada al modelo desde el handler o desde el cliente:** el handler no tiene
  interfaz, cambiar de proveedor obliga a tocar el negocio (criterio 2.6). La
  llamada desde el cliente expone la clave API al navegador.
- **Un único proveedor:** la guía exige dos y la variable PROVEEDOR_IA en
  Render.

### D3 · Por qué

La interfaz Modelo aísla al negocio del proveedor. Los adaptadores son los
únicos que saben cómo armar la petición HTTP a cada API (cabecera distinta,
formato de respuesta distinto). Las claves nunca están en el código: viven en
variables de entorno (GEMINI_API_KEY, GROQ_API_KEY) y en Render.

## Hito 3 · Guía 3 · MCP

### D1 · Herramientas que expone el servidor MCP

El servidor MCP expone cuatro herramientas sobre las tareas:

| Herramienta | Qué hace |
| --- | --- |
| `mis_tareas` | Lista las tareas del tablero que la persona puede ver (es miembro). Filtro opcional por `tablero_id` y `estado`. |
| `ver_tarea` | Muestra una tarea por su ID. Devuelve 403 si el usuario no tiene acceso al tablero. |
| `crear_tarea` | Crea una tarea pendiente en la columna indicada, a nombre de quien la pide. |
| `mover_tarea` | Cambia el estado de una tarea. 403 si es colaborador; 422 si la transición no está permitida. Solo el propietario del tablero puede usarla. |

### D2 · Herramientas que se dejaron fuera, y por qué

**`eliminar_tarea`:** La eliminación no se deshace. Un asistente puede malinterpretar
la intención del usuario (por ejemplo, confundir "quita eso" con una orden de borrado
permanente). El riesgo de pérdida irreversible de datos supera la conveniencia de
tenerla disponible por MCP. Si el usuario necesita eliminar, lo hace directamente
desde la API con su propio cliente HTTP, donde la intención es explícita.

**`pagar_tablero`:** El pago requiere el número de tarjeta de crédito (16 dígitos).
Ese dato es sensible y no debe fluir por un modelo de lenguaje. Transmitir el número
de tarjeta a través de un asistente de IA viola las buenas prácticas de manejo de
datos de pago (PCI-DSS). Si el usuario quiere pagar un tablero, lo hace directamente
con `POST /tableros/{id}/pago`.

### D3 · Qué impide que la IA haga algo que el usuario no puede (pregunta 8 de la defensa)

La herramienta no tiene ningún `if` de permisos. Solo construye un `services.Quien`
con el `UserID` y el `Subject` del token que verificó el guardia del SDK
(`auth.RequireBearerToken`). Ese `Quien` se pasa al servicio (`MoverParaQuien`,
`CrearPorQuien`, etc.), que llama exactamente a la misma lógica que usa el handler
HTTP: `ChangeState` consulta `RoleForBoard` y devuelve `ErrForbidden` si el usuario
no es propietario del tablero.

Si la persona no puede cambiar el estado desde la API HTTP, tampoco puede pedírselo
al asistente: el token es el mismo, el servicio es el mismo, la regla es la misma.
El servidor MCP es otra puerta al mismo negocio, no un camino alternativo con menos
controles.

---

## Hito 3

Esta sección responde las ocho preguntas del apartado 5.4 del enunciado con los
títulos exactos que pide la rúbrica: «Qué elegimos», «Qué descartamos» y «Por qué»
(en la pregunta 6, «Qué cambiamos» y «Por qué»). Cada respuesta se escribe en la
rama donde se toma la decisión y crece con cada integración.

### D-arq-1 · Máquina de estados como mapa

#### Qué elegimos
La máquina de estados de las tareas se implementa como un mapa en
`internal/services/negocio/transiciones.go`. `validTransition` en
`tarea_service.go` conserva su firma original y delega en `negocio.EsValida`.
`TestValidTransition` sigue intacto.

#### Qué descartamos
Mantener la lógica de transiciones dentro de los handlers o en un switch suelto.

#### Por qué
Un estado nuevo requiere una línea o un archivo nuevo en el mapa; no se toca ningún
handler ni ninguna prueba existente. El PDF exige que el cambio sorpresa «B»
(estado nuevo) sea absorbible con mínimos cambios de código.

---

### D-arq-2 · DTOs por entidad en archivos propios

#### Qué elegimos
Los DTOs de entrada y de respuesta viven en archivos separados por entidad dentro
de `internal/handlers/` (por ejemplo, `tablero_dtos.go`, `tarea_dtos.go`).

#### Qué descartamos
Un único archivo de DTOs para todo el sistema, o DTOs mezclados con los handlers.

#### Por qué
Facilita encontrar y modificar el contrato de una entidad sin tocar el handler.
Para el cambio sorpresa «A» (campo nuevo en la entidad principal), solo se toca
el DTO de entrada y el de respuesta de esa entidad.

---

### D-arq-3 · GraphQL en `internal/graphql/`

#### Qué elegimos
Los resolvedores GraphQL viven en `internal/graphql/`. El handler llama a
`services.ReporteService`; los resolvedores no importan GORM, `database/sql`
ni sqlc.

#### Qué descartamos
Resolvedores que acceden directamente a la base de datos.

#### Por qué
Mantiene la misma dirección de dependencia que el resto de la API: handlers →
services → interfaces de repository. El cambio sorpresa «C» (reporte nuevo) solo
requiere un campo en el esquema, un método en el servicio y un resolvedor nuevo;
no hay que tocar la capa de base de datos directamente.

---

### D-arq-migraciones · Migraciones SQL con archivos numerados

#### Qué elegimos
Un paquete `db/migrations/` con archivos `.sql` embebidos, una transacción por
archivo y una tabla `migraciones` que registra los ya aplicados. El comando
`migrate` los ejecuta después de AutoMigrate y de los GRANTs.

#### Qué descartamos
Reescribir todo en SQL a mano ni sustituir AutoMigrate (riesgo alto a cinco días
del cierre con la base ya publicada).

#### Por qué
AutoMigrate maneja las tablas que no cambian; las migraciones SQL cubren los
cambios nuevos (columnas de embudo, tabla `eventos_embudo`). Idempotente: correr
`migrate` dos veces no repite nada. Los GRANTs de las tablas nuevas van dentro
del SQL de cada migración.

---

### 1. Broker o tabla de pendientes para la cola

#### Qué elegimos
Una tabla de pendientes en PostgreSQL (`cola.mensajes`), en el mismo servidor de
base de datos que ya usa la API.

#### Qué descartamos
Un broker externo (RabbitMQ, Redis, NATS).

#### Por qué
Notix ya usa PostgreSQL. Guardar la solicitud de pago y el mensaje en la cola dentro
de la misma transacción elimina la inconsistencia sin añadir infraestructura: si
la API cae después de crear la solicitud pero antes de publicar el mensaje, la
transacción se revierte y no queda una solicitud pendiente sin mensaje. Con un broker
externo habría que coordinar dos sistemas distintos y asumir el riesgo de que uno
escriba y el otro no. El costo: la cola es síncrona con la base, lo que añade
latencia de escritura en lugar de la del broker; para el volumen de Notix ese costo
es irrelevante.

---

### 2. Cómo se evita cobrar dos veces

#### Qué elegimos
Una clave de idempotencia por pago: un identificador único generado por la API al
crear la solicitud (`rand.Text()`), guardado en `solicitudes_pago.clave` (columna
`UNIQUE`) y enviado en el mensaje `cobro_pedido`. El microservicio de pagos usa esa
clave como `PRIMARY KEY` de la tabla `cobros` con `ON CONFLICT DO NOTHING`: si el
mismo mensaje llega dos veces, la segunda inserción no ocurre y el servicio reconoce
que ya se procesó.

#### Qué descartamos
Deduplicación por `tablero_id` o por número de tarjeta. Deduplicar por tablero
impediría reintentar un pago rechazado. Deduplicar por tarjeta no funciona si el
usuario cambia de tarjeta.

#### Por qué
La clave de idempotencia es el patrón estándar para colas de mensajes: cada mensaje
tiene una identidad única que el consumidor puede usar para detectar duplicados sin
conocer el contenido del negocio. La prueba `TestMismoPagoDosVecesSeCobraUnaVez`
lo verifica en `pagos/internal/cobros/cobros_test.go`.

---

### 3. WebSocket frente a SSE y sondeo

#### Qué elegimos
WebSocket (`GET /ws?token=<token>`).

#### Qué descartamos
SSE (Server-Sent Events) y sondeo periódico.

#### Por qué
El sondeo genera peticiones aunque no haya cambios y detecta el cambio con un retraso
igual al intervalo. SSE bastaría para el flujo actual (el servidor envía, el cliente
solo recibe), pero WebSocket es compatible con la misma infraestructura y el taller
lo requería. El costo de WebSocket frente a SSE es mantener conexiones bidireccionales
abiertas y gestionar su ciclo de vida, concurrencia y búferes; para Notix ese costo
es asumible y la implementación está encapsulada en `internal/transporte/avisos.go`.

---

### 4. Por qué los reportes van por GraphQL y el resto por REST

#### Qué elegimos
GraphQL en `/graphql` para los reportes de gestión; REST para todas las operaciones
CRUD del negocio.

#### Qué descartamos
Todo por GraphQL, o todo por REST con rutas de reporte dedicadas.

#### Por qué
Los reportes son consultas ad hoc con múltiples dimensiones (por columna, por
prioridad, por fecha) donde el cliente necesita elegir qué campos recibir. GraphQL
encaja bien ahí: una sola ruta, el cliente declara la forma de los datos y el
servidor protege contra consultas abusivas con un límite de profundidad. Las
operaciones CRUD tienen contratos fijos y semántica HTTP clara (201, 204, 403, 422);
meter esas reglas en GraphQL haría el código más complejo sin beneficio. Mantener
REST para el CRUD y GraphQL solo para reportes da lo mejor de los dos sin mezclar
responsabilidades. La rúbrica exige los dos transportes por separado (criterio 2.4).

---

### 5. La plataforma del cliente

#### Qué elegimos
Una aplicación web con **React 18 + TypeScript + Vite**. Los tipos se escriben
a mano desde `docs/openapi.yaml` con los nombres exactos del backend (sin
traducir). Las dependencias de producción son mínimas y con versión fija:
`react-router-dom` para el enrutamiento, `@tanstack/react-query` para las
peticiones y la caché, y `@dnd-kit/core` + `@dnd-kit/sortable` para arrastrar
y soltar tareas entre columnas. El build produce un sitio estático (`dist/`)
que Render sirve como CDN, sin servidor de Node.

#### Qué descartamos
- **Next.js:** añade SSR y dependencias de servidor innecesarias para un sitio
  estático. El criterio de publicación solo exige HTTPS y etiquetas Open Graph,
  que el `index.html` estático cubre.
- **Vue / Svelte / Angular:** el equipo conoce React; cambiar aumenta el riesgo
  en el tiempo que queda.
- **Tipos generados desde el contrato:** requieren un paso de CI extra que puede
  fallar en Render y añade una dependencia de herramienta. Los tipos a mano son
  más simples y se mantienen sincronizados con el contrato durante los cambios
  de las pruebas con usuarios.
- **`react-beautiful-dnd`:** ya no se mantiene. `@dnd-kit` es su sucesor y es
  más ligero.

#### Por qué
React + TypeScript + Vite es la opción con menos fricción de despliegue: `npm ci`
y `npm run build` producen `dist/` sin pasos adicionales. TypeScript captura los
cambios de contrato en tiempo de compilación. La arquitectura de una sola capa de
acceso a la API (`src/api/`) hace que el cambio sorpresa «A» (campo nuevo en la
entidad principal) solo toque el tipo y el módulo de la API, sin tocar las
pantallas. Los criterios de demostración (arrastrar y soltar, WebSocket, GraphQL)
tienen soluciones directas en el ecosistema React.

---

### 6. Qué cambiaron por las pruebas con usuarios

#### Qué cambiamos
Añadimos el botón de 'Actualizar Plan' a la página inicial 'Mis Tableros' y movimos la ubicación del botón 'Miembros' dentro del tablero para que sea más visible para nuestros usuarios.

#### Por qué
El Botón de Actualizar Plan solo era visible dentro de algún tablero y para agilizar las funcionalidades lo colocamos también en nuestra pantalla de inicio. 
El botón de Miembros se encontraba oculto tras un menú desplegable y al ser una funcionalidad importante debía ser más visible para que nuestros usuarios puedan encontrarlo sin necesidad de ayuda y el sistema fuera más intuitivo.

---

### 7. Los dos proveedores de IA y cómo se cambia de uno a otro

#### Qué elegimos
Dos adaptadores: **Google Gemini** (`PROVEEDOR_IA=gemini`) y **Groq**
(`PROVEEDOR_IA=groq`). Ambos implementan la interfaz `asistente.Modelo` declarada
en `internal/asistente`. El negocio (`Asistente.Interpretar`) no importa `net/http`
ni `internal/modelos`: solo conoce la interfaz. Cambiar de proveedor es cambiar la
variable de entorno. Para agregar un tercero basta con un archivo nuevo en
`internal/modelos/` y un `case` en `Elegir`; `internal/asistente` no se toca.

#### Qué descartamos
- SDK oficial de Gemini para Go: añade una dependencia grande, acopla el código al
  proveedor y dificulta sustituirlo. La API REST con un cliente HTTP estándar es
  suficiente y más portable.
- Llamada al modelo desde el handler o desde el cliente: el handler no tiene
  interfaz, cambiar de proveedor obliga a tocar la capa de transporte. La llamada
  desde el cliente expone la clave API al navegador.
- Un único proveedor: el PDF exige dos y la variable `PROVEEDOR_IA` en Render.

#### Por qué
La interfaz `Modelo` aísla al negocio del proveedor. Los adaptadores son los únicos
que saben cómo armar la petición HTTP a cada API. Las claves nunca están en el
código: viven en variables de entorno (`GEMINI_API_KEY`, `GROQ_API_KEY`) y en Render.

---

### 8. Qué herramientas expone el servidor MCP y cuáles se dejaron fuera, y por qué

#### Qué elegimos
Cuatro herramientas sobre las tareas: `mis_tareas`, `ver_tarea`, `crear_tarea` y
`mover_tarea`. Al menos una cambia algo (`crear_tarea` y `mover_tarea`).

#### Qué descartamos
- **`eliminar_tarea`:** la eliminación es irreversible. Un asistente puede
  malinterpretar «quita eso» como un borrado permanente. El riesgo supera la
  conveniencia; si el usuario quiere eliminar, lo hace directamente desde la API.
- **`pagar_tablero`:** el pago requiere el número de tarjeta (16 dígitos). Ese dato
  no debe fluir por un modelo de lenguaje; hacerlo violaría las buenas prácticas de
  PCI-DSS. El usuario paga directamente con `POST /tableros/{id}/pago`.

#### Por qué
Las herramientas del MCP son otra puerta al mismo negocio: llaman a los servicios
con el `Quien` del token del usuario, y el servicio aplica exactamente las mismas
reglas de acceso que para HTTP. No se duplica lógica de permisos. Se exponen solo
las operaciones que un asistente puede ejecutar sin riesgo de pérdida irreversible
de datos ni de fuga de información sensible.
