#!/bin/sh
# Reproducible demo: pulls busybox, serves a page via PRoot, checks it, stops.
# Needs: proot, internet to the Docker Hub registry, curl.
set -e
W="${TMPDIR:-/tmp}/tme-demo"; mkdir -p "$W"
cat > "$W/c.yml" <<'YML'
services:
  web:
    image: busybox:1.36
    restart: on-failure
    volumes: ["www:/www"]
    command: ["sh","-c","echo hello-termux > /www/index.html; exec httpd -f -p 8080 -h /www"]
YML
termux-compose check -f "$W/c.yml"
termux-compose up -f "$W/c.yml" -p demo --data "$W/data" > "$W/up.log" 2>&1 &
sleep 20
curl -fsS http://127.0.0.1:8080/ && echo "DEMO: PASSOU" || echo "DEMO: FALHOU (veja $W/up.log)"
termux-compose ps -p demo --data "$W/data" || true
termux-compose down -p demo --data "$W/data"
