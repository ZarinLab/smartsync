# SmartSync

SmartSync combines learning data from multiple open-appsec agents into a model for each asset. In standalone mode it reads and writes learning records through [SmartSync Shared Files](https://github.com/ZarinLab/smartsync-shared-files).

[Shieldwarden WAF](https://github.com/ZarinLab/shieldwarden) runs offline by default. To share learning across replicas without cloud registration, enable the [private learning platform](https://github.com/ZarinLab/shieldwarden/blob/main/docs/platform.md). It installs both SmartSync services with mutual TLS and persistent storage.

## Try the container

Pull the public Linux amd64 image and run the [isolated smoke test](scripts/smoke.sh) from this checkout. It publishes no ports and removes the test container on exit.

```sh
docker pull --platform linux/amd64 ghcr.io/zarinlab/smartsync:v0.1.2
./scripts/smoke.sh ghcr.io/zarinlab/smartsync:v0.1.2
```

[Latest release](https://github.com/ZarinLab/smartsync/releases/latest) · [How it works](docs/README.md) · [Build](BUILDING.md) · [Kubernetes](docs/operations.md#private-kubernetes-deployment) · [Operations](docs/operations.md) · [Contributing](CONTRIBUTING.md)

Maintained by ZarinLab as a fork of [openappsec/smartsync](https://github.com/openappsec/smartsync) under the [Apache License 2.0](LICENSE).
