#!/usr/bin/env bash
# Usage: ./tools/load_test.sh --rps 100 --duration 60
RPS=100; DURATION=60
while [[ $# -gt 0 ]]; do
  case $1 in
    --rps) RPS="$2"; shift 2;;
    --duration) DURATION="$2"; shift 2;;
    *) shift;;
  esac
done
echo "Using RPS=$RPS DURATION=$DURATION"
./tests/load/run_load.sh $RPS $DURATION
