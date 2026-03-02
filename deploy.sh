#!/bin/bash
set -e

PROJECT=picoclaw
COMPOSE_BASE=docker/docker-compose.yml
COMPOSE_OVERRIDE=docker-compose.override.yml
COMPOSE="docker compose --project-directory . -p $PROJECT -f $COMPOSE_BASE -f $COMPOSE_OVERRIDE --profile gateway"

# ./deploy.sh         -- rebuild code + restart
# ./deploy.sh restart -- restart only (config/md changes)
if [ "$1" = "restart" ]; then
  echo "Restarting picoclaw (no rebuild)..."
  docker restart picoclaw-gateway
else
  echo "Stopping old container..."
  $COMPOSE down 2>/dev/null || true

  echo "Building and deploying picoclaw..."
  $COMPOSE up --build -d
fi

echo "Waiting for container to start..."
sleep 2

echo "Verifying..."
docker logs picoclaw-gateway --tail 5 2>&1

echo "Done."
