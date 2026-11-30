-- Hito 3 · Esquema de las tablas de pagos · Notix
-- La API las crea con «go run . migrar»; pagos las crea al arrancar.

---------------------------------------------------------------- API (base: notix)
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
-- GRANT SELECT, INSERT, UPDATE ON solicitudes_pago TO notix_api;
-- GRANT USAGE ON SEQUENCE solicitudes_pago_id_seq TO notix_api;
-- GRANT USAGE ON SCHEMA cola TO notix_api, pagos_cola;
-- GRANT SELECT, INSERT, UPDATE ON cola.mensajes TO notix_api, pagos_cola;
-- GRANT USAGE ON SEQUENCE cola.mensajes_id_seq TO notix_api, pagos_cola;
