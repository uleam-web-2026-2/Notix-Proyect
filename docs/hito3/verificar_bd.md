# Verificar base de datos y permisos en Render

## 1. Tablas que deben existir

```sql
SELECT table_name
FROM information_schema.tables
WHERE table_schema = 'public'
ORDER BY table_name;
```

Tablas esperadas: `cuentas`, `columnas`, `comentarios`, `eventos_embudo`,
`migraciones`, `solicitudes_pago`, `tableros`, `tableros_compartidos`, `tareas`.

Si faltan `eventos_embudo` o `migraciones`, las migraciones SQL no se ejecutaron.

---

## 2. Permisos de notix_api

```sql
SELECT grantee, table_name, privilege_type
FROM information_schema.role_table_grants
WHERE grantee = 'notix_api'
ORDER BY table_name, privilege_type;
```

Los permisos funcionales esperados son:

| Tabla                  | Privilegios requeridos                  |
|------------------------|-----------------------------------------|
| cuentas                | SELECT, INSERT                          |
| usuarios               | SELECT, INSERT                          |
| tableros               | SELECT, INSERT, DELETE; UPDATE de titulo, descripcion y plan |
| columnas               | SELECT, INSERT, DELETE; UPDATE de nombre y orden |
| tableros_compartidos   | SELECT, INSERT, DELETE                  |
| tareas                 | SELECT, INSERT, DELETE; UPDATE de campos editables |
| comentarios            | SELECT, INSERT, DELETE                  |
| solicitudes_pago       | SELECT, INSERT, UPDATE, DELETE          |
| eventos_embudo         | SELECT, INSERT, UPDATE                  |
| cola.mensajes          | SELECT, INSERT, UPDATE                  |

`notix_api` no debe tener `CREATE` en `public`. Sus permisos se aplican en
`db/migrations/0003_minimum_privileges.sql` y
`db/migrations/0004_api_queue_privileges.sql`, con nombres de rol fijos. Las
secuencias de las tablas anteriores deben permitir `USAGE` y `SELECT`.

---

## 3. Correr migrate en Render

En **Render › notix-proyect › Shell**:

```bash
go run . migrate
```

Variables necesarias (ya están en el servicio; no pegar contraseñas aquí):

| Variable           | Descripción                        |
|--------------------|------------------------------------|
| `DB_HOST`          | Host de PostgreSQL                 |
| `DB_PORT`          | Puerto (5432)                      |
| `DB_USER`          | Usuario de migración o fallback de compatibilidad |
| `DB_PASSWORD`      | Contraseña de migración o fallback (en Render Secrets) |
| `DB_NAME`          | Nombre de la base                  |
| `API_DB_USER`      | `notix_api` (rol fijo)             |
| `API_DB_PASSWORD`  | Contraseña de `notix_api` (Render Secrets) |
| `MIGRATION_DB_USER` | Usuario dueño/migrador (opcional; si falta usa `DB_USER`) |
| `MIGRATION_DB_PASSWORD` | Contraseña de migración (opcional; si falta usa `DB_PASSWORD`) |

La API usa `API_DB_USER`/`API_DB_PASSWORD` cuando están definidos. Por
compatibilidad, si faltan usa `DB_USER`/`DB_PASSWORD` y registra una
advertencia: en ese caso no se garantiza mínimo privilegio. Configura el rol
restringido en el servicio de API antes del cierre.

El comando `go run . migrate` usa `MIGRATION_DB_USER`/`MIGRATION_DB_PASSWORD`
cuando están definidos; si no, usa `DB_USER`/`DB_PASSWORD`. Debe ejecutarse
como dueño/migrador, nunca como `notix_api`. La migración 0003 aplica los
permisos estáticos; no construye GRANTs con nombres recibidos en tiempo de
ejecución.

---

## 4. Verificar servicio de pagos

En **Render › (servicio de pagos) › Logs** o su URL `/salud`:

```bash
curl https://<pagos-url>.onrender.com/salud
```

Variables que debe tener el servicio de pagos:

| Variable         | Descripción                                    |
|------------------|------------------------------------------------|
| `DATABASE_URL`   | URL completa de la base (`pagos`)              |
| `COLA_URL`       | URL de la base principal donde vive `cola.mensajes` |
| `PAGOS_COLA_USER` | Usuario que lee la cola (pagos_cola)          |
| `CLAVE_COLA`     | Contraseña de pagos_cola                       |

Si el servicio de pagos no responde o no tiene `COLA_URL`, los mensajes
`cobro_pedido` quedan en la cola sin procesarse y el pago se queda pendiente.
