"""Exercise the two services on a disposable internal Linux Docker bridge."""
import gzip
import http.client
import json
import math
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


def check_confidence(merger, storage):
    """Continue a restored score on both streams using ordinary, untuned input."""
    paths = {stream: f"/api/sample/Any/{stream}/Confidence/remote/confidence.data"
             for stream in ("Type", "Indicators")}
    initial = {"version": 1, "confidence_set": [], "confidence_levels": [
        {"key": "field", "value": [{"key": "value", "value": 10.0}]}]}
    for path in paths.values():
        request(storage, "PUT", path, initial)

    def read(stream):
        data = request(storage, "GET", paths[stream])
        if data.startswith(b"\x1f\x8b"):
            data = gzip.decompress(data)
        state = json.loads(data)
        if any(row["key"] == "single" for row in state["confidence_levels"]):
            raise RuntimeError("repeated copies of one source reached the learning threshold")
        scores = {entry["key"]: entry["value"] for row in state["confidence_levels"]
                  if row["key"] == "field" for entry in row["value"]}
        confident = any(row["key"] == "field" and "value" in row["value"]["first"]
                        for row in state["confidence_set"])
        return scores["value"], confident

    def expect(scores):
        deadline = time.monotonic() + 18
        while True:
            actual = {kind: read(kind) for kind in paths}
            if all(math.isclose(actual[k][0], v, rel_tol=1e-10)
                   and actual[k][1] == (v >= 100) for k, v in scores.items()):
                return
            if time.monotonic() >= deadline:
                raise RuntimeError(f"unexpected confidence {actual}, expected {scores}")
            time.sleep(0.2)

    scores = dict.fromkeys(paths, 10.0)
    for step in range(1, 5):
        window = f"window_10_{step}"
        # Ten unique sources split across replicas, including duplicates within and across files.
        sources = [f"input-{i}" for i in range(10)]
        for agent, subset in enumerate((sources[:6] + sources[:1], sources[4:])):
            row = {"totalSources": subset, "indicators": {"value": subset}, "types": {"value": subset}}
            repeated = ["same"] * 12
            single = {"totalSources": repeated, "indicators": {"value": repeated}, "types": {"value": repeated}}
            data = {"unifiedIndicators": {"trustedSources": [], "logger": {"field": row, "single": single}}}
            request(storage, "PUT", f"/api/sample/Any/CentralizedData/{window}/{agent}/data.data", data)
        event = {"assetId": "Any", "windowId": window, "type": "CentralizedData"}
        request(merger, "POST", "/api/sync", event)
        # Five minimum intervals, ratio threshold 0.8, minimum sources 10 and 3.
        scores["Type"] += 25
        scores["Indicators"] += 25 * math.log(10) / math.log(3)
        expect(scores)
        request(merger, "POST", "/api/sync", event)
        time.sleep(0.5)
        expect(scores)
    print("Verified restored scores, duplicate sources, window replay and confidence thresholds")


if __name__ == "__main__":
    for interval in ("2026_10_1", "2026_10_2"):
        check_window(sys.argv[1], sys.argv[2], interval)
    check_confidence(sys.argv[1], sys.argv[2])
