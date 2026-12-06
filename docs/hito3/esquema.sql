-- Hito 3 · Esquema completo de Notix
-- La API crea las tablas con «go run . migrate» (AutoMigrate + migraciones
-- SQL de db/migrations/); pagos crea las suyas al arrancar.
-- Este archivo refleja el estado final de la base, con los GRANT del rol
-- de mínimo privilegio notix_api (solo sobre sus tablas) y de pagos_cola.

---------------------------------------------------------------- API (base: notix)
-- Tablas creadas por AutoMigrate: usuarios, cuentas, tableros, columnas,
-- tareas, tableros_compartidos, comentarios.

CREATE TABLE usuarios (
    id      bigserial    PRIMARY KEY,
    nombre  text         NOT NULL,
    correo  text         NOT NULL UNIQUE,
    clave   text         NOT NULL,
    creado  timestamptz  NOT NULL DEFAULT now()
);

CREATE TABLE cuentas (
    id               bigserial    PRIMARY KEY,
    usuario_id       bigint       NOT NULL UNIQUE REFERENCES usuarios(id),
    correo           text         NOT NULL UNIQUE,
    clave_hash       text         NOT NULL,
    rol              varchar(20)  NOT NULL CHECK (rol IN ('propietario', 'colaborador')),
    -- Hito 3 (migración 0001): origen y consentimiento de contacto.
    origen           varchar(40)  NOT NULL DEFAULT '',
    acepta_contacto  boolean      NOT NULL DEFAULT false
);

CREATE TABLE tableros (
    id          bigserial    PRIMARY KEY,
    titulo      text         NOT NULL,
    descripcion text         NOT NULL DEFAULT '',
    plan        varchar(10)  NOT NULL DEFAULT 'prueba' CHECK (plan IN ('prueba', 'pro')),
    creador_id  bigint       NOT NULL REFERENCES usuarios(id),
    creado      timestamptz  NOT NULL DEFAULT now()
);

CREATE TABLE columnas (
    id          bigserial  PRIMARY KEY,
    nombre      text       NOT NULL,
    orden       int        NOT NULL,
    tablero_id  bigint     NOT NULL REFERENCES tableros(id)
);

CREATE TABLE tareas (
    id           bigserial    PRIMARY KEY,
    titulo       text         NOT NULL,
    contenido    text,
    estado       varchar(20)  NOT NULL DEFAULT 'pendiente'  CHECK (estado IN ('pendiente', 'en_proceso', 'completado')),
    prioridad    varchar(10)  NOT NULL DEFAULT 'media'      CHECK (prioridad IN ('baja', 'media', 'alta')),
    fecha_limite timestamptz,
    columna_id   bigint       NOT NULL REFERENCES columnas(id),
    creador_id   bigint       NOT NULL REFERENCES usuarios(id),
    creado       timestamptz  NOT NULL DEFAULT now()
);

CREATE TABLE tableros_compartidos (
    id                bigserial    PRIMARY KEY,
    tablero_id        bigint       NOT NULL REFERENCES tableros(id),
    usuario_id        bigint       NOT NULL REFERENCES usuarios(id),
    rol_en_tablero    varchar(20)  NOT NULL DEFAULT 'colaborador' CHECK (rol_en_tablero IN ('propietario', 'colaborador')),
    estado_invitacion varchar(20)  NOT NULL DEFAULT 'pendiente'   CHECK (estado_invitacion IN ('pendiente', 'activo', 'revocado')),
    agregado          timestamptz  NOT NULL DEFAULT now(),
    UNIQUE (tablero_id, usuario_id)
);

CREATE TABLE comentarios (
    id        bigserial    PRIMARY KEY,
    texto     text         NOT NULL,
    tarea_id  bigint       NOT NULL REFERENCES tareas(id),
    autor_id  bigint       NOT NULL REFERENCES usuarios(id),
    creado    timestamptz  NOT NULL DEFAULT now()
);

CREATE TABLE solicitudes_pago (
    id            bigserial    PRIMARY KEY,
    tablero_id    bigint       NOT NULL REFERENCES tableros(id),
    clave         text         NOT NULL UNIQUE,  -- clave de idempotencia
    monto         bigint       NOT NULL,          -- centavos, antes del cupón
    cupon         text,
    estado        text,                           -- pendiente, aprobado, rechazado
    monto_cobrado bigint,
    motivo        text,
    creada_en     timestamptz
);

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

