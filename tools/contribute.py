"""Prepare one reviewable contribution from an export or a running GPUWorks deployment."""
import argparse
import http.client
import json
import os
from pathlib import Path
import re
import subprocess
from urllib.parse import urlsplit


ROOT = Path(__file__).resolve().parents[1]
POINT_FIELDS = ("seq", "concurrency", "actual_isl", "actual_osl", "success", "errors",
                "avg_ttft", "avg_tpot", "output_tput", "total_tput")


def request(method, path):
    site = urlsplit(os.environ.get("GPUWORKS_URL", ""))
    token = os.environ.get("GPUWORKS_TOKEN")
    if (site.scheme != "https" or not site.hostname or site.username is not None or
            site.path not in ("", "/") or site.query or site.fragment or not token):
        raise ValueError("set GPUWORKS_URL to the site HTTPS origin and GPUWORKS_TOKEN")
    connection = http.client.HTTPSConnection(site.hostname, site.port, timeout=120)
    try:
        connection.request(method, "/api/v1" + path, headers={"Authorization": "Bearer " + token})
        res = connection.getresponse()
        if res.status != 200:
            raise ValueError(f"GPUWorks {method} failed (HTTP {res.status})")
        data = res.read((16 << 20) + 1)
        if len(data) > 16 << 20:
            raise ValueError("response too large")
        return json.loads(data)
    finally:
        connection.close()


def functional(export):
    # Never copy free-form deployment notes, endpoint values or gateway replies.
    lines = [line for line in export["evidence"].splitlines()
             if line.startswith(("- Cards: ", "- Engine: ", "- Image: "))]
    passed = 0
    for check in export["checks"]:
        operation = check["operation"]
        if not re.fullmatch(r"[A-Za-z0-9_.-]+", operation):
            raise ValueError("invalid operation name")
        if check["status"] == "skip":
            lines.append(f"- {operation}: not tested")
        elif check["status"] == "pass" and 200 <= check["params"]["http_status"] < 300:
            lines.append(f"- {operation}: HTTP {check['params']['http_status']}")
            passed += 1
        else:
            raise ValueError("failed operation probe")
    if not passed:
        raise ValueError("no successful API probe")
    return "\n".join(lines)


def running_instance(dep):
    instances = [i for i in dep["instances"] if i["state"] == "running"]
    if len(instances) != 1 or dep["ready_replicas"] != 1 or instances[0].get("launch_config_outdated"):
        raise ValueError("benchmark requires a single current running instance")
    inst = instances[0]
    if not inst["uuid"] or not inst["gpu_indexes"] or inst.get("role"):
        raise ValueError("cannot identify a single benchmark target")
    return inst


def performance(dep, run, cards, peaks):
    inst = running_instance(dep)
    snapshot = run["target_snapshot"]
    if (run["state"] != "done" or run["target_kind"] != "instance" or run.get("warnings")
            or run["deployment_id"] != dep["id"] or snapshot["deployment_id"] != dep["id"]
            or snapshot["instance_uuid"] != inst["uuid"] or snapshot.get("role")
            or snapshot["engine"] != dep["engine"] or snapshot["image"] != inst["image"]
            or snapshot["num_gpus"] != len(inst["gpu_indexes"]) or snapshot["num_gpus"] != int(cards[1])):
        raise ValueError("benchmark is incomplete, has warnings or targets a different launch")
    for field in ("argv", "entrypoint", "docker_args", "env", "command_mode", "gpu_indexes"):
        if (snapshot.get(field) or None) != (inst.get(field) or None):
            raise ValueError(f"benchmark launch mismatch ({field})")
    points = []
    remaining = peaks.copy()
    for src in run["points"]:
        if src["state"] != "done":
            raise ValueError("benchmark includes an unfinished point")
        point = {field: src[field] for field in POINT_FIELDS}
        if point["seq"] in remaining:
            point["reported_peak_mib_per_gpu"] = remaining.pop(point["seq"])
        points.append(point)
    if remaining or not points:
        raise ValueError("unknown peak sequence or empty benchmark")
    return dict(entry=snapshot["entry"], ended_at=run["ended_at"], num_gpus=int(cards[1]),
                gpu=cards[2], capacity_mib_per_gpu=int(cards[3]), points=points)


