-- 0003: fija y acota los permisos de los roles de ejecución.
-- Los roles se crean antes de ejecutar migrate.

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

GRANT USAGE ON SCHEMA cola TO pagos_cola;
GRANT SELECT, INSERT, UPDATE ON TABLE cola.mensajes TO pagos_cola;
GRANT USAGE, SELECT ON SEQUENCE cola.mensajes_id_seq TO pagos_cola;
