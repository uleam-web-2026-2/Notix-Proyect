#!/bin/sh
# Hito 3. Corre una sola vez, con el volumen vacío (junto a 01-roles.sh).
# Crea el rol pagos_cola (con el que el microservicio pagos accede a la cola)
# y la base pagos. Los permisos sobre cola.mensajes los da el comando migrate.
set -eu

: "${CLAVE_COLA:?CLAVE_COLA es obligatorio}"

psql --set=ON_ERROR_STOP=1 \
  --username "$POSTGRES_USER" \
  --dbname "$POSTGRES_DB" \
  --set=cola_password="$CLAVE_COLA" <<'SQL'
CREATE ROLE pagos_cola LOGIN PASSWORD :'cola_password';
CREATE DATABASE pagos;
SQL
