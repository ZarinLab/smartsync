#!/usr/bin/env bash
# Run on a disposable Linux Docker host with direct access to its internal bridge.
set -euo pipefail
merger=${1:?supply the local merger image}
storage=ghcr.io/zarinlab/smartsync-shared-files@sha256:60542ca54d18b054a9091e60ef622f838dd055366bbc459404d665354aa54bf1
docker pull --platform linux/amd64 "$storage"
network=$(docker network create --internal "learning-$$")
files=
sync=
cleanup() {
    if [[ -n "$sync" ]]; then docker rm -f "$sync" >/dev/null; fi
    if [[ -n "$files" ]]; then docker rm -f "$files" >/dev/null; fi
    docker network rm "$network" >/dev/null
}
trap cleanup EXIT
flags=(--pull=never --network "$network" --cap-drop ALL --read-only --security-opt=no-new-privileges --cpus=1 --memory=512m)
files=$(docker run -d "${flags[@]}" --network-alias storage \
    --tmpfs /db:uid=10002,gid=10002,mode=0700,nosuid,nodev "$storage")
sync=$(docker run -d "${flags[@]}" -e SHARED_STORAGE_HOST=storage:8081 \
    --tmpfs /tmp/cp:uid=10001,gid=10001,mode=0700,nosuid,nodev "$merger")
for id in "$files" "$sync"; do
    for _ in {1..15}; do
        if docker exec "$id" wget -q -T 2 -O /dev/null http://127.0.0.1:8080/health/ready; then break; fi
        sleep 1
    done
    docker exec "$id" wget -q -T 2 -O /dev/null http://127.0.0.1:8081/health/live
done
address() {
    docker inspect --format '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$1"
}
python3 scripts/test_learning.py "$(address "$sync")" "$(address "$files")"
