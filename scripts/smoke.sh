#!/bin/sh
# Exercise a locally built image with no uplink and no published ports.
set -eu
image=${1:?supply the local image tag}
id=$(docker run -d --pull=never --network none --read-only --cap-drop ALL --security-opt no-new-privileges \
    --tmpfs /tmp/cp:rw,nosuid,nodev,uid=10001,gid=10001,mode=0700 \
    -e SHARED_STORAGE_HOST=127.0.0.1:18080 \
    "$image")
trap 'docker rm -f "$id" >/dev/null' EXIT
test "$(docker exec "$id" id -u)" = 10001
test "$(docker exec "$id" id -g)" = 10001
docker exec "$id" grep -Eq '^CapBnd:[[:space:]]+0+$' /proc/1/status
docker exec "$id" grep -Eq '^NoNewPrivs:[[:space:]]+1$' /proc/1/status
probe() {
    docker exec "$id" wget -q -T 2 -O /dev/null "http://127.0.0.1:$1/health/$2"
}
attempt=0
until probe 8081 live && probe 8081 ready && probe 8080 live && probe 8080 ready; do
    attempt=$((attempt + 1))
    if [ "$attempt" -ge 15 ]; then
        docker logs --tail 12 "$id" >&2
        exit 1
    fi
    sleep 1
done
docker stop -t 20 "$id" >/dev/null
test "$(docker inspect --format '{{.State.ExitCode}}' "$id")" = 0
echo 'Both listeners passed and SIGTERM completed cleanly.'
