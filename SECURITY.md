# Security reporting

For an issue in this fork, ask a ZarinLab maintainer for a private reporting channel. Omit technical details from public requests. For concerns affecting upstream open-appsec, use its [security contact](mailto:security-alert@openappsec.io).

Privately include the version, operating mode, impact and a minimal synthetic reproduction. Exclude credentials, customer records, private addresses, raw logs and learning data.

## Deployment boundary

Keep both HTTP listeners on a restricted network. Limit calls to authorized workloads and enforce identity at the network or proxy boundary. A tenant header alone does not authenticate a caller. Review [operating requirements](docs/operations.md) before connecting any live data.

## Automated checks

[Security CI](.github/workflows/security.yml) runs on same-repository pull requests to main, pushes to main, manual dispatch and a daily schedule. Jobs use disposable GitHub-hosted runners with read-only repository permissions. They cannot publish releases or images.

- **OpenGrep** checks source, tests and workflows with pinned rules. Parser errors and findings rated ERROR fail the check. Review warnings in the job log.
- **Trivy** checks the source tree for secrets. A match fails CI without printing the matched value.
- **actionlint and ShellCheck** validate workflow and shell syntax.
- **Trivy configuration checks** block High and Critical Dockerfile findings.
- **[Build CI](.github/workflows/build.yml)** scans the same Linux image that passed the smoke test, including Alpine and the embedded Go binary. Missing scan targets and High or Critical findings fail the job. Daily and manual security runs separately verify the public v0.1.0 tag against its digest and rescan the published image.
