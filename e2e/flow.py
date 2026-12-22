#!/usr/bin/env python3
"""Flujo E2E contra el entorno local (lo llama run_local.sh test).

Registro → saldo → arriendo por código → fin de viaje → pregunta de
reutilización → triage → comando admin. Sale con código 1 si algo falla.
"""
import json
import os
import subprocess
import sys
import time
import urllib.error
import urllib.request

API = os.environ["E2E_API"]
ADMIN = {"X-Admin-Key": os.environ["ADMIN_COMMAND_KEY"]}
fails = 0


def call(method, path, body=None, tok=None, headers=None):
    req = urllib.request.Request(API + path, data=json.dumps(body).encode() if body is not None else None, method=method)
    req.add_header("Content-Type", "application/json")
    if tok:
        req.add_header("Authorization", "Bearer " + tok)
    for k, v in (headers or {}).items():
        req.add_header(k, v)
    try:
        with urllib.request.urlopen(req, timeout=45) as r:
            code, text = r.status, r.read().decode()
    except urllib.error.HTTPError as e:
        code, text = e.code, e.read().decode()
    try:
        return code, json.loads(text)
    except ValueError:
        return code, text.strip()


def check(label, ok, detail=""):
    global fails
    fails += 0 if ok else 1
    print(f"  {'OK  ' if ok else 'FALLA'} {label}" + (f" — {detail}" if detail and not ok else ""))


def psql(sql):
    subprocess.run(["docker", "exec", "ewood-e2e-db", "psql", "-q", "-U", os.environ["POSTGRES_USER"],
                    "-d", os.environ["POSTGRES_DB"], "-c", sql], check=True, capture_output=True)


def user(n):
    email = f"e2e{n}-{int(time.time())}@example.com"
    c, b = call("POST", "/auth/register", {"name": f"E2E {n}", "email": email, "password": "e2e-password-123"})
    assert c == 201, (c, b)
    return b["access_token"], b["user"]["id"]


print("== Configuración")
c, cfg = call("GET", "/api/config")
check("config con tarifa, saldo mínimo y WhatsApp", c == 200 and cfg["pricing"]["price_per_minute_clp"] == 120
      and cfg["wallet"]["min_balance_to_rent_clp"] == 1000 and cfg["support"]["whatsapp"] == "56900000000", str(cfg))

print("== Saldo mínimo y código del scooter")
tok, uid = user(1)
c, b = call("POST", "/api/trips", {"scooter_id": 4, "scooter_code": "4"}, tok)
check("sin saldo no arrienda (402)", c == 402 and b.get("reason") == "insufficient_balance", f"{c} {b}")
psql(f"INSERT INTO wallets (user_id,balance,created_at,updated_at) VALUES ({uid},20000,now(),now()) ON CONFLICT (user_id) DO UPDATE SET balance=20000;")
c, b = call("GET", "/api/scooters/code/004", tok=tok)
check("buscar scooter por código", c == 200 and b.get("code") == "EWOOD-004", f"{c} {b}")
c, b = call("POST", "/api/trips", {"scooter_id": 4}, tok)
check("sin código no arrienda (400)", c == 400 and b.get("error") == "scooter_code_required", f"{c} {b}")
c, b = call("POST", "/api/trips", {"scooter_id": 4, "scooter_code": "5"}, tok)
check("código equivocado no arrienda (400)", c == 400 and b.get("error") == "invalid_scooter_code", f"{c} {b}")
c, b = call("POST", "/api/trips", {"scooter_id": 5, "scooter_code": "5"}, tok)
check("scooter sin conexión (503)", c == 503 and b.get("error") == "scooter_not_connected", f"{c} {b}")

print("== Viaje completo con el scooter simulado")
c, b = call("POST", "/api/trips", {"scooter_id": 4, "scooter_code": "4"}, tok)
check("arriendo con código correcto (201, unlock con ACK)", c == 201, f"{c} {b}")
trip = b["trip"]["id"] if c == 201 else 0
c, b = call("PATCH", f"/api/trips/{trip}/reuse-intent", {"intent": "tomorrow"}, tok)
check("no se puede responder con el viaje activo (409)", c == 409, f"{c} {b}")
time.sleep(2)
c, b = call("PATCH", f"/api/trips/{trip}/end", {"lat": -36.797, "lng": -73.06}, tok)
check("fin de viaje (lock con ACK, cobro de 1 minuto = $143)", c == 200 and b.get("lock_sent") is True and b.get("total") == 143, f"{c} {b}")

print("== Pregunta de reutilización y triage")
c, t = call("GET", "/api/admin/triage?state=all", headers=ADMIN)
row = next((x for x in t.get("scooters", []) if x["scooter_id"] == 4), {}) if c == 200 else {}
check("tras el viaje queda sin respuesta", row.get("state") == "no_answer", f"{c} {t}")
tok2, _ = user(2)
c, b = call("PATCH", f"/api/trips/{trip}/reuse-intent", {"intent": "tomorrow"}, tok2)
check("otro usuario no puede responder (403)", c == 403, f"{c} {b}")
c, b = call("PATCH", f"/api/trips/{trip}/reuse-intent", {"intent": "tomorrow"}, tok)
check("responde «lo devolveré mañana»", c == 200 and b.get("reuse_intent") == "tomorrow", f"{c} {b}")
c, t = call("GET", "/api/admin/triage?state=on_time", headers=ADMIN)
row = next((x for x in t.get("scooters", []) if x["scooter_id"] == 4), {}) if c == 200 else {}
check("triage: en plazo, ~24 h restantes", row.get("state") == "on_time" and 1430 <= row.get("minutes_left", 0) <= 1440, f"{c} {t}")
c, b = call("PATCH", f"/api/trips/{trip}/reuse-intent", {"intent": "no_pickup"}, tok)
c, t = call("GET", "/api/admin/triage", headers=ADMIN)
check("cambia a «pueden retirarlo» y aparece en la lista de acción", c == 200 and [x["state"] for x in t["scooters"]] == ["pickup"], f"{c} {t}")
c, t = call("GET", "/api/admin/triage")
check("triage sin clave de admin (401)", c == 401, f"{c} {t}")
c, b = call("POST", "/api/trips", {"scooter_id": 4, "scooter_code": "4"}, tok)
trip2 = b["trip"]["id"] if c == 201 else 0
c, t = call("GET", "/api/admin/triage?state=all", headers=ADMIN)
check("un scooter en uso sale del triage", c == 200 and t["count"] == 0, f"{c} {t}")
time.sleep(1)
call("PATCH", f"/api/trips/{trip2}/end", {"lat": -36.797, "lng": -73.06}, tok)

print("== Comandos de emergencia")
c, b = call("POST", "/api/admin/scooters/4/command", {"command": "gps_status"}, headers=ADMIN)
check("gps_status devuelve el resultado del scooter", c == 200 and b.get("result", {}).get("sv") == [8, 4, 2], f"{c} {b}")
c, b = call("POST", "/api/admin/scooters/4/command", {"command": "lock"}, headers=ADMIN)
check("lock por comando admin", c == 200 and b.get("ack") is True, f"{c} {b}")

print(f"\n{'TODO OK' if not fails else f'{fails} FALLAS'}")
sys.exit(1 if fails else 0)
