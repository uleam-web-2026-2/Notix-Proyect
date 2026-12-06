-- 0005: repara un permiso que rompió el registro en producción. La
-- migración 0003 concedió INSERT por columnas sobre usuarios y dejó fuera
-- «creado», la columna que GORM escribe en cada INSERT (autoCreateTime).
-- Resultado: permission denied y 500 en POST /registro desde que 0003 se
-- aplicó. Se concede la columna que faltaba; el resto de la lista no cambia.

GRANT INSERT (creado) ON TABLE usuarios TO {{ROL_API}};

-- Lo mismo, completo, por si una instalación nueva prefiere la lista entera
-- en un solo GRANT (idempotente: repetir un GRANT no cambia nada).
GRANT INSERT (nombre, correo, clave, creado) ON TABLE usuarios TO {{ROL_API}};
