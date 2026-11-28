#!/usr/bin/env bash

set -euo pipefail

DOCKER_CONFIG=$(mktemp -d)
export DOCKER_CONFIG
trap 'rm -rf -- "$DOCKER_CONFIG"' EXIT
docker login ghcr.io -u "${1:?missing GHCR username}" --password-stdin

compose=(docker compose -p rfm-radio-web)
"${compose[@]}" -f compose.next.yaml pull
cp compose.yaml compose.previous.yaml
mv compose.next.yaml compose.yaml

if "${compose[@]}" up -d --no-build --wait --wait-timeout 60 &&
   curl -fsS --max-time 5 --retry 5 --retry-connrefused --retry-delay 1 http://127.0.0.1:17128/ -o /dev/null; then
    exit 0
fi

echo "Deploy failed; restoring previous Compose configuration." >&2
mv compose.previous.yaml compose.yaml
"${compose[@]}" up -d --no-build --pull never
exit 1
