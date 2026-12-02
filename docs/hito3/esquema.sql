-- Hito 3 · Esquema de las tablas de Notix
-- La API crea las tablas con «go run . migrate» (AutoMigrate + migraciones
-- SQL de db/migrations/); pagos crea las suyas al arrancar.
-- Este archivo refleja el estado final de la base, incluidos los GRANT
-- del rol de mínimo privilegio notix_api.

---------------------------------------------------------------- API (base: notix)
-- Tablas creadas por AutoMigrate: usuarios, cuentas, tableros, columnas,
-- tareas, tableros_compartidos, comentarios, solicitudes_pago.
-- Hito 3 (migración 0001): origen y contacto en cuentas.
ALTER TABLE cuentas ADD COLUMN IF NOT EXISTS origen varchar(40) NOT NULL DEFAULT '';
ALTER TABLE cuentas ADD COLUMN IF NOT EXISTS acepta_contacto boolean NOT NULL DEFAULT false;

-- Hito 3 (migración 0002): el embudo. Una fila por usuario real; las
-- cuentas seed no tienen fila. llegada_en es la fecha real en la que el
-- cliente vio ?ref= por primera vez; operacion_en se llena una sola vez.
CREATE TABLE IF NOT EXISTS eventos_embudo (
    id             bigserial    PRIMARY KEY,
    usuario_id     bigint       NOT NULL UNIQUE REFERENCES usuarios(id),
    origen         text         NOT NULL DEFAULT ''
                   CHECK (origen ~ '^[a-z0-9_-]{0,40}$'),
    llegada_en     timestamptz  NOT NULL,
    registrado_en  timestamptz  NOT NULL DEFAULT now(),
    operacion_en   timestamptz,
    CHECK (llegada_en <= registrado_en)
);
CREATE INDEX IF NOT EXISTS eventos_embudo_origen_idx ON eventos_embudo (origen);

-- El registro de migraciones SQL aplicadas (una sola vez por archivo).
CREATE TABLE IF NOT EXISTS migraciones (
    nombre      text        PRIMARY KEY,
    aplicada_en timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE solicitudes_pago (
    id            bigserial    PRIMARY KEY,
    tablero_id    bigint       NOT NULL,
    clave         text         NOT NULL UNIQUE, -- clave de idempotencia que va en el mensaje
    monto         bigint       NOT NULL,        -- centavos, antes del cupón
    cupon         text,
    estado        text,                          -- pendiente, aprobado, rechazado
    monto_cobrado bigint,
    motivo        text,
    creada_en     timestamptz
);

---------------------------------------------------------------- COLA (en la base notix, esquema propio)
CREATE SCHEMA IF NOT EXISTS cola;

CREATE TABLE cola.mensajes (
    id           bigserial    PRIMARY KEY,
    tema         text         NOT NULL,          -- cobro_pedido o cobro_resuelto
    cuerpo       jsonb        NOT NULL,
    creado_en    timestamptz  NOT NULL DEFAULT now(),
    procesado_en timestamptz                     -- NULL mientras esté pendiente
);

-- Índice parcial para consumir mensajes pendientes eficientemente
CREATE INDEX mensajes_pendientes ON cola.mensajes (tema, id)
    WHERE procesado_en IS NULL;

---------------------------------------------------------------- PAGOS (base: pagos, base separada)
CREATE TABLE cupones (
    codigo    text    PRIMARY KEY,
    descuento int     NOT NULL CHECK (descuento BETWEEN 1 AND 100),
    activo    boolean NOT NULL DEFAULT true
);

INSERT INTO cupones (codigo, descuento) VALUES ('BIENVENIDA10', 10);

CREATE TABLE cobros (
    clave         text         PRIMARY KEY,       -- clave de idempotencia: un cobro por clave
    tablero_id    bigint       NOT NULL,
    monto         int          NOT NULL CHECK (monto > 0),
    cupon         text         NOT NULL DEFAULT '',
    monto_cobrado int          NOT NULL,
    tarjeta_final text         NOT NULL,          -- solo los cuatro últimos dígitos
    estado        text         NOT NULL CHECK (estado IN ('procesando', 'aprobado', 'rechazado')),
    motivo        text         NOT NULL DEFAULT '',
    creado_en     timestamptz  NOT NULL DEFAULT now()
);

---------------------------------------------------------------- ROLES (mínimo privilegio)
-- La API usa notix_api; pagos accede solo a la cola con pagos_cola.
-- Los roles se crean en docker/postgres/01-roles.sh y 02-pagos.sh.
--
-- CREATE ROLE notix_api   LOGIN PASSWORD '...';
-- CREATE ROLE pagos_cola  LOGIN PASSWORD '...';
--
-- Permisos de notix_api, SOLO sobre sus tablas:
GRANT USAGE ON SCHEMA public TO notix_api;
GRANT SELECT ON TABLE cuentas, usuarios, tableros, tableros_compartidos, columnas, tareas TO notix_api;
GRANT INSERT ON TABLE cuentas, usuarios TO notix_api;                       -- registro (POST /registro)
GRANT USAGE, SELECT ON SEQUENCE cuentas_id_seq, usuarios_id_seq TO notix_api;
GRANT SELECT, INSERT, UPDATE ON TABLE solicitudes_pago TO notix_api;
GRANT USAGE, SELECT ON SEQUENCE solicitudes_pago_id_seq TO notix_api;
GRANT UPDATE (plan) ON TABLE tableros TO notix_api;                          -- solo el plan, al aprobarse el pago
GRANT SELECT, INSERT, UPDATE ON TABLE eventos_embudo TO notix_api;          -- embudo
GRANT USAGE ON SEQUENCE eventos_embudo_id_seq TO notix_api;
-- La cola (esquema propio) la comparten la API y pagos:
-- GRANT USAGE ON SCHEMA cola TO notix_api, pagos_cola;
-- GRANT SELECT, INSERT, UPDATE ON cola.mensajes TO notix_api, pagos_cola;
-- GRANT USAGE ON SEQUENCE cola.mensajes_id_seq TO notix_api, pagos_cola;
