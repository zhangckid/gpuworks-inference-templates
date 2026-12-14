"""Fetch one reviewed catalog from a published dist tree or an offline copy."""
import argparse
from hashlib import sha256
import http.client
import json
import os
from pathlib import Path
import re
from urllib.parse import urlsplit


def transfer(url, limit, package=None):
    dest = urlsplit(url)
    if (dest.scheme != "https" or not dest.hostname or dest.username is not None
            or dest.query or dest.fragment):
        raise ValueError("expected an HTTPS URL without credentials or query")
    conn = http.client.HTTPSConnection(dest.hostname, dest.port, timeout=60)
    headers = {}
    if package is not None:
        token = os.environ.get("GPUWORKS_TOKEN")
        if not token:
            raise ValueError("set GPUWORKS_TOKEN for the destination platform")
        headers = {"Authorization": "Bearer " + token, "Content-Type": "application/gzip"}
    try:
        conn.request("GET" if package is None else "POST", dest.path, package, headers)
        response = conn.getresponse()
        if response.status != 200:
            raise ValueError(f"{dest.path} returned HTTP {response.status}")
        data = response.read(limit + 1)
        if len(data) > limit:
            raise ValueError("response too large")
        return data
    finally:
        conn.close()


def fetch(source, name, limit):
    if "://" in source:
        return transfer(source.rstrip("/") + "/" + name, limit)
    root = Path(source).resolve(strict=True)
    path = (root / name).resolve(strict=True)
    if not path.is_relative_to(root) or not path.is_file() or path.stat().st_size > limit:
        raise ValueError(f"invalid local file: {name}")
    return path.read_bytes()


def driver_parts(version):
    if not re.fullmatch(r"[0-9]{1,6}([.][0-9]{1,6}){0,3}", version):
        raise ValueError("invalid numeric driver version")
    parts = list(map(int, version.split(".")))
    return parts + [0] * (4 - len(parts))


def sync(args):
    index = fetch(args.source, "index.json", 4 << 20)
    digest = sha256(index).hexdigest()
    if args.index_sha256 and digest != args.index_sha256:
        raise ValueError("index SHA-256 mismatch")
    rows = json.loads(index)
    if not args.entry:
        print("index sha256", digest)
        for item in rows:
            print(json.dumps(item, ensure_ascii=False))
        return
    if not re.fullmatch(r"[a-z0-9][a-z0-9-]{0,62}/[a-z0-9][a-z0-9-]{0,62}", args.entry):
        raise ValueError("expected author/slug")
    name = f"community/{args.entry}.gpuworks-catalog.tar.gz"
    matches = [r for r in rows if r["path"] == name and r["origin"] == "community"]
    if len(matches) != 1:
        raise ValueError("expected a unique community submission")
    row = matches[0]
    hardware = row.get("hardware")
    if args.driver is not None:
        if not hardware:
            raise ValueError("no driver range declared")
        if not driver_parts(hardware["min_driver"]) <= driver_parts(args.driver) < driver_parts(hardware["max_driver_exclusive"]):
            raise ValueError("target driver outside declared range")
        print("Driver in author-declared range. Verify GPU, memory and runtime separately.")
    elif hardware:
        if args.install:
            raise ValueError("supply --driver for installation of a driver-constrained spec")
        print("Driver not checked. Review the declared range before deployment.")
    package = fetch(args.source, name, 16 << 20)
    if sha256(package).hexdigest() != row["sha256"]:
        raise ValueError("archive SHA-256 mismatch")
    print(json.dumps(row, ensure_ascii=False))
    if args.output:
        with Path(args.output).open("xb") as stream:
            stream.write(package)
    if args.site:
        if not args.index_sha256:
            raise ValueError("pin the reviewed index with --index-sha256 before using --site")
        site = args.site.rstrip("/")
        if urlsplit(site).path:
            raise ValueError("expected a GPUWorks HTTPS origin")
        endpoint = site + "/api/v1/inference-templates/"
        result = json.loads(transfer(endpoint + "evaluate", 4 << 20, package))
        if result.get("valid") is not True:
            raise ValueError("platform rejected the package during evaluation")
        print("evaluation passed")
        if args.install:
            result = json.loads(transfer(endpoint + "import", 4 << 20, package))
            print("imported", result["models"], result["package_digest"])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", help="local dist directory or HTTPS directory")
    parser.add_argument("entry", nargs="?", help="author/slug (omit to list)")
    parser.add_argument("--index-sha256")
    parser.add_argument("--driver", help="target driver version for the selected spec")
    parser.add_argument("--output", help="new archive filename")
    parser.add_argument("--site", help="evaluate on this GPUWorks HTTPS origin")
    parser.add_argument("--install", action="store_true", help="also import, without overwrite")
    args = parser.parse_args()
    if args.install and not args.site:
        parser.error("--install requires --site")
    if not args.entry and (args.output or args.site or args.driver is not None):
        parser.error("choose an entry")
    try:
        sync(args)
    except (OSError, ValueError, KeyError, TypeError, http.client.HTTPException) as err:
        parser.error(str(err))


if __name__ == "__main__":
    main()
