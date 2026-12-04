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

## 2. Permisos de notix_api (consulta de solo lectura)

```sql
SELECT grantee, table_name, privilege_type
FROM information_schema.role_table_grants
WHERE grantee = 'notix_api'
ORDER BY table_name, privilege_type;
```

Cada tabla debe tener al menos los privilegios de esta lista:

| Tabla                  | Privilegios requeridos                  |
|------------------------|-----------------------------------------|
| cuentas                | SELECT, INSERT                          |
| usuarios               | SELECT, INSERT                          |
| tableros               | SELECT, INSERT, UPDATE, DELETE          |
| columnas               | SELECT, INSERT, UPDATE, DELETE          |
| tableros_compartidos   | SELECT, INSERT, DELETE                  |
| tareas                 | SELECT, INSERT, UPDATE, DELETE          |
| comentarios            | SELECT, INSERT, DELETE                  |
| solicitudes_pago       | SELECT, INSERT, UPDATE                  |
| eventos_embudo         | SELECT, INSERT, UPDATE                  |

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
| `DB_USER`          | Usuario dueño (el que crea tablas) |
| `DB_PASSWORD`      | Contraseña (en Render Secrets)     |
| `DB_NAME`          | Nombre de la base                  |
| `API_DB_USER`      | notix_api (recibe los GRANTs)      |
| `PAGOS_COLA_USER`  | pagos_cola (recibe GRANTs de cola) |

`migrate` aplica `GrantAPIPrivileges` de forma idempotente — se puede correr
varias veces sin problema.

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
