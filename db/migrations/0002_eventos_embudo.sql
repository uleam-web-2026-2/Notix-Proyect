-- 0002 · Hito 3: la tabla de eventos del embudo. Una fila por usuario real
-- (las cuentas seed no entran). llegada_en es la fecha real en la que el
-- cliente vio por primera vez ?ref=, enviada en POST /registro; nunca se
-- copia de registrado_en. operacion_en se llena una sola vez, cuando el
-- pago se aprobó con el cupón aplicado.

CREATE TABLE IF NOT EXISTS eventos_embudo (
  id            bigserial PRIMARY KEY,
  usuario_id    bigint NOT NULL UNIQUE REFERENCES usuarios(id),
  origen        text NOT NULL DEFAULT ''
                CHECK (origen ~ '^[a-z0-9_-]{0,40}$'),
  llegada_en    timestamptz NOT NULL,
  registrado_en timestamptz NOT NULL DEFAULT now(),
  operacion_en  timestamptz,
  CHECK (llegada_en <= registrado_en)
);
CREATE INDEX IF NOT EXISTS eventos_embudo_origen_idx ON eventos_embudo (origen);

GRANT SELECT, INSERT, UPDATE ON eventos_embudo TO {{ROL_API}};
GRANT USAGE ON SEQUENCE eventos_embudo_id_seq TO {{ROL_API}};
