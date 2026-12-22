# Entorno LOCAL de pruebas. Valores de mentira: nada de esto es de producción.
export ENV=development
export PORT=:18200
export TCP_PORT=18201
export POSTGRES_HOST=127.0.0.1
export POSTGRES_PORT=55433
export POSTGRES_USER=e2e
export POSTGRES_PASSWORD=e2e-local-password
export POSTGRES_DB=ewood_e2e
export POSTGRES_SSLMODE=disable
export JWT_SECRET=e2e-jwt-secret-only-for-local-tests
export DEVICE_SECRET=e2e-device-secret
export ADMIN_COMMAND_KEY=e2e-admin-key-only-for-local-tests-0000
export PRICE_PER_MINUTE=120
export MIN_BALANCE_TO_RENT=1000
export SUPPORT_WHATSAPP="+56 9 0000 0000"
export E2E_API=http://127.0.0.1:18200
