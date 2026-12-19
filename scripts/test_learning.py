"""Exercise the two services on a disposable internal Linux Docker bridge."""
import http.client
import json
import sys
import time


def request(host, method, path, payload=None):
    connection = http.client.HTTPConnection(host, 8081, timeout=4)
    try:
        connection.request(method, path, None if payload is None else json.dumps(payload),
                           {"Content-Type": "application/json", "X-Tenant-Id": "sample"})
        response = connection.getresponse()
        data = response.read()
        if response.status == 404 and method == "GET":
            return None
        if response.status != 200:
            raise RuntimeError(f"{method} {path} returned {response.status}")
        if response.getheader("X-Content-Type-Options") != "nosniff":
            raise RuntimeError("missing content type protection")
        return data
    finally:
        connection.close()


def check_window(merger, storage, window):
    sources = [f"{window}-one", f"{window}-two"]
    for source in sources:
        entry = {"totalSources": [source], "indicators": {"signal": [source]}, "types": {"field": [source]}}
        data = {"unifiedIndicators": {"trustedSources": [source], "logger": {"path": entry}}}
        key = f"/api/sample/demo/CentralizedData/{window}/{source}/data.data"
        request(storage, "PUT", key, data)
        if json.loads(request(storage, "GET", key)) != data:
            raise RuntimeError("stored record changed")
    request(merger, "POST", "/api/sync", {"assetId": "demo", "windowId": window, "type": "CentralizedData"})
    for kind, key in (("Indicators", "signal"), ("Type", "field")):
        deadline = time.monotonic() + 20
        while time.monotonic() < deadline:
            result = request(storage, "GET", f"/api/sample/demo/{kind}/Trust/remote/data.data")
            if result:
                entries = json.loads(result)["logger"]
                if any(set(sources).issubset(group["value"]) for item in entries if item["key"] == "path"
                       for group in item["value"] if group["key"] == key):
                    break
            time.sleep(0.25)
        else:
            raise RuntimeError(f"missing {kind} contributions for {window}")
    print(f"Verified both sources in indicator and type state for {window}")


if __name__ == "__main__":
    for interval in ("2026_10_1", "2026_10_2"):
        check_window(sys.argv[1], sys.argv[2], interval)
