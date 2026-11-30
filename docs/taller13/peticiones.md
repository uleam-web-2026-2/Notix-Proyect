# Semana 13 · las seis peticiones del hito 2

| Petición               | Antes (taller 12)      | Con el WebSocket | Con el reto |
| ---------------------- | ---------------------- | ---------------- | ----------- |
| 1 sin token            | `401`                  | `401`            | `401`       |
| 2 login                | `200` (token devuelto) | `200`            | `200`       |
| 3 con token            | `200`                  | `200`            | `200`       |
| 4 rol sin permiso      | `403`                  | `403`            | `403`       |
| 5 cambio permitido     | `200`                  | `200`            | `200`       |
| 6 transición prohibida | `422`                  | `422`            | `422`       |

La columna «Con el reto» se llena solo si hicieron el reto.
Antes de esta vuelta, el servidor se arrancó otra vez: el límite del taller 12
cuenta los inicios de sesión durante un minuto.

La columna «Antes (taller 12)» corresponde al estado de `main` después del
merge de Taller 12 (`df84c77`) y antes de integrar WebSocket. Las columnas
posteriores registran los mismos códigos HTTP en las verificaciones directas
de la API durante la integración de WebSocket y del reto. Los logs de esas
peticiones están en `logs_avisos.txt`; las pruebas específicas están en
`prueba_websocket.txt` y `prueba_reto.txt`. La colección de Bruno no se ejecutó
en esta verificación, por lo que la tabla no presenta esos resultados como una
ejecución de Bruno.
