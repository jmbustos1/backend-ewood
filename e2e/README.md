# Entorno E2E local

Levanta en esta máquina todo lo necesario para probar un flujo completo sin tocar producción: Postgres, el backend y un scooter simulado. Los valores de `env.sh` son de mentira y solo sirven aquí.

```bash
cd backend-ewood
e2e/run_local.sh test    # levanta todo, corre el flujo completo y lo baja (~30 s)
e2e/run_local.sh up      # levanta y deja corriendo, para probar la app
e2e/run_local.sh logs    # últimos logs del backend y del simulador
e2e/run_local.sh down    # baja todo
```

Requiere Docker, Go y Python 3. Usa los puertos 18200 (HTTP), 18201 (TCP de scooters) y 55433 (Postgres), distintos de los de `docker-compose-local.yml`.

## Qué hay

| Archivo | Para qué |
|---|---|
| `run_local.sh` | Base limpia con todas las migraciones, backend de la rama actual, scooters 4 y 5 creados, simulador conectado como scooter 4 |
| `sim_scooter.py` | Scooter simulado: conexión TCP persistente, telemetría con `device_secret` y bloque `d`, ACK a los comandos |
| `flow.py` | El flujo que corre `test`: saldo mínimo, arriendo por código, viaje completo, pregunta de reutilización, triage y comandos admin |
| `env.sh` | Variables del entorno local |

El scooter 5 existe pero nadie lo simula: sirve para probar el error de scooter sin conexión.

## Simular fallas

Con el entorno arriba (`up`), se puede reemplazar el simulador por uno con otro comportamiento:

```bash
kill "$(cat e2e/.run/sim.pid)"
python3 e2e/sim_scooter.py --id 4 --no-ack        # no responde: el arriendo falla a los 25 s
python3 e2e/sim_scooter.py --id 4 --no-fix        # GPS sin fix (0,0)
python3 e2e/sim_scooter.py --id 4 --battery 104   # batería fuera de rango
```

## Probar la app contra este entorno

1. `e2e/run_local.sh up`
2. Ver la IP de esta máquina en la red local (`hostname -I`).
3. En `ewood-mobile`, levantar la app en modo desarrollo apuntando a esa IP: `EXPO_PUBLIC_API_URL=http://<IP>:18200 npx expo start` (el teléfono debe estar en la misma red WiFi y usar un build de desarrollo, porque `http` sin TLS no está permitido en el build de producción).
4. Registrarse en la app y cargar saldo a ese usuario:
   `docker exec ewood-e2e-db psql -U e2e -d ewood_e2e -c "UPDATE wallets SET balance = 20000;"`
5. Arrendar el scooter 4 con el código `4`.

## Antes de subir un cambio

Correr `e2e/run_local.sh test` y `go test ./...`. Al agregar una función nueva, sumar sus pasos a `flow.py`.
