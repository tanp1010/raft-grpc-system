#!/bin/bash

# inject_fault.sh - CLI to inject random faults into RAFT node containers
# Usage: ./inject_fault.sh node1

NODE=$1
if [ -z "$NODE" ]; then
  echo "Usage: $0 <container_name>"
  exit 1
fi

echo "[Fault Injector] Injecting random fault into $NODE..."

CHOICE=$((RANDOM % 3))

if [ "$CHOICE" -eq 0 ]; then
  echo "[Action] Killing container $NODE"
  docker kill "$NODE"
elif [ "$CHOICE" -eq 1 ]; then
  echo "[Action] Partitioning container $NODE from network"
  docker network disconnect raft_net "$NODE"
elif [ "$CHOICE" -eq 2 ]; then
  echo "[Action] Adding 300ms network delay to $NODE"
  docker exec "$NODE" tc qdisc add dev eth0 root netem delay 300ms
fi

echo "[Fault Injector] Done."
