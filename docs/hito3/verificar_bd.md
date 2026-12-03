# Verificar estado de la base de datos en Render

## Consulta: tablas existentes en el esquema público

```sql
SELECT table_name
FROM information_schema.tables
WHERE table_schema = 'public'
ORDER BY table_name;
```

Ejecutar en Render > notix-proyect > **Shell** (o con un cliente PostgreSQL
apuntando a la base publicada con las credenciales del servicio).

Tablas esperadas (según `db/schema.sql`):

- `cuentas`
- `tableros`
- `tableros_compartidos`
- `columnas`
- `tareas`
- `comentarios`
- `solicitudes_pago`
- `eventos_embudo`
- `migraciones`

Si faltan `eventos_embudo` o `migraciones`, las migraciones no se ejecutaron.

---

## Correr las migraciones en Render

Desde la consola del servicio (**Render > notix-proyect > Shell**):

```powershell
# En Render > notix-proyect > Shell:
go run . migrate
```

Variables de entorno necesarias (ya configuradas en el servicio de Render;
no incluir contraseñas aquí):

| Variable      | Descripción                    |
|---------------|-------------------------------|
| `DB_HOST`     | Host de la base PostgreSQL     |
| `DB_PORT`     | Puerto (5432 por defecto)      |
| `DB_USER`     | Usuario de la base             |
| `DB_PASSWORD` | Contraseña (en Render Secrets) |
| `DB_NAME`     | Nombre de la base              |

---

## Permisos que necesita `notix_api` sobre tablas nuevas

Si se crea el usuario `notix_api` con permisos mínimos, ejecutar tras cada
migración que agregue tablas:

```sql
-- Reemplazar <tabla_nueva> por el nombre real.
GRANT SELECT, INSERT, UPDATE, DELETE ON <tabla_nueva> TO notix_api;

-- Para secuencias (IDs autogenerados):
GRANT USAGE, SELECT ON SEQUENCE <tabla_nueva>_id_seq TO notix_api;
```

Ejemplo para las tablas actuales:

```sql
GRANT SELECT, INSERT, UPDATE, DELETE
  ON cuentas, tableros, tableros_compartidos, columnas,
     tareas, comentarios, solicitudes_pago, eventos_embudo, migraciones
  TO notix_api;

GRANT USAGE, SELECT
  ON ALL SEQUENCES IN SCHEMA public
  TO notix_api;
```
