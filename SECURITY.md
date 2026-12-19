# Security reporting

For an issue in this fork, ask a ZarinLab maintainer for a private reporting channel. Omit technical details from public requests. For concerns affecting upstream open-appsec, use its [security contact](mailto:security-alert@openappsec.io).

Privately include the version, operating mode, impact and a minimal synthetic reproduction. Exclude credentials, customer records, private addresses, raw logs and learning data.

## Deployment boundary

Keep both HTTP listeners on a restricted network. Limit calls to authorized workloads and enforce identity at the network or proxy boundary. A tenant header alone does not authenticate a caller. Review [operating requirements](docs/operations.md) before connecting any live data.
