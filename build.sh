#!/bin/bash
set -e

IMAGE_NAME="forum"
CONTAINER_NAME="forum"
PORT=8080

echo "==> Building Docker image: $IMAGE_NAME"
docker image build -t $IMAGE_NAME .

echo ""
echo "==> Stopping existing container (if any)"
docker rm -f $CONTAINER_NAME 2>/dev/null || true

echo ""
echo "==> Starting container: $CONTAINER_NAME"
docker container run -d \
  --name $CONTAINER_NAME \
  -p $PORT:8080 \
  $IMAGE_NAME

echo ""
echo "==> Running containers:"
docker ps -a --filter "name=$CONTAINER_NAME"

echo ""
echo "Forum is running at http://localhost:$PORT"