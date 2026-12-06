-- 0004: garantiza los permisos de cola requeridos por el proceso API.
-- Corrige instalaciones donde 0003 ya se aplicó antes de ordenar sus GRANT.

GRANT USAGE ON SCHEMA cola TO notix_api;
GRANT SELECT, INSERT, UPDATE ON TABLE cola.mensajes TO notix_api;
GRANT USAGE, SELECT ON SEQUENCE cola.mensajes_id_seq TO notix_api;
