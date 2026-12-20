# Security reporting

For an issue in this fork, ask a ZarinLab maintainer for a private reporting channel. Omit technical details from public requests. For concerns affecting upstream open-appsec, use its [security contact](mailto:security-alert@openappsec.io).

Privately include the version, operating mode, impact and a minimal synthetic reproduction. Exclude credentials, customer records, private addresses, raw logs and learning data.

## Deployment boundary

Keep both HTTP listeners on a restricted network. Limit calls to authorized workloads and enforce identity at the network or proxy boundary. A tenant header alone does not authenticate a caller. Review [operating requirements](docs/operations.md) before connecting any live data.

## Automated checks

[Security CI](.github/workflows/security.yml) runs on same-repository pull requests to main, pushes to main, manual dispatch and a daily schedule. Jobs use disposable GitHub-hosted runners with read-only repository permissions. They cannot publish releases or images.

- **OpenGrep** checks source, tests and workflows with pinned rules. Parser errors and findings rated WARNING or ERROR fail the check.
- **Trivy** checks the source tree for secrets. A match fails CI without printing the matched value.
- **actionlint and ShellCheck** validate workflow and shell syntax.
- **Kubernetes** checks the deployment, exact image reference and network policy before supplying GHCR trust data to Trivy. Every Kubernetes finding fails CI. Without this data, standalone Trivy may flag GHCR (KSV-0125).
- **Trivy configuration checks** block High and Critical Dockerfile findings.
- **[Build CI](.github/workflows/build.yml)** scans the same Linux image that passed the smoke test, including Alpine and the embedded Go binary. Missing scan targets and Medium, High or Critical findings fail the job. Security runs separately verify the public v0.1.2 tag against its digest and rescan the published image.

## Security patches

Dependabot security updates are enabled. Routine version bumps are disabled.
[Automatic merging](.github/workflows/security-patch.yml) is limited to a signed,
single-commit Dependabot fix for a reviewed GitHub advisory. The first fixed
version must be a stable patch in the same major and minor series. Eligible
changes cover the pinned `actions/checkout` revision in both read-only CI workflows or one stable public Go module in the root `go.mod` and its matching `go.sum` entries.

The [policy](scripts/security-patch.mjs) checks the exact diff and requires all
build and security jobs to succeed on the current commit against up-to-date
`main`. The decision runs from `main` without executing pull request code.
Add a `hold` label or request review to keep a patch open. Image changes,
other upgrades and unresolved findings need maintainer review. Releases and
image publication remain manual.
