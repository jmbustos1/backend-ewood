#!/usr/bin/env python3
"""Simulador de scooter para pruebas locales (reemplaza al de test-python-ewood).

Mantiene una conexión TCP persistente con el backend, igual que el firmware:
envía telemetría cada N segundos (con device_secret y el bloque "d") y
responde con ACK a los comandos (lock, unlock, gps_status, gps_recycle,
gps_cold, reboot).

    python3 e2e/sim_scooter.py --id 4 --port 18201 --secret e2e-device-secret

Opciones útiles: --no-ack (scooter que no responde), --no-fix (GPS sin fix),
--battery 104 (batería fuera de rango).
"""
import argparse
import json
import socket
import sys
import threading
import time


def main():
    p = argparse.ArgumentParser(description="Simulador de scooter Ewood (TCP persistente)")
    p.add_argument("--id", type=int, default=4)
    p.add_argument("--host", default="127.0.0.1")
    p.add_argument("--port", type=int, default=18201)
    p.add_argument("--secret", default="e2e-device-secret")
    p.add_argument("--lat", type=float, default=-36.797062)
    p.add_argument("--lng", type=float, default=-73.059963)
    p.add_argument("--battery", type=int, default=80)
    p.add_argument("--interval", type=float, default=2.0, help="segundos entre telemetrías")
    p.add_argument("--no-fix", action="store_true", help="GPS sin fix: envía 0,0")
    p.add_argument("--no-ack", action="store_true", help="no responde a los comandos")
    a = p.parse_args()

    state = {"lock": "locked", "sent": 0, "start": time.time()}
    sock = socket.create_connection((a.host, a.port), timeout=10)
    sock.settimeout(None)
    lock = threading.Lock()

    def send(obj):
        with lock:
            sock.sendall((json.dumps(obj) + "\n").encode())

    def telemetry():
        while True:
            fix = not a.no_fix
            msg = {
                "scooter_id": a.id, "device_secret": a.secret,
                "latitude": a.lat if fix else 0.0, "longitude": a.lng if fix else 0.0,
                "battery_level": a.battery, "speed_kmh": 0.0,
                "lock_state": state["lock"], "voltage": 39.1,
            }
            if state["sent"] % 5 == 0:
                msg["d"] = {"fw": "sim", "up": int(time.time() - state["start"]), "rr": 1, "st": 5, "ps": 4,
                            "ts": 1, "tr": 2, "hb": 0, "gv": 1 if fix else 0, "fa": 0 if fix else -1, "gr": 0, "bv": 1}
            try:
                send(msg)
            except OSError:
                return
            state["sent"] += 1
            time.sleep(a.interval)

    threading.Thread(target=telemetry, daemon=True).start()
    print(f"[sim {a.id}] conectado a {a.host}:{a.port}", flush=True)

    buf = b""
    while True:
        data = sock.recv(4096)
        if not data:
            print(f"[sim {a.id}] el backend cerró la conexión", flush=True)
            return 1
        buf += data
        while b"\n" in buf:
            line, buf = buf.split(b"\n", 1)
            try:
                cmd = json.loads(line)
            except ValueError:
                continue
            name = cmd.get("command")
            if not name:
                continue
            print(f"[sim {a.id}] comando: {name} (message_id {cmd.get('message_id')})", flush=True)
            if a.no_ack:
                continue
            ack = {"type": "ack", "status": "ok", "command": name,
                   "message_id": cmd.get("message_id"), "request_id": cmd.get("request_id")}
            if name == "unlock":
                state["lock"] = "unlocked"
            elif name == "lock":
                state["lock"] = "locked"
            elif name == "gps_status":
                ack["result"] = {"on": 1, "mode": 1, "fix": -1 if a.no_fix else 3, "sv": [8, 4, 2],
                                 "fa": -1 if a.no_fix else 1, "gr": 0, "busy": 0}
            elif name in ("gps_recycle", "gps_cold"):
                ack["result"] = {"queued": True}
            elif name != "reboot":
                ack["status"] = "error"
                ack["result"] = {"error": "unknown_command"}
            send(ack)


if __name__ == "__main__":
    try:
        sys.exit(main())
    except KeyboardInterrupt:
        pass