def collect(deployment, checks, benchmark, peaks, fetch=request):
    base = f"/deployments/{deployment}"
    if benchmark:
        dep = fetch("GET", base)
        if dep["id"] != deployment:
            raise ValueError("unexpected deployment")
        inst = running_instance(dep)
        run = fetch("GET", f"/benchmarks/{benchmark}")
        if run["id"] != benchmark:
            raise ValueError("unexpected benchmark")
    export = fetch("POST", base + "/catalog-template")
    if export["saveable"] is not True or export["verified"] is not True:
        raise ValueError("GPUWorks rejected this export")
    result = dict(YAML=export["yaml"], Model=export["model_id"])
    if checks or benchmark:
        lines = export["evidence"].splitlines()
        for key in ("Image", "Engine"):
            values = [v.removeprefix(f"- {key}: ") for v in lines if v.startswith(f"- {key}: ")]
            if len(values) != 1:
                raise ValueError("incomplete export evidence")
            result[key] = values[0]
        cards = re.search(r"(?m)^- Cards: (\d+) x (.+) \([^,\n]+, (\d+) MiB[^\n]*\)$", export["evidence"])
        if not cards:
            raise ValueError("missing GPU evidence")
    if checks:
        result["Record"] = functional(export)
    if benchmark:
        after = fetch("GET", base)
        if (running_instance(after)["uuid"] != inst["uuid"] or after["id"] != dep["id"] or
                after.get("launch_config_changed_at") != dep.get("launch_config_changed_at") or
                result["Image"] != inst["image"] or result["Engine"] != dep["engine"]):
            raise ValueError("deployment changed during export")
        result["Benchmark"] = performance(dep, run, cards, peaks)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("upstream", type=Path, help="clean GPUWorks checkout pinned by UPSTREAM")
    parser.add_argument("entry", help="author/slug (new directory)")
    parser.add_argument("--title", required=True)
    source = parser.add_mutually_exclusive_group(required=True)
    source.add_argument("--deployment", type=int)
    source.add_argument("--yaml", type=Path)
    source.add_argument("--package", type=Path)
    parser.add_argument("--with-checks", action="store_true")
    parser.add_argument("--benchmark", type=int, help="one completed GPUWorks benchmark ID")
    parser.add_argument("--peak", action="append", default=[], help="measured SEQ=MIB per GPU, repeatable")
    args = parser.parse_args()
    if not re.fullmatch(r"[a-z0-9][a-z0-9-]{0,62}/[a-z0-9][a-z0-9-]{0,62}", args.entry):
        parser.error("expected author/slug")
    if any(i is not None and i <= 0 for i in [args.deployment, args.benchmark]):
        parser.error("IDs must be positive")
    if (args.with_checks or args.benchmark) and not args.deployment or args.peak and not args.benchmark:
        parser.error("checks and benchmarks require --deployment, peaks require --benchmark")
    target = ROOT / "community" / args.entry
    if target.exists() or target.is_symlink() or target.parent.is_symlink() or (ROOT / "community").is_symlink():
        parser.error("expected a new directory under community/")
    try:
        peaks = {}
        for value in args.peak:
            seq, mib = map(int, value.split("="))
            if seq in peaks or seq < 0 or mib <= 0:
                raise ValueError("invalid or duplicate peak")
            peaks[seq] = mib
        if args.deployment:
            data = collect(args.deployment, args.with_checks, args.benchmark, peaks)
        elif args.package:
            data = dict(Package=str(args.package.resolve(strict=True)))
        else:
            if args.yaml.stat().st_size > 16 << 20:
                raise ValueError("YAML too large")
            data = dict(YAML=args.yaml.read_text(encoding="utf-8"))
        data.update(Title=args.title, Slug=target.name)
        env = {k: v for k, v in os.environ.items() if k != "GPUWORKS_TOKEN"}
        subprocess.run([ROOT / "tools/check.sh", args.upstream, "--prepare", target],
                       input=json.dumps(data, allow_nan=False).encode(), check=True, env=env)
    except (OSError, ValueError, TypeError, KeyError, http.client.HTTPException, subprocess.CalledProcessError) as err:
        parser.error(str(err))
    print(f"Review {target} before committing. No files were uploaded.")


if __name__ == "__main__":
    main()
