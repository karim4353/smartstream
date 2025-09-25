#!/usr/bin/env bash
set -e
echo "Waiting for services..."
sleep 6
echo "Smoke test: ingest one event and query API"
curl -s -X POST http://localhost:8081/ingest -H "Content-Type: application/json" -d '{"device_id":"dev1","value":42,"ts":'"$(date +%s)"'}'
sleep 2
curl -s http://localhost:8080/api/metrics | jq || true
echo "Smoke test done."
