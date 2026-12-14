"""Exercise the same entry point as the PR gate against isolated submissions."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import tarfile

import test_evidence


trusted = Path(__file__).resolve().parents[1]
upstream = Path(sys.argv[1]).resolve()
image = "gpuworks/gpuworks-runner:cuda12.9-vllm0.31.0-r2"
external = "registry.example.org/engine/runtime@sha256:" + "a" * 64


def check(error=""):
    out = root / "output"
    result = subprocess.run([checker / "tools/check.sh", upstream, root, out],
                            stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                            text=True, timeout=240)
    if error:
        if not result.returncode or out.exists() or error not in result.stdout:
            raise SystemExit(f"Expected rejection ({error}): {result.stdout[-900:]}")
        print("rejected:", error)
    else:
        if result.returncode:
            raise SystemExit(result.stdout[-900:])
        public = out / "public"
        models = json.loads((public / "catalog.json").read_text())["models"]
        items = {s["submission_id"]: s for s in models["qwen/qwen3-0.6b"]}
        current = items["alice/qwen"]
        if current["state"] != "ACTIVE" or current["author"] != "alice":
            raise SystemExit("missing submission")
        selected_pack = public / current["download"]
        if hashlib.sha256(selected_pack.read_bytes()).hexdigest() != current["sha256"]:
            raise SystemExit("public download digest")
        with tarfile.open(selected_pack) as archive:
            yaml = archive.extractfile("models/qwen/qwen3-0.6b/model.yaml").read()
            if b"temporary comment" in yaml:
                raise SystemExit("leaked source comment")
            if b"assets/config.txt" in yaml:
                if "yaml" in current or archive.extractfile("models/qwen/qwen3-0.6b/assets/config.txt").read() != b"example":
                    raise SystemExit("asset delivery")
            elif hashlib.sha256((public / current["yaml"]).read_bytes()).hexdigest() != current["yaml_sha256"]:
                raise SystemExit("flat YAML digest")
        if external in model.read_text() and current["warnings"][0]["field"] != "image":
            raise SystemExit("missing image review")
        if "bob/qwen" in items:
            if items["bob/qwen"]["state"] != "REVOKED" or "download" in items["bob/qwen"] or (out / "community/bob").exists():
                raise SystemExit("withdrawn package still available")
            if current["metadata"]["test_record"] != "Passed" or current["warnings"][0]["field"] != "args":
                raise SystemExit("lost review evidence")
        if not any(s["origin"] == "official" for s in items.values()):
            raise SystemExit("lost official specs")
        for rows in models.values():
            for s in rows:
                if s["state"] != "ACTIVE" and ("download" in s or "yaml" in s):
                    raise SystemExit("inactive download")
        rows = {r["path"]: r for r in json.loads((out / "index.json").read_text())}
        row = rows["community/alice/qwen.gpuworks-catalog.tar.gz"]
        if "bob/qwen" in items:
            second = items["alice/qwen-alt"]
            if second["download"] == current["download"] or second["metadata"]["hardware"] != hardware:
                raise SystemExit("batch lost independent hardware metadata or download")
            batch = [sys.executable, trusted / "tools/sync.py", out, "alice/qwen-alt",
                     "--output", out / "alt.tar.gz", "--driver"]
            for driver in ["549.99", "550.100", "550.100.1", "bad"]:
                failed = subprocess.run(batch + [driver], timeout=15, capture_output=True, text=True)
                if not failed.returncode or "driver" not in failed.stderr or (out / "alt.tar.gz").exists():
                    raise SystemExit("driver constraint bypassed")
            for driver in ["550", "550.9", "550.99.1"]:
                subprocess.run(batch + [driver], timeout=15, check=True, stdout=subprocess.DEVNULL)
                if (out / "alt.tar.gz").read_bytes() != (out / "community/alice/qwen-alt.gpuworks-catalog.tar.gz").read_bytes():
                    raise SystemExit("batch selected wrong archive")
                (out / "alt.tar.gz").unlink()
            recorded = rows["community/alice/recorded.gpuworks-catalog.tar.gz"]
            offline = (out / recorded["records"]).read_bytes()
            if hashlib.sha256(offline).hexdigest() != recorded["records_sha256"] or json.loads(offline) != items["alice/recorded"]["metadata"]:
                raise SystemExit("offline and public evidence differ")
            review = subprocess.run([sys.executable, trusted / "tools/check_public.py", root, public],
                                    text=True, stdout=subprocess.PIPE, check=True, timeout=60)
            if "mean TTFT/TPOT" not in review.stdout or "HTTP 200" not in review.stdout:
                raise SystemExit("review evidence missing")
            print("verified public, offline and PR evidence, independent downloads, withdrawal and driver boundaries")
        if row["origin"] != "community" or not (out / row["path"]).is_file():
            raise SystemExit("Missing community archive")
        archive = out / row["path"]
        if "yaml" not in current:
            with tarfile.open(archive) as native:
                if native.extractfile("models/qwen/qwen3-0.6b/assets/config.txt").read() != b"example":
                    raise SystemExit("lost offline asset")
            prepared = out / "prepared"
            subprocess.run([checker / "tools/check.sh", upstream, "--prepare", prepared],
                           input=json.dumps(dict(Title="Asset example", Slug="with-file", Package=str(archive))).encode(),
                           check=True, timeout=180)
            if next(prepared.rglob("config.txt")).read_bytes() != b"example":
                raise SystemExit("lost attachment when preparing contribution")
            print("verified community attachment in preparation, public and offline packages")
        selected = out / "copy.tar.gz"
        sync = [sys.executable, trusted / "tools/sync.py", out, "alice/qwen",
                "--index-sha256", hashlib.sha256((out / "index.json").read_bytes()).hexdigest(),
                "--output", selected]
        subprocess.run(sync, check=True, timeout=15, stdout=subprocess.DEVNULL)
        if selected.read_bytes() != archive.read_bytes():
            raise SystemExit("downloaded archive mismatch")
        selected.unlink()
        archive.write_bytes(b"bad digest")
        bad = subprocess.run(sync, timeout=15, stderr=subprocess.PIPE, text=True)
        if not bad.returncode or selected.exists() or "archive SHA-256 mismatch" not in bad.stderr:
            raise SystemExit("accepted damaged archive")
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
    info = entry / "submission.json"
    original = info.read_text()
    withdrawn = root / "community/bob/qwen"
    shutil.copytree(entry, withdrawn)
    policy = root / "policy/distribution.json"
    policy.write_text(json.dumps({"bob/qwen": {"state": "REVOKED", "reason": "test"}}))
    model.write_text("# temporary comment\n" + sample.replace("  - half", "  - half\n  - --trust-remote-code"))
    record = dict(json.loads(original), test_record="Passed",
                  test_config_sha256=hashlib.sha256(model.read_bytes()).hexdigest())
    info.write_text(json.dumps(record))
    alternate = root / "community/alice/qwen-alt"
    shutil.copytree(entry, alternate)
    alt_model = alternate / model.relative_to(entry)
    alt_model.write_text(sample.replace("sample-turing", "other-turing"))
    alt_info = alternate / "submission.json"
    hardware = dict(tested_gpu="Fixture GPU", cc="7.5", tested_driver="550.9", min_driver="550",
                    max_driver_exclusive="550.100", rationale="Synthetic range for CI only")
    metadata = dict(record, test_config_sha256=hashlib.sha256(alt_model.read_bytes()).hexdigest())
    for change, error in [({"cc": "8.0"}, "tested GPU outside declared selector"),
                          ({"tested_driver": "550.100"}, "tested driver outside declared range")]:
        alt_info.write_text(json.dumps(dict(metadata, hardware={**hardware, **change})))
        check(error)
    alt_info.write_text(json.dumps(dict(metadata, hardware=hardware)))
    test_evidence.exercise(root, upstream)
    evidence_dir = root / "community/alice/recorded"
    evidence_info = evidence_dir / "submission.json"
    saved = evidence_info.read_text()
    for field, bad, error in [("avg_ttft", -1, "negative benchmark metric"),
                              ("reported_peak_mib_per_gpu", 99999, "inconsistent throughput or peak")]:
        changed = json.loads(saved)
        changed["benchmark"]["points"][0][field] = bad
        evidence_info.write_text(json.dumps(changed))
        check(error)
    evidence_info.write_text(saved)
    check()
    cfg = next(evidence_dir.rglob("model.yaml"))
    cfg.write_text(cfg.read_text() + "# changed after measurement\n")
    check("stale benchmark")
    shutil.rmtree(evidence_dir)
    shutil.rmtree(alternate)
    model.write_text(sample)
    check("stale test record")
    record["test_record"] = "- Deployment: private (id 1)"
    info.write_text(json.dumps(record))
    check("remove deployment identifiers")
    info.write_text(original)
    shutil.rmtree(withdrawn.parent)
    policy.write_text("{}")
    for before, after, error in [
        ("display_title: Qwen3 0.6b", "display_title: 192.168.1.4", "sensitive content"),
        ("display_title: Qwen3 0.6b", "display_title: registry.zstack.ai", "sensitive content"),
        ("display_title: Qwen3 0.6b", "display_title: API_KEY=example", "sensitive content"),
        ("source: user", "source: upstream", "source: user"),
        ("source: user", "unknown_field: true", "unknown_field"),
        (image, "other.example/gpuworks/runner:v1", "image not approved"),
        (image, image + "\n  image_sources: [other.example/app:v1]", "image not approved"),
    ]:
        model.write_text(sample.replace(before, after))
        check(error)
    model.write_text(sample.replace(image, external))
    rule = dict(models=["qwen/qwen3-0.6b"], note="test fixture", image=external, publisher="engine",
                platforms=["linux/amd64"], migrate_when="unknown")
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
    check("asset assets/config.txt")
    model.write_text(sample)
    info.write_text(original.replace((root / "UPSTREAM").read_text().strip(), "latest"))
    check("invalid GPUWorks version")
    info.write_text(original)
    (root / "official/manifest.yaml").write_text("schema_version: 1\n")
    check("differs from pinned upstream")
