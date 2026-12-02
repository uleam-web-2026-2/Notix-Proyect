-- 0001 · Hito 3: origen de la llegada y consentimiento de contacto en cuentas.
-- Las cuentas ya creadas (incluidas las seed) quedan con origen vacío y sin
-- contacto. Idempotente: se puede correr sobre una base ya migrada.
--
-- Nota: el modelo GORM de Cuenta también declara estas dos columnas, así que
-- AutoMigrate las crea en las bases nuevas. El archivo se conserva porque es
-- el registro auditable del cambio en las bases que ya existían (la tabla
-- migraciones anota que corrió) y porque aquí viven los permisos de columna.
-- Desde 0001 en adelante, cada cambio de esquema lleva su archivo SQL; el
-- campo del modelo se agrega solo si hace falta escribirlo.

ALTER TABLE cuentas ADD COLUMN IF NOT EXISTS origen varchar(40) NOT NULL DEFAULT '';
ALTER TABLE cuentas ADD COLUMN IF NOT EXISTS acepta_contacto boolean NOT NULL DEFAULT false;

-- Permisos de columna para el rol de la API, con el mismo patrón de las
-- demás tablas: solo lo que el registro necesita escribir y leer. El nombre
-- del rol lo sustituye el ejecutor ({{ROL_API}} → rol real de la API).
GRANT SELECT (id, usuario_id, correo, rol, origen, acepta_contacto) ON TABLE cuentas TO {{ROL_API}};
GRANT INSERT (usuario_id, correo, clave_hash, rol, origen, acepta_contacto) ON TABLE cuentas TO {{ROL_API}};
GRANT INSERT (nombre, correo, clave) ON TABLE usuarios TO {{ROL_API}};
