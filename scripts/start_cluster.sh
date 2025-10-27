#!/bin/bash

# start_cluster.sh - Bootstraps a 3-node RAFT cluster using Docker Compose

echo "[Cluster Init] Starting RAFT cluster using docker-compose..."

docker-compose -f docker/docker-compose.yml up --build -d

if [ $? -eq 0 ]; then
  echo "[Cluster Init] Cluster started successfully."
else
  echo "[Cluster Init] Failed to start cluster."
  exit 1
fi

# Show logs
echo "[Cluster Init] To follow logs: docker-compose -f docker/docker-compose.yml logs -f"
