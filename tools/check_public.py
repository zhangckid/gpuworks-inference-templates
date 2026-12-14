"""Verify the download set and report review items without executing submissions."""
import hashlib
import html
import json
from pathlib import Path
import sys
import tarfile


def verify_snapshot(root, archive_path):
    official = root / "official"
    expected = {p.relative_to(official).as_posix() for p in official.glob("models/*/*/assets/**/*") if p.is_file()}
    count = len(expected)
    with tarfile.open(archive_path, "r:gz") as archive:
        for member in archive:
            if "/assets/" not in member.name:
                continue
            if member.name not in expected or not member.isfile():
                raise ValueError(f"Unexpected snapshot asset {member.name}")
            if archive.extractfile(member).read() != (official / member.name).read_bytes():
                raise ValueError(f"Changed snapshot asset {member.name}")
            expected.remove(member.name)
    if expected or not count:
        raise ValueError(f"Missing snapshot assets {sorted(expected)}")
    print(f"Verified all {count} original assets in the offline snapshot.")


def verify(root, public):
    verify_snapshot(root, public.parent / "official.gpuworks-catalog.tar.gz")
    feed = json.loads((public / "catalog.json").read_text())
    expected = set()
    packages = attachments = flat = 0
    review = []
    ids = set()

    def checked(row, field, digest):
        name = row[field]
        path = public / name
        if path.parent != public / "files" or name in expected:
            raise ValueError(f"Invalid or duplicate download {name}")
        expected.add(name)
        if hashlib.sha256(path.read_bytes()).hexdigest() != row[digest]:
            raise ValueError(f"Download digest mismatch for {name}")
        return path

    for model, rows in feed["models"].items():
        for row in rows:
            key = row["submission_id"]
            if key in ids:
                raise ValueError(f"Duplicate ID {key}")
            ids.add(key)
            if row["origin"] == "community":
                review.append(f"{key} · {model} · {row['state']}")
                for warning in row.get("warnings", []):
                    review.append(f"⚠ {warning['field']} = {warning['value']} ({warning['reason']})")
                hardware = row.get("metadata", {}).get("hardware")
                if hardware:
                    review.append("Author-reported hardware. Broader scope is unverified.")
                    review.append(json.dumps(hardware, ensure_ascii=False))
                    review.append(json.dumps(row["summary"]["gpus"], ensure_ascii=False))
                record = row.get("metadata", {}).get("test_record")
                if record:
                    review.append("Author-reported test record\n" + record)
                bench = row.get("metadata", {}).get("benchmark")
                if bench:
                    review.append(f"Author-reported benchmark · {bench['entry']} · {bench['ended_at']} · "
                                  f"{bench['num_gpus']} x {bench['gpu']} ({bench['capacity_mib_per_gpu']} MiB each)")
                    for point in bench["points"]:
                        peak = point.get("reported_peak_mib_per_gpu", "unknown")
                        review.append(f"#{point['seq']} concurrency {point['concurrency']} · "
                                      f"ok/errors {point['success']}/{point['errors']} · "
                                      f"input/output {point['actual_isl']}/{point['actual_osl']} tokens · "
                                      f"mean TTFT/TPOT {point['avg_ttft']}/{point['avg_tpot']} ms · "
                                      f"output/total {point['output_tput']}/{point['total_tput']} tok/s · "
                                      f"reported peak {peak} MiB/GPU")
            if row["state"] != "ACTIVE":
                if "download" in row or "yaml" in row:
                    raise ValueError(f"Inactive download {key}")
                continue
            source = root / "official" if row["origin"] == "official" else root / "community" / key / "catalog"
            with tarfile.open(checked(row, "download", "sha256"), "r:gz") as archive:
                packages += 1
                assets = [m for m in archive if "/assets/" in m.name]
                for member in assets:
                    if not member.isfile() or not member.name.startswith(f"models/{model}/assets/") or ".." in Path(member.name).parts:
                        raise ValueError(f"Invalid asset {member.name}")
                    data = archive.extractfile(member).read()
                    if data != (source / member.name).read_bytes():
                        raise ValueError(f"Changed asset {member.name}")
                    attachments += 1
                    if row["origin"] == "community":
                        review.append(f"{member.name} · {len(data)} bytes · {hashlib.sha256(data).hexdigest()}")
                if assets:
                    if "yaml" in row:
                        raise ValueError(f"Asset would be lost with flat YAML for {key}")
                else:
                    checked(row, "yaml", "yaml_sha256")
                    flat += 1
    if expected != {str(p.relative_to(public)) for p in (public / "files").iterdir()}:
        raise ValueError("Public file inventory mismatch")
    if not attachments:
        raise ValueError("Expected an official attachment regression fixture")
    print(f"Verified {packages} packages, {flat} flat YAML files and {attachments} asset copies.")
    if review:
        print("\n### Community review\n<pre>" + html.escape("\n".join(review)) + "</pre>")


if __name__ == "__main__":
    verify(Path(sys.argv[1]), Path(sys.argv[2]))
