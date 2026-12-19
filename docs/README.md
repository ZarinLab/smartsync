# How SmartSync works

[Project](../README.md) · [Build](../BUILDING.md) · [Operations](operations.md)

SmartSync combines learning data from multiple open-appsec agents into a model for each asset. In standalone mode it reads and writes learning records through [SmartSync Shared Files](https://github.com/ZarinLab/smartsync-shared-files).

## Standalone workflow

`Agents → SmartSync → Shared Files → private volume`

1. An agent writes its records to Shared Files and sends a notification to SmartSync.
2. The [learning service](../internal/app/learning/operations.go) coordinates work by tenant, asset, learning type and time window. Standalone mode uses a local file lock to suppress duplicate work.
3. SmartSync reads records through the [storage client](../internal/pkg/db/s3/s3.go), merges observations and writes results for the agents to consume.

## HTTP interface

Send `X-Tenant-Id` on learning requests. Keep tenant and asset identifiers consistent with stored keys.

| Request | Meaning |
| --- | --- |
| `POST /api/sync` | Submit a JSON notification with `assetId`, `type` and `windowId`. A 200 response acknowledges asynchronous submission. Check the stored output for completion. |
| `GET /learning/asset_data` | Read matching learning records. Supply a JSON request body containing `assetId` and optional `type` and `windowId`. Some proxies discard GET bodies. |
| `/configuration` | Internal configuration routes. Block access from clients and agents. |

The [central data collector](../internal/app/learning/handlers/central_data_collector.go) retains the first occurrence of each value across agent batches. Repeated observations do not add duplicate sources. Run a single standalone merger per store. The local lock cannot coordinate multiple hosts.