---------------------------------------------------------------- COLA (en la base notix, esquema propio)
CREATE SCHEMA IF NOT EXISTS cola;

CREATE TABLE cola.mensajes (
    id           bigserial    PRIMARY KEY,
    tema         text         NOT NULL,          -- cobro_pedido o cobro_resuelto
    cuerpo       jsonb        NOT NULL,
    creado_en    timestamptz  NOT NULL DEFAULT now(),
    procesado_en timestamptz                     -- NULL mientras esté pendiente
);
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
-- La API usa notix_api; pagos accede a la cola con pagos_cola.
-- Los roles se crean en docker/postgres/01-roles.sh y 02-pagos.sh.
--
-- CREATE ROLE notix_api   LOGIN PASSWORD '...';  -- rol de la API
-- CREATE ROLE pagos_cola  LOGIN PASSWORD '...';  -- rol del microservicio de pagos
--
-- Permisos de notix_api (SOLO sobre sus tablas en la base notix):
REVOKE ALL ON TABLE cuentas, usuarios, tableros, tableros_compartidos, columnas, tareas, comentarios, solicitudes_pago, eventos_embudo FROM PUBLIC, notix_api;
REVOKE ALL ON SEQUENCE cuentas_id_seq, usuarios_id_seq, tableros_id_seq, columnas_id_seq, tableros_compartidos_id_seq, comentarios_id_seq, tareas_id_seq, solicitudes_pago_id_seq, eventos_embudo_id_seq FROM PUBLIC, notix_api;
REVOKE CREATE ON SCHEMA public FROM notix_api;
GRANT USAGE ON SCHEMA public TO notix_api;
GRANT SELECT ON TABLE cuentas, usuarios, tableros, tableros_compartidos, columnas, tareas, comentarios, solicitudes_pago, eventos_embudo TO notix_api;
GRANT INSERT (usuario_id, correo, clave_hash, rol, origen, acepta_contacto) ON TABLE cuentas TO notix_api;
GRANT INSERT (nombre, correo, clave) ON TABLE usuarios TO notix_api;
GRANT INSERT, DELETE ON TABLE tableros TO notix_api;
GRANT UPDATE (titulo, descripcion, plan) ON TABLE tableros TO notix_api;
GRANT INSERT, DELETE ON TABLE columnas TO notix_api;
GRANT UPDATE (nombre, orden) ON TABLE columnas TO notix_api;
GRANT INSERT, DELETE ON TABLE tableros_compartidos TO notix_api;
GRANT INSERT, DELETE ON TABLE comentarios TO notix_api;
GRANT INSERT, DELETE ON TABLE tareas TO notix_api;
GRANT UPDATE (titulo, contenido, prioridad, fecha_limite, columna_id, estado) ON TABLE tareas TO notix_api;
GRANT INSERT, UPDATE, DELETE ON TABLE solicitudes_pago TO notix_api;
GRANT INSERT, UPDATE ON TABLE eventos_embudo TO notix_api;
GRANT USAGE, SELECT ON SEQUENCE cuentas_id_seq, usuarios_id_seq, tableros_id_seq, columnas_id_seq, tableros_compartidos_id_seq, comentarios_id_seq, tareas_id_seq, solicitudes_pago_id_seq, eventos_embudo_id_seq TO notix_api;
REVOKE ALL ON TABLE cola.mensajes FROM PUBLIC, notix_api, pagos_cola;
REVOKE ALL ON SEQUENCE cola.mensajes_id_seq FROM PUBLIC, notix_api, pagos_cola;
GRANT USAGE ON SCHEMA cola TO notix_api;
GRANT SELECT, INSERT, UPDATE ON TABLE cola.mensajes TO notix_api;
GRANT USAGE, SELECT ON SEQUENCE cola.mensajes_id_seq TO notix_api;
--
-- Permisos de pagos_cola (SOLO sobre la cola):
GRANT USAGE ON SCHEMA cola TO pagos_cola;
GRANT SELECT, INSERT, UPDATE ON TABLE cola.mensajes TO pagos_cola;
GRANT USAGE, SELECT ON SEQUENCE cola.mensajes_id_seq TO pagos_cola;
