# Operate SmartSync

[Service overview](README.md) · [Build and smoke test](../BUILDING.md) · [Security](../SECURITY.md)

## Configure a private instance

Review [bootstrapConfig.yaml](../configs/bootstrapConfig.yaml). Environment overrides use uppercase keys with underscores. Both HTTP ports serve the same routes. Restrict both to authorized workloads and protect traffic in transit. Limit request sizes and concurrency at the trusted boundary.

| Setting | Default | Guidance |
| --- | --- | --- |
| `SERVER_PORT` and `SERVER_ALTERNATIVE_PORT` | `8081`, `8080` | Choose distinct ports in the range 1–65535. Use two high ports when low ports are unavailable. |
| `SERVER_TIMEOUT` | `15s` | Positive duration for request handling and reading headers. |
| `LOG_LEVEL` | `info` | Reserve debug logging for isolated labs. Protect logs as learning data. |
| `APPSEC_MODE` | `standalone` in the image | Set explicitly for the native binary. Omitting it there selects the Kafka and Redis configuration. |
| `SHARED_STORAGE_HOST` | Unset | Set to the private Shared Files host and port, such as `storage.example.invalid:8080`. Omit the scheme and path. The client constructs the HTTP API URL. |
| `FLOCK_ROOT` | `/tmp/cp/` | Provide a writable, private scratch directory. Reserve the `.smartsync-lock-` prefix for lock markers. |
| `FLOCK_TTL` | `5m` | Positive lock lifetime. Measure merge time and allow enough time to finish. |

The bundled reverse proxy setting is a placeholder. Configure the storage host before startup. Limit egress to Shared Files and required private DNS. This guide covers standalone mode. The Kafka and Redis path requires separate configuration and validation.

## Private Kubernetes deployment

Review the [manifest](../deploy/kubernetes.yaml) for a dedicated `inspection` namespace and ShieldWarden Helm release `edge` (chart `waf-hop`). Require an enforcing network plugin, restricted pod admission and trusted control of pod labels. Check for additive policies. Apply network restrictions before the workload. Only the ClusterIP Service exposes port 80, targeting 8081. The second listener on 8080 serves the same routes and stays outside the Service. Restrict configuration routes separately at the HTTP layer.

Use Linux amd64 nodes. A single replica uses Recreate to avoid competing writers. Allow downtime. Start with 100m CPU and 128 MiB requested, limited to one core and 512 MiB. Measure actual workload and adjust. The pod runs as UID/GID 10001 with no capabilities, a read-only root and runtime default seccomp.

Install Shared Files in the same namespace first. The merger can reach only its API and the labeled kube-dns pods on UDP/TCP 53. Validate DNS labels and Service translation with your network plugin. Node-local DNS needs a separately reviewed policy. Locks use a 64 MiB emptyDir.

For direct runs, update port mappings from container port 80 to 8081. Pre-create the configured writable directory with private permissions. Startup checks for a writable mount. Confirm allowed traffic and denied access from an unrelated pod before switching clients.

## Verify and monitor

1. From an authorized lab client, expect HTTP 200 on `/health/live` and `/health/ready` on each listener. A bind failure on either port stops startup.
2. Write a synthetic record through Shared Files, then retrieve it through `/learning/asset_data`. Verify two agents contribute to a test window and confirm the expected merged result before routing live learning traffic.
3. Monitor failed requests, latency, available storage and the age of the latest merged output. Readiness alone cannot confirm a successful learning cycle. Keep raw records and logs private.

## Upgrade and rollback

Back up the volume and verify a restore on separate storage. Save the previous executable or image, configuration and permissions. Drain new work, wait for in-flight writes and stop the old process with SIGTERM. Never run competing versions against the same volume.

On SIGTERM, the primary and alternate HTTP listeners stop accepting new
connections concurrently. Both drain within the same 15-second service
shutdown deadline. Check the exit status and logs for failures on either
listener. Allow time for endpoint withdrawal before sending SIGTERM.

Test on a restored copy first. If probes fail or stored output differs unexpectedly, stop the new instance, preserve its state, restore the previous version and repeat verification. Restore data only from a verified backup after checking for newer writes.
