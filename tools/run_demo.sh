#!/usr/bin/env bash
set -e
ROOT_DIR=$(pwd)
echo "Building Go services..."
# Build all Go services (they have simple main packages)
for d in services/*; do
  if [ -d "$d/cmd" ] || [ -f "$d/main.go" ] || [ -d "$d" ]; then
    if [ -f "$d/go.mod" ] || [ -d "$d/cmd" ]; then
      echo "Building $d"
      (cd "$d" && if [ -f go.mod ]; then go build -o /tmp/$(basename $d) ./... || true; fi)
    fi
  fi
done
echo "Starting docker-compose (may take ~30s on first run)..."
docker-compose up --build -d
echo "Waiting 6s for services to come up..."
sleep 6
echo "Starting simulator (background)..."
docker-compose run --rm -d simulator || true
echo "Running smoke integration test..."
./tests/integration/run_smoke.sh || true
echo "Dashboard: http://localhost:3000"
echo "API: http://localhost:8080"
