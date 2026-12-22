#!/usr/bin/env bash
# Entorno E2E local: Postgres + backend + scooter simulado, todo en esta máquina.
# No toca producción ni usa credenciales reales.
#
#   e2e/run_local.sh test    # levanta todo, corre el flujo completo y lo baja
#   e2e/run_local.sh up      # levanta y deja corriendo (para probar la app)
#   e2e/run_local.sh down    # baja todo
#   e2e/run_local.sh logs    # últimos logs del backend y del simulador
set -euo pipefail
cd "$(dirname "$0")/.."
source e2e/env.sh
RUN=e2e/.run; mkdir -p "$RUN"
DB=ewood-e2e-db

down() {
  for f in sim server; do
    if [ -f "$RUN/$f.pid" ]; then kill "$(cat "$RUN/$f.pid")" 2>/dev/null || true; rm -f "$RUN/$f.pid"; fi
  done
  docker rm -f "$DB" >/dev/null 2>&1 || true
}

up() {
  down
  echo "== Postgres local (puerto $POSTGRES_PORT)"
  docker run -d --name "$DB" -e POSTGRES_USER="$POSTGRES_USER" -e POSTGRES_PASSWORD="$POSTGRES_PASSWORD" \
    -e POSTGRES_DB="$POSTGRES_DB" -p "127.0.0.1:$POSTGRES_PORT:5432" postgres:16-alpine >/dev/null
  for _ in $(seq 1 40); do docker exec "$DB" pg_isready -U "$POSTGRES_USER" -d "$POSTGRES_DB" >/dev/null 2>&1 && break; sleep 1; done
  sleep 1
  echo "== Migraciones"
  go run ./cmd/migrate -command=up -path=./migrations 2>&1 | tail -2
  echo "== Backend (HTTP $PORT, TCP :$TCP_PORT)"
  go build -o "$RUN/server" ./cmd/server
  "$RUN/server" >"$RUN/server.log" 2>&1 & echo $! >"$RUN/server.pid"
  for _ in $(seq 1 40); do curl -sf "$E2E_API/check" >/dev/null 2>&1 && break; sleep 0.5; done
  curl -sf "$E2E_API/check" >/dev/null || { echo "el backend no levantó:"; tail -20 "$RUN/server.log"; exit 1; }
  echo "== Datos de prueba: scooters 4 y 5"
  docker exec "$DB" psql -q -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
    "INSERT INTO scooters (id, code, model, status, battery_level) VALUES (4,'EWOOD-004','WoodRide Pro 2.0','available',80),(5,'EWOOD-005','WoodRide Pro 2.0','available',80) ON CONFLICT DO NOTHING;"
  echo "== Scooter simulado (id 4)"
  python3 e2e/sim_scooter.py --id 4 --port "$TCP_PORT" --secret "$DEVICE_SECRET" >"$RUN/sim.log" 2>&1 & echo $! >"$RUN/sim.pid"
  sleep 3
  echo "Listo: API en $E2E_API (desde otro equipo de la red: http://<IP-de-esta-máquina>:18200)"
}

case "${1:-}" in
  up)   up ;;
  down) down; echo "Entorno local abajo" ;;
  logs) tail -n 25 "$RUN/server.log" "$RUN/sim.log" 2>/dev/null ;;
  test) up; code=0; python3 e2e/flow.py || code=$?; [ "$code" = 0 ] || { echo "--- backend"; grep -vE "Actualización procesada" "$RUN/server.log" | tail -25; }; down; exit "$code" ;;
  *) sed -n '2,9p' "$0"; exit 1 ;;
esac
