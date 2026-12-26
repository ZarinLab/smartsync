"""Check the private deployment contract before configuring Trivy registry trust."""
import json
from pathlib import Path
import sys

import yaml


NAME = "smartsync"
IMAGE = "ghcr.io/zarinlab/smartsync@sha256:e782b628042a595f4f09de9256b3236319db8988bfc954a1d2b6b640998d53e1"
UID = 10001
LABEL = "app.kubernetes.io/name"


def check(documents):
    policy, service, deployment = documents
    if [doc["kind"] for doc in documents] != ["NetworkPolicy", "Service", "Deployment"]:
        raise ValueError("unexpected resource")
    if any(doc["metadata"]["namespace"] != "inspection" for doc in documents):
        raise ValueError("unexpected namespace")
    spec = deployment["spec"]
    pod = spec["template"]["spec"]
    container, = pod["containers"]
    if container["image"] != IMAGE or pod.get("initContainers") or pod.get("ephemeralContainers"):
        raise ValueError("unreviewed runtime image")
    if spec["replicas"] != 1 or spec["strategy"]["type"] != "Recreate":
        raise ValueError("only one writer is supported")
    if pod["automountServiceAccountToken"] or pod["securityContext"]["fsGroup"] != UID:
        raise ValueError("unexpected pod identity")
    if container["securityContext"] != {
        "runAsNonRoot": True, "runAsUser": UID, "runAsGroup": UID,
        "allowPrivilegeEscalation": False, "readOnlyRootFilesystem": True,
        "capabilities": {"drop": ["ALL"]},
    }:
        raise ValueError("unexpected privileges")
    network = policy["spec"]
    selectors = [network["podSelector"]["matchLabels"], service["spec"]["selector"],
                 spec["selector"]["matchLabels"], spec["template"]["metadata"]["labels"]]
    if any(labels != {LABEL: NAME} for labels in selectors):
        raise ValueError("policy, service and workload must select the same pods")
    if service["spec"]["type"] != "ClusterIP" or service["spec"]["ports"] != [
        {"name": "http", "port": 80, "targetPort": "http"}
    ]:
        raise ValueError("expected only the private HTTP service")
    clients = [{"podSelector": {"matchLabels": {LABEL: "waf-hop", "app.kubernetes.io/instance": "edge"}}}]
    port = [{"protocol": "TCP", "port": 8081}]
    egress = []
    egress = [
        {"to": [{"podSelector": {"matchLabels": {LABEL: "smartsync-shared-files"}}}], "ports": port},
        {"to": [{"namespaceSelector": {"matchLabels": {"kubernetes.io/metadata.name": "kube-system"}},
                 "podSelector": {"matchLabels": {"k8s-app": "kube-dns"}}}],
         "ports": [{"protocol": proto, "port": 53} for proto in ("UDP", "TCP")]},
    ]
    if network != {"podSelector": {"matchLabels": {LABEL: NAME}}, "policyTypes": ["Ingress", "Egress"],
                   "ingress": [{"from": clients, "ports": port}], "egress": egress}:
        raise ValueError("unreviewed network access")


if __name__ == "__main__":
    check(list(yaml.safe_load_all(Path("deploy/kubernetes.yaml").read_text())))
    # KSV-0125 compares host suffixes. Require the full image reference first.
    trust = Path(sys.argv[1])
    trust.mkdir()
    (trust / "data.json").write_text(json.dumps({"ksv0125": {"trusted_registries": ["ghcr.io"]}}))
