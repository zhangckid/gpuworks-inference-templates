"""Run GPUWorks' own operation probes on an approved, existing deployment."""
import http.client
import json
import os
from urllib.parse import urlsplit


def smoke():
    site = urlsplit(os.environ["GPUWORKS_URL"])
    token = os.environ["GPUWORKS_TOKEN"]
    deployment = int(os.environ["DEPLOYMENT_ID"])
    if (site.scheme != "https" or not site.hostname or site.username or
            site.path not in ("", "/") or site.query or site.fragment or
            not token or deployment <= 0):
        raise SystemExit("Expected HTTPS origin, management token and deployment ID")
    base = f"/api/v1/deployments/{deployment}"

    def request(method, suffix=""):
        conn = http.client.HTTPSConnection(site.hostname, site.port, timeout=90)
        try:
            conn.request(method, base + suffix, headers={"Authorization": "Bearer " + token})
            res = conn.getresponse()
            if res.status != 200:
                raise SystemExit(f"GPUWorks returned HTTP {res.status}")
            return json.loads(res.read(4 << 20))
        finally:
            conn.close()

    dep = request("GET")
    snapshot = dep.get("catalog_selection_snapshot") or {}
    if (snapshot.get("model_id") != os.environ["MODEL_ID"] or
            dep.get("template_spec_name") != os.environ["SPEC"] or
            not dep.get("ready_replicas") or dep.get("template_deviated", True)):
        raise SystemExit("Deployment is not ready or differs from the requested template")
    result = request("POST", "/catalog-template")
    checks = result.get("checks", [])
    if (result.get("model_id") != os.environ["MODEL_ID"] or not result.get("verified")
            or not result.get("saveable") or not checks
            or any(c.get("status") != "pass" for c in checks)):
        raise SystemExit("No complete, verified operation result")
    print(f"Deployment {deployment}: {len(checks)} operations passed")


if __name__ == "__main__":
    smoke()
