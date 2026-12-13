"""Exercise the same entry point as the PR gate against isolated submissions."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile


trusted = Path(__file__).resolve().parents[1]
upstream = Path(sys.argv[1]).resolve()
image = "gpuworks/gpuworks-runner:cuda12.9-vllm0.31.0-r2"
external = "registry.example.org/engine/runtime@sha256:" + "a" * 64


def check(error=""):
    out = root / "output"
    result = subprocess.run([checker / "tools/check.sh", upstream, root, out],
                            stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                            text=True, timeout=120)
    if error:
        if not result.returncode or out.exists() or error not in result.stdout:
            raise SystemExit(f"Expected rejection ({error}): {result.stdout[-900:]}")
        print("rejected:", error)
    else:
        if result.returncode:
            raise SystemExit(result.stdout[-900:])
        row = json.loads((out / "index.json").read_text())[-1]
        if row["origin"] != "community" or not (out / row["path"]).is_file():
            raise SystemExit("Missing community archive")
        shutil.rmtree(out)
        print("accepted:", row["path"])


with tempfile.TemporaryDirectory() as work:
    root = Path(work) / "candidate"
    checker = Path(work) / "checks"
    for part in ["official", "examples", "policy", "tools"]:
        shutil.copytree(trusted / part, root / part)
    shutil.copy(trusted / "UPSTREAM", root)
    for part in ["policy", "tools"]:
        shutil.copytree(trusted / part, checker / part)
    shutil.copy(trusted / "UPSTREAM", checker)
    entry = root / "community/alice/qwen"
    shutil.copytree(root / "examples/qwen3-06b", entry)
    model = entry / "catalog/models/qwen/qwen3-0.6b/model.yaml"
    sample = model.read_text()
    check()
    for before, after, error in [
        ("source: user", "source: upstream", "source: user"),
        ("source: user", "unknown_field: true", "unknown_field"),
        (image, "other.example/gpuworks/runner:v1", "image not approved"),
        (image, image + "\n  image_sources: [other.example/app:v1]", "image not approved"),
    ]:
        model.write_text(sample.replace(before, after))
        check(error)
    model.write_text(sample.replace(image, external))
    rule = dict(model_id="qwen/qwen3-0.6b", image=external, publisher="engine",
                platforms=["linux/amd64"], migrate_when="official runner available")
    (root / "policy/images.json").write_text(json.dumps([rule]))
    check("image not approved")
    (checker / "policy/images.json").write_text(json.dumps([rule]))
    check()
    model.write_text(sample)
    asset = model.parent / "assets/config.txt"
    asset.parent.mkdir()
    asset.write_bytes(b"example")
    digest = hashlib.sha256(asset.read_bytes()).hexdigest()
    model.write_text(sample + f"""  assets:
  - file: assets/config.txt
    sha256: {digest}
    unpack_to: /opt/example/config.txt
""")
    check()
    asset.write_bytes(b"changed")
    check("SHA-256 mismatch")
    asset.unlink()
    model.write_text(sample)
    info = entry / "submission.json"
    original = info.read_text()
    info.write_text(original.replace((root / "UPSTREAM").read_text().strip(), "latest"))
    check("invalid GPUWorks version")
    info.write_text(original)
    (root / "official/manifest.yaml").write_text("schema_version: 1\n")
    check("differs from pinned upstream")
