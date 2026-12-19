#!/usr/bin/env bash
set -euo pipefail
image=${1:?provide a local image reference}
report=$(mktemp)
trap 'rm -f "$report"' EXIT
trivy image --image-src docker --platform linux/amd64 --scanners vuln --format json -o "$report" "$image"
trivy version
jq -c '.Results[] | {Target,Type,count:(.Vulnerabilities // [] | length)}' "$report"
jq -c '.Results[].Vulnerabilities[]? | {Severity,VulnerabilityID,PkgName,InstalledVersion,FixedVersion}' "$report"
jq -e 'any(.Results[]; .Type=="alpine") and any(.Results[]; .Type=="gobinary") and
  all(.Results[].Vulnerabilities[]?; .Severity!="MEDIUM" and .Severity!="HIGH" and .Severity!="CRITICAL")' "$report"
