"""Exercise the contribution client using sanitized GPUWorks response fixtures."""
import copy
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

import contribute


def fixtures(sample):
    image = "gpuworks/gpuworks-runner:cuda12.9-vllm0.31.0-r2"
    inst = dict(uuid="private-instance", state="running", gpu_indexes=[0], argv=["--dtype", "half"], image=image)
    dep = dict(id=37, ready_replicas=1, engine="vllm", instances=[inst])
    export = dict(model_id="qwen/qwen3-0.6b", saveable=True, verified=True,
                  yaml="# private-deployment\nmodels:\n- " + sample.replace("\n", "\n  "),
                  checks=[dict(status="pass", operation="openai.chat", params={"http_status": 200}),
                          dict(status="skip", operation="openai.audio")],
                  evidence=f"GPUWorks template test record\n\n- Deployment: private-deployment (id 37)\n"
                           f"- Cards: 1 x Fixture GPU (nvidia, 24576 MiB, compute capability 7.5, driver 550.9)\n"
                           f"- Engine: vllm\n- Image: {image}\n\n- private note")
    point = dict(seq=0, state="done", concurrency=4, actual_isl=128, actual_osl=64, success=24,
                 errors=0, avg_ttft=12.5, avg_tpot=5, output_tput=480, total_tput=1440)
    run = dict(id=99, state="done", target_kind="instance", deployment_id=37,
               ended_at="2026-12-12T00:00:00Z", points=[point, dict(point, seq=1, concurrency=8)],
               target_snapshot=dict(engine="vllm", deployment_id=37, instance_uuid=inst["uuid"],
                                    entry="gateway", image=image, argv=list(inst["argv"]), gpu_indexes=[0], num_gpus=1))
    return {"/deployments/37": dep, "/deployments/37/catalog-template": export, "/benchmarks/99": run}


def exercise(root, upstream):
    sample = (root / "examples/qwen3-06b/catalog/models/qwen/qwen3-0.6b/model.yaml").read_text()
    sample = sample.replace("sample-turing", "vllm-1xfixture-d37")
    responses = fixtures(sample)

    def fetch(method, path):
        if (method == "POST") != path.endswith("catalog-template"):
            raise AssertionError("unexpected GPUWorks request")
        return responses[path]

    data = contribute.collect(37, True, 99, {0: 17000}, fetch)
    if "Record" in contribute.collect(37, False, 99, {}, fetch):
        raise AssertionError("functional checks should be optional")
    if "Benchmark" in contribute.collect(37, True, None, {}, fetch):
        raise AssertionError("benchmark should be optional")
    for field, value in [("argv", ["changed"]), ("instance_uuid", "another"), ("deployment_id", 52),
                         ("num_gpus", 2), ("image", "changed")]:
        bad = copy.deepcopy(responses)
        bad["/benchmarks/99"]["target_snapshot"][field] = value
        try:
            contribute.collect(37, True, 99, {}, lambda method, path: bad[path])
        except ValueError:
            continue
        raise AssertionError(f"accepted different {field}")
    dest = root / "community/alice/recorded"
    data.update(Title="Qwen functional and performance fixture", Slug="recorded")
    subprocess.run([root / "tools/check.sh", upstream, "--prepare", dest],
                   input=json.dumps(data).encode(), check=True, timeout=180)
    info = json.loads((dest / "submission.json").read_text())
    yaml = next(dest.rglob("model.yaml")).read_text()
    if "private" in json.dumps(info) + yaml or "-d37" in yaml or "not tested" not in info["test_record"]:
        raise AssertionError("unsafe or incomplete evidence")
    first, second = info["benchmark"]["points"]
    if first["reported_peak_mib_per_gpu"] != 17000 or "reported_peak_mib_per_gpu" in second:
        raise AssertionError("memory measurement lost or invented")
    print("verified automatic API evidence, benchmark binding, redaction and optional memory")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as work:
        src = Path(__file__).resolve().parents[1]
        root = Path(work)
        for part in ["examples", "tools", "policy"]:
            shutil.copytree(src / part, root / part)
        shutil.copy(src / "UPSTREAM", root)
        exercise(root, Path(sys.argv[1]).resolve())
