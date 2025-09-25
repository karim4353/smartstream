#!/usr/bin/env bash
# Simple loop-based load if vegeta not available
RPS=${1:-100}
DURATION=${2:-60}
END=$((SECONDS + DURATION))
echo "Sending approx $RPS RPS for $DURATION seconds..."
while [ $SECONDS -lt $END ]; do
  for i in $(seq 1 $RPS); do
    curl -s -X POST http://localhost:8081/ingest -H "Content-Type: application/json" -d '{"device_id":"dev'"$i"'", "value": '"$RANDOM"', "ts":'"$(date +%s)"'}' >/dev/null &
  done
  sleep 1
done
echo "Done."
