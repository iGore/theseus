#!/usr/bin/env python3
"""Compare run time, CPU time, memory and output stability of the original and the Go target.

Installs seven public projects at a pinned version into <workdir> (about 10 GB, no
install scripts run) and measures both programs in turn on them and on source/.
Needs node, npm, go and an installed source/node_modules (see CGC.md).
If GitHub limits the downloads (HTTP 429), run it again later; installed projects are kept.

Usage: python3 scripts/measure-performance.py <workdir>
"""
import hashlib
import json
import os
import statistics
import subprocess
import sys
import tarfile
import time
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
# name: (repository, tag or commit, folder with package-lock.json)
PROJECTS = {
    "pdf.js": ("mozilla/pdf.js", "refs/tags/v6.5.438", "."),
    "jitsi-meet": ("jitsi/jitsi-meet", "refs/tags/stable/jitsi-meet_11653", "."),
    "aws-toolkit": ("aws/aws-toolkit-vscode", "refs/tags/toolkit/v4.23.0", "."),
    "wordpress": ("WordPress/wordpress-develop", "refs/tags/6.9.0", "."),
    "spartacus": ("SAP/spartacus", "2db8cb96f5361cb59c2d95ef80438df4630344f9", "."),
    "gutenberg": ("WordPress/gutenberg", "refs/tags/v24.7.0", "."),
    "superset": ("apache/superset", "refs/tags/6.0.0", "superset-frontend"),
}
WARMUP, RUNS, STABILITY_RUNS = 3, 30, 10


def install(workdir, name, repository, version, folder):
    """Download one project and install its locked dependencies; return its folder."""
    target = workdir / name
    if (target / "installed").exists():
        return target / folder
    archive = workdir / f"{name}.tgz"
    urllib.request.urlretrieve(f"https://codeload.github.com/{repository}/tar.gz/{version}", archive)
    with tarfile.open(archive) as tar:
        tar.extractall(workdir, filter="data")
        (workdir / tar.getnames()[0].split("/")[0]).rename(target)
    archive.unlink()
    # Hoisted is npm's default layout; license-checker misses most packages in a linked one.
    subprocess.run(["npm", "ci", "--ignore-scripts", "--no-audit", "--no-fund", "--engine-strict=false",
                    "--install-strategy=hoisted"], cwd=target / folder, check=True, stdout=subprocess.DEVNULL)
    (target / "installed").touch()
    return target / folder


def run(command):
    """Return wall time in ms, CPU time in ms and peak memory in MB of one run."""
    start = time.perf_counter()
    process = subprocess.Popen(command, stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    _, status, usage = os.wait4(process.pid, 0)
    wall = time.perf_counter() - start
    process.returncode = os.waitstatus_to_exitcode(status)
    memory = usage.ru_maxrss / (1e6 if sys.platform == "darwin" else 1e3)
    return wall * 1e3, (usage.ru_utime + usage.ru_stime) * 1e3, memory


def outputs(command):
    return [subprocess.run(command, stdin=subprocess.DEVNULL, capture_output=True, check=True).stdout
            for _ in range(STABILITY_RUNS)]


def main():
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    workdir = Path(sys.argv[1]).resolve()
    workdir.mkdir(parents=True, exist_ok=True)
    binary = workdir / "license-checker-go"
    subprocess.run(["go", "build", "-o", binary, "./cmd/license-checker"], cwd=ROOT / "target", check=True)
    programs = {"original": ["node", str(ROOT / "source/bin/license-checker")], "target": [str(binary)]}
    folders = {"source": ROOT / "source"}
    folders.update({name: install(workdir, name, *project) for name, project in PROJECTS.items()})

    cases = {"start only": ["--version"]}
    cases.update({name: ["--json", "--start", str(folder)] for name, folder in folders.items()})
    print(f"median of {RUNS} runs   program   wall ms (min-max)      CPU ms   memory MB")
    for case, arguments in cases.items():
        samples = {name: [] for name in programs}
        for _ in range(WARMUP + RUNS):
            for name, command in programs.items():
                samples[name].append(run(command + arguments))
        for name, values in samples.items():
            wall, cpu, memory = zip(*values[WARMUP:])
            print(f"{case:18} {name:9} {statistics.median(wall):7.1f} ({min(wall):.0f}-{max(wall):.0f})"
                  f" {statistics.median(cpu):10.0f} {statistics.median(memory):8.0f}")

    print(f"\ndifferent outputs in {STABILITY_RUNS} runs with --json")
    for name, folder in folders.items():
        results = {program: outputs(command + ["--json", "--start", str(folder)]) for program, command in programs.items()}
        original, target = (json.loads(results[program][0]) for program in programs)
        common = original.keys() & target.keys()
        differing = {field: sum(original[key].get(field) != target[key].get(field) for key in common)
                     for field in ("licenses", "repository", "path")}
        distinct = {program: len({hashlib.sha256(out).digest() for out in outs}) for program, outs in results.items()}
        print(f"{name}: {distinct}, packages {len(original)}/{len(target)}, "
              f"only target {sorted(target.keys() - original.keys())}, differing fields {differing}")


if __name__ == "__main__":
    main()
