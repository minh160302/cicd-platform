#!/bin/sh
set -e

# Small delay to let system settle
sleep 1

# Start Docker daemon
dockerd \
    --host=unix:///var/run/docker.sock \
    --storage-driver=fuse-overlayfs \
    --default-cgroupns-mode=host \
    >/dev/null 2>&1 &

# Wait for Docker daemon with retries
echo "Waiting for Docker daemon..."
timeout=60
until docker info >/dev/null 2>&1; do
    timeout=$((timeout - 1))
    if [ $timeout -le 0 ]; then
        echo "ERROR: Docker daemon failed to start"
        exit 1
    fi
    sleep 0.5
done
echo "Docker daemon ready."

# Run your application
exec /worker "$@"