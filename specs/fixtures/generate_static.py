"""Author source-derived compatibility fixtures; NEVER imports/runs source or target.

Expected records are explicit analyst-authored tables. Small render transcriptions
are confined to the flat fixture shapes; this is not a general source emulator.
Run from any cwd. Committed outputs, not this generator, are Builder test oracles.
"""
import hashlib
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
OUT = HERE / "source-derived"
COMMIT = "de6e9a42513aa38a58efc6b202ee5281ed61f486"
PROVENANCE = "source-derived compatibility expectation; NOT executed/authenticated source output"


def write(path, data):
    path = OUT / path
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(data if isinstance(data, bytes) else data.encode("utf-8"))


def jsjson(value):
    return json.dumps(value, ensure_ascii=False, indent=2)


def doc(path, value):
    write(path, jsjson(value) + "\n")


def string(value):
    if value is None:
        return "null"
    if isinstance(value, list):
        return ",".join("" if v is None else string(v) for v in value)
    if isinstance(value, bool):
        return "true" if value else "false"
    return str(value)


def tree_flat(records):
    # treeify@1.1.0's documented Unicode connectors, simple scalar records only.
    lines = []
    keys = list(records)
    for i, key in enumerate(keys):
        last = i == len(keys) - 1
        lines.append(("└─ " if last else "├─ ") + key)
        entries = list(records[key].items())
        for j, (field, value) in enumerate(entries):
            assert not isinstance(value, (dict, list)), "fixture tree is flat only"
            lines.append(("   " if last else "│  ") +
                         ("└─ " if j == len(entries) - 1 else "├─ ") +
                         field + ": " + string(value))
    return "\n".join(lines) + ("\n" if lines else "")


def render(records, mode, fmt=None, prefix=None):
    if mode == "json":
        return jsjson(records) + "\n"
    if mode == "tree":
        return tree_flat(records)
    if mode == "summary":
        counts = {}
        for rec in records.values():
            if rec.get("licenses"):
                key = string(rec["licenses"])
                counts[key] = counts.get(key, 0) + 1
        # Deliberately selected stable-first-appearance tie compatibility rule.
        entries = sorted(counts.items(), key=lambda kv: -kv[1])
        return "".join(("└─ " if i == len(entries)-1 else "├─ ") +
                       k + ": " + str(v) + "\n" for i, (k, v) in enumerate(entries))
    if mode == "csv":
        columns = ["module name"] + (list(fmt) if fmt else ["license", "repository"])
        if prefix:
            columns.insert(0, "component")
        rows = [columns]
        for key, rec in records.items():
            values = ([string(rec[k]) if k in rec else "undefined" for k in fmt]
                      if fmt else [string(rec.get("licenses") or ""), rec.get("repository") or ""])
            rows.append(([prefix] if prefix else []) + [key] + values)
        return "\n".join(",".join('"' + value + '"' for value in row) for row in rows)
    if mode == "markdown":
        lines = []
        for key, rec in records.items():
            repo = rec.get("repository", "undefined")
            if fmt:
                lines.append(" - **[" + key + "](" + repo + ")**")
                lines.extend("    - " + k + ": " +
                             (string(rec[k]) if k in rec else "undefined") for k in fmt)
            else:
                lines.append("[" + key + "](" + repo + ") - " + string(rec.get("licenses", "undefined")))
        return "\n".join(lines) + "\n"  # CLI's own newline, before console.log.
    raise ValueError(mode)


cases = []


def fixture(case_id, records, *, seam="post-scan rendering", options=None,
            fmt=None, prefix=None, modes=None, evidence="lib/index.js:475-591; bin/license-checker:84-104"):
    base = "cases/" + case_id
    options = options or {}
    doc(base + "/input-records.json", records)
    doc(base + "/options.json", options)
    if fmt is not None:
        doc(base + "/custom-format.json", fmt)
    files = {}
    for mode in modes or ["tree", "json", "csv", "markdown", "summary"]:
        report = render(records, mode, fmt, prefix)
        for name, contents in [(mode + ".report", report), (mode + ".stdout", report + "\n"),
                               (mode + ".stderr", "")]:
            rel = base + "/expected/" + name
            write(rel, contents)
            files[name] = {"path": rel, "bytes": len(contents.encode("utf-8")),
                           "sha256": hashlib.sha256(contents.encode("utf-8")).hexdigest()}
    entry = {"id": case_id, "provenance": PROVENANCE, "seam": seam,
             "inputRecords": base + "/input-records.json", "options": base + "/options.json",
             "expectedStatus": 0, "evidence": evidence, "files": files,
             "substitutions": {"<ROOT>": "fresh absolute POSIX fixture root; replace in inputs AND expected bytes before comparison"}}
    if fmt is not None:
        entry["customFormat"] = base + "/custom-format.json"
    cases.append(entry)
    return base


# Hand-derived complete records, in actual assignment/insertion order. These do
# not call a record derivation algorithm; each expected value is an independent
# static assertion against the pinned application source.
expected = [
    {"licenses": "UNLICENSED", "private": True, "path": "<ROOT>"},
    {"licenses": "MIT", "url": "https://author.example", "path": "<ROOT>"},
    {"licenses": "MIT*", "path": "<ROOT>", "licenseFile": "<ROOT>/README.md"},
    {"licenses": "ISC*", "path": "<ROOT>", "licenseFile": "<ROOT>/LICENSE"},
    {"licenses": "MIT", "path": "<ROOT>"},
    {"licenses": "UNLICENSED", "private": "yes", "path": "<ROOT>", "noticeFile": "<ROOT>/NOTICE"},
    {"licenses": "MIT", "path": "<ROOT>"},
    {"licenses": "MIT", "publisher": "Projected Publisher", "path": "<ROOT>"},
    {"licenses": "MIT", "path": "<ROOT>"},
    {"licenses": "MIT", "licenseFile": "<ROOT>/LICENSE", "path": "<ROOT>"},
    {"licenses": "MIT", "licenseText": '"A"\r\nB\rC', "path": "<ROOT>", "licenseFile": "<ROOT>/LICENSE"},
    {"licenses": "MIT", "copyright": "Copyright A. line*", "path": "<ROOT>", "licenseFile": "<ROOT>/LICENSE"},
    {"licenses": "UNKNOWN", "path": "<ROOT>"},
]
probes = json.loads((HERE / "probes/override-probes.json").read_text())
for probe, record in zip(probes["cases"], expected):
    key = probe["normalizedNode"]["name"] + "@" + probe["normalizedNode"]["version"]
    base = fixture(probe["id"], {key: record}, seam="normalized resolver node -> derivation -> final normalization -> rendering",
                   options=probe["options"], fmt=probe["options"].get("customFormat"), evidence=probe["source"])
    doc(base + "/normalized-node.json", probe["normalizedNode"])
    doc(base + "/assertions.json", probe["sourceDerivedAssertions"])
    for name, contents in probe["files"].items():
        write(base + "/input-tree/" + name, contents)
    doc(base + "/tree-manifest.json", {"root": "<ROOT>", "entries": [
        {"path": name, "type": "regular", "contentFile": "input-tree/" + name}
        for name in probe["files"]]})
    cases[-1]["normalizedNode"] = base + "/normalized-node.json"
    cases[-1]["treeManifest"] = base + "/tree-manifest.json"
    cases[-1]["assertions"] = base + "/assertions.json"

fixture("P-001-unknown", {"probe-private@1.0.0": {"licenses": "UNLICENSED", "private": True,
        "dependencyPath": "<ROOT>", "path": "<ROOT>"}}, options={"unknown": True},
        seam="P-001 normalized-node/input-tree, repeat with unknown=true", evidence="lib/index.js:90-92,324-338")
cases[-1]["normalizedNode"] = "cases/P-001/normalized-node.json"
cases[-1]["treeManifest"] = "cases/P-001/tree-manifest.json"
fixture("P-011-csv", {"probe-license-text@1.0.0": {"licenses": "MIT", "licenseText": "'A' B C",
        "path": "<ROOT>", "licenseFile": "<ROOT>/LICENSE"}},
        options={"color": False, "csv": True, "customFormat": {"licenseText": "projected-text", "copyright": False}},
        fmt={"licenseText": "projected-text", "copyright": False},
        seam="P-011 normalized-node/input-tree with original _args.csv=true; sanitize before rendering", evidence="lib/index.js:181-190")
cases[-1]["normalizedNode"] = "cases/P-011/normalized-node.json"
cases[-1]["treeManifest"] = "cases/P-011/tree-manifest.json"

# Five modes crossed with record-changing flags and custom configuration.
simple = {"alpha@1.0.0": {"licenses": "MIT"},
          "guess@1.0.0": {"licenses": "ISC*"},
          "private@1.0.0": {"licenses": "UNLICENSED", "private": True},
          "void@1.0.0": {"licenses": "UNKNOWN"}}
fixture("M-base", simple)
fixture("M-unknown", {k: {**v, "licenses": "UNKNOWN"} if k.startswith("guess") else v
                       for k, v in simple.items()}, options={"unknown": True}, seam="source-derived post-normalization records; assert dependencyPath separately")
fixture("M-onlyunknown", {k: simple[k] for k in ["guess@1.0.0", "void@1.0.0"]}, options={"onlyunknown": True})
fixture("M-private-filter", {k:v for k,v in simple.items() if not v.get("private")}, options={"excludePrivatePackages": True})
fixture("M-whitelist", {"alpha@1.0.0": simple["alpha@1.0.0"]}, options={"packages": "alpha@1.0.0"})
fixture("M-blacklist-replaces", {k:v for k,v in simple.items() if k != "guess@1.0.0"},
        options={"packages": "alpha@1.0.0", "excludePackages": "guess@1.0.0"})
fixture("M-exclude", {k:v for k,v in simple.items() if k != "guess@1.0.0"}, options={"exclude": "ISC"})
fixture("M-relative", {"file@1.0.0": {"licenses": "MIT", "path": "<ROOT>/pkg", "licenseFile": "pkg/LICENSE", "noticeFile": "pkg/NOTICE"}},
        options={"relativeLicensePath": True, "start": "<ROOT>"})
fixture("M-custom-false", {"alpha@1.0.0": {"licenses": "MIT", "description": "fallback"}},
        fmt={"repository": False, "description": "fallback", "licenses": False}, options={"customPath": "<CASE>/custom-format.json"})
fixture("M-component-default", {"alpha@1.0.0": simple["alpha@1.0.0"]}, prefix="component-A", options={"csvComponentPrefix": "component-A"})
fixture("M-component-custom", {"alpha@1.0.0": {"licenses": "MIT", "description": "fallback"}},
        fmt={"description": "fallback"}, prefix="component-A", options={"csvComponentPrefix": "component-A"})
fixture("M-missing-fields", {"foo": {}}, modes=["json", "csv", "markdown", "summary"])
fixture("M-array", {"dual@1": {"licenses": ["MIT", "ISC"]}}, modes=["json", "csv", "markdown", "summary"])
fixture("M-quotes-newlines", {"a@1": {"licenses": "MIT", "description": 'a"b\nc'}}, fmt={"description": ""}, modes=["json", "csv", "markdown"])
fixture("M-empty-after-filter", {}, options={"packages": "absent@1"})
fixture("M-sanitized-text", {"text@1": {"licenses": "MIT", "licenseText": "'A' B C"}},
        options={"csv": True}, fmt={"licenseText": ""}, modes=["json", "csv", "markdown"])
classifier = json.loads((HERE / "recorded/classifier-values.json").read_text())
classifier_records = {"class-%02d@1" % i: {"licenses": c["expected"] or "UNKNOWN"}
                      for i, c in enumerate(classifier["cases"], 1)}
fixture("M-classifier-sentinels", classifier_records,
        seam="render expected post-normalization classifier values; classifier itself tested against unchanged recorded/classifier-values.json",
        evidence="tests/license.js:11-173; lib/license.js:22-83; lib/index.js:328-329")
cases[-1]["classifierValueAssertions"] = "../recorded/classifier-values.json"
for case in cases:
    if case["id"] in ["M-unknown", "M-onlyunknown", "M-private-filter", "M-whitelist", "M-blacklist-replaces", "M-exclude", "M-empty-after-filter"]:
        path = "cases/" + case["id"] + "/selection-input-records.json"
        doc(path, simple)
        case["selectionInputRecords"] = path
        case["selectionContract"] = "apply final-normalization/license-selection portion to these preselection records; compare resulting ordered map to inputRecords, then render; unknown dependencyPath is a separate derivation-stage concern"

# Explicit parser/default expected values; Infinity is tagged, not a JSON number.
doc("parser/manifest.json", {"provenance": PROVENANCE, "source": "lib/args.js:65-91",
    "cases": [
        {"id": "defaults", "argv": ["--no-color"], "cwd": "<ROOT>", "expected": {"color": False, "start": "<ROOT>", "relativeLicensePath": False, "direct": "<Infinity>"}},
        {"id": "direct", "argv": ["--no-color", "--direct"], "cwd": "<ROOT>", "expected": {"color": False, "direct": 0, "start": "<ROOT>", "relativeLicensePath": False}},
        {"id": "structured-color", "argv": ["--color", "--json"], "cwd": "<ROOT>", "expected": {"color": False, "json": True, "start": "<ROOT>", "relativeLicensePath": False, "direct": "<Infinity>"}},
        {"id": "paths", "argv": ["--no-color", "--start", "relative-start", "--out", "nested/report", "--relativeLicensePath"], "cwd": "<ROOT>", "expected": {"color": False, "start": "relative-start", "out": "<ROOT>/nested/report", "relativeLicensePath": True, "direct": "<Infinity>"}},
        {"id": "repeated-defaults", "inputOptions": {"color": False, "start": "<ROOT>", "direct": 0}, "expected": {"color": False, "start": "<ROOT>", "direct": "<Infinity>", "relativeLicensePath": False}}
    ], "comparison": "typed field assertions, exact option presence; <Infinity> means positive infinity internal depth, not literal CLI string"})

# Fixed ANSI sequence profile; global styling enabled independently from args.
doc("color/manifest.json", {"provenance": PROVENANCE, "source": "bin/license-checker:74-81; lib/index.js:318-338; chalk@2.4.1",
    "cases": [
        {"id": "disabled-global-same-key-delete", "inputRecords": {"a@1": {"licenses": "MIT"}}, "args": {"color": True}, "globalChalkEnabled": False, "expectedRecords": {}},
        {"id": "normal-key", "inputRecords": {"a@1": {"licenses": "MIT"}}, "args": {"color": True}, "globalChalkEnabled": True, "expectedRecords": {"\u001b[34ma\u001b[39m\u001b[2m@\u001b[22m\u001b[32m1\u001b[39m": {"licenses": "MIT"}}},
        {"id": "scoped-key", "inputRecords": {"@s/p@1": {"licenses": "MIT"}}, "args": {"color": True}, "globalChalkEnabled": True, "expectedKeySegments": ["", "@", "s/p"], "trueVersionDiscarded": True}
    ], "limitation": "exact ANSI expectations only selected style profile, not terminal detection/decorations; scoped empty-style rendering must follow chosen chalk profile"})

# Small real installed tree, independent of normalized-node seams. Root/dep
# metadata avoid author/repository/readme normalization ambiguity.
installed = {
    "package.json": {"name": "app", "version": "1.0.0", "license": "MIT", "dependencies": {"dep": "1.0.0"}},
    "node_modules/dep/package.json": {"name": "dep", "version": "1.0.0", "license": "ISC"},
    "node_modules/extra/package.json": {"name": "extra", "version": "1.0.0", "license": "GPL-2.0"},
}
for name, contents in installed.items():
    doc("installed/basic/" + name, contents)
all_records = {"app@1.0.0": {"licenses": "MIT", "path": "<ROOT>"},
               "dep@1.0.0": {"licenses": "ISC", "path": "<ROOT>/node_modules/dep"},
               "extra@1.0.0": {"licenses": "GPL-2.0", "path": "<ROOT>/node_modules/extra"}}
for profile, opts, keys in [
    ("all", {}, list(all_records)),
    ("production", {"production": True}, ["app@1.0.0", "dep@1.0.0"]),
    ("development", {"development": True}, ["app@1.0.0", "extra@1.0.0"]),
    ("both", {"production": True, "development": True}, ["app@1.0.0"]),
    ("direct", {"direct": True}, list(all_records)),
]:
    fixture("I-" + profile, {k:all_records[k] for k in keys}, seam="installed/basic tree -> selected read-installed@4.0.3 compatibility contract -> scan", options={"start": "<ROOT>", **opts})
    cases[-1]["installedTree"] = "installed/basic"

# Fixed diagnostics/early exits: literal transcription, no Node stack guessing.
source_bin = (HERE.parents[1] / "source/bin/license-checker").read_text()
usage_lines = []
in_usage = False
for line in source_bin.splitlines():
    if "var usage = [" in line:
        in_usage = True
    elif in_usage and "];" in line:
        break
    elif in_usage:
        usage_lines.append(line.strip().rstrip(",")[1:-1])
diagnostics = [
    ("D-help", ["--help"], "license-checker@25.0.1\n" + "\n".join(usage_lines) + " \n\n", 0),
    ("D-version", ["--version"], "25.0.1\n", 1),
    ("D-conflict", ["--failOn", "MIT", "--onlyAllow", "ISC"], "--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n", 1),
    ("D-failOn", ["--failOn", "MIT"], 'Found license defined by the --failOn flag: "MIT". Exiting.\n', 1),
    ("D-onlyAllow", ["--onlyAllow", "ISC"], 'Package "alpha@1.0.0" is licensed under "MIT" which is not permitted by the --onlyAllow flag. Exiting.\n', 1),
    ("D-missing-export", ["--files", "<DEST>"], "no license file found for: alpha@1.0.0\n", 0),
]
for ident, argv, stderr, status in diagnostics:
    base = "diagnostics/" + ident
    write(base + "/stdout", "")
    write(base + "/stderr", stderr)
    doc(base + "/manifest.json", {"id": ident, "provenance": PROVENANCE, "argv": argv,
        "seam": "early CLI" if ident in ["D-help", "D-version", "D-conflict"] else "policy/export on alpha@1.0.0 record licenses=MIT; no licenseFile",
        "expectedStatus": status, "stdout": "stdout", "stderr": "stderr", "source": "bin/license-checker:17-63; lib/index.js:426-452,610-627"})

# Export is byte copying, not text normalization; scoped names create a directory.
export_bytes = b'"raw"\r\n\x00\xff\n'
write("exports/input/LICENSE.bin", export_bytes)
write("exports/expected/@scope/pkg@1.0.0-LICENSE.txt", export_bytes)
doc("exports/manifest.json", {"provenance": PROVENANCE, "records": {"@scope/pkg@1.0.0": {"licenses": "MIT", "licenseFile": "<CASE>/input/LICENSE.bin"}},
    "options": {"files": "<DEST>", "out": "<IGNORED>"}, "expectedStdout": "", "expectedStderr": "", "expectedStatus": 0,
    "expectedFiles": ["@scope/pkg@1.0.0-LICENSE.txt"], "expectedAbsent": ["<IGNORED>"], "source": "lib/index.js:610-627; bin/license-checker:96-104"})

doc("manifest.json", {"schemaVersion": 1, "sourceCommit": COMMIT, "provenance": PROVENANCE,
    "profile": "static-compat-v1", "sourceExecuted": False, "targetUsedToGenerateExpected": False,
    "environment": {"platform": "POSIX", "tty": False, "color": False, "DEBUG": "", "cwd": "<ROOT>"},
    "newlineContract": "*.report is CLI formattedOutput written raw by --out; *.stdout is same plus console LF; no trim/line normalization",
    "caseCount": len(cases), "cases": cases})
coverage = {
    "production": ["I-production", "hoist/link/peer/optional graph contract remains structural assertions"],
    "development": ["I-development", "complex root/link dev reachability lacks byte fixture"],
    "json": ["all cases/*.json.report", "special JS integer keys/surrogates not fixture-covered"],
    "csv": ["all cases/*.csv.report", "quote/newline nonescaping tested in M-quotes-newlines"],
    "csvComponentPrefix": ["M-component-default, M-component-custom", "none for selected scalar inputs"],
    "markdown": ["all cases/*.markdown.report", "no escaping deliberately preserved"],
    "out": ["all *.report contrasted with *.stdout", "mkdir/write failure errno bytes compatible only"],
    "unknown": ["P-001-unknown, M-unknown", "dependencyPath tested at P derivation seam separately from M selection"],
    "onlyunknown": ["M-onlyunknown", "array exact-index semantics require additional structural assertions"],
    "version": ["diagnostics/D-version", "alias -v parser assertion required"],
    "color": ["color/manifest.json", "automatic terminal/env detection and complete ANSI reports not byte-guaranteed"],
    "start": ["I-all, parser/manifest.json paths", "path spelling/symlink normalization compatible contract"],
    "help": ["diagnostics/D-help", "alias -h and help-before-version dispatch assertion required"],
    "relativeLicensePath": ["M-relative", "basePath calculation structural assertion required"],
    "exclude": ["M-exclude", "full SPDX correction/satisfaction, invalid input fatal order structural assertions; no stack golden"],
    "customPath": ["M-custom-false/custom-format.json", "path priority, invalid JSON error-as-value and null/scalar branches structural assertions"],
    "customFormat": ["P configs, M-custom-false, M-quotes-newlines", "CLI object schema nopt malformed shape compatible only"],
    "files": ["exports/manifest.json, diagnostics/D-missing-export", "cwd-relative source read/IO failure structural assertions required"],
    "summary": ["all summary.report", "stable first-appearance ties deliberately selected, not historical runtime assertion"],
    "failOn": ["diagnostics/D-failOn, diagnostics/D-conflict", "comma-warning and array-vs-string membership additional assertions"],
    "onlyAllow": ["diagnostics/D-onlyAllow, diagnostics/D-conflict", "substring/member distinction and callable failOn priority additional assertions"],
    "direct": ["I-direct, parser direct/repeated-defaults", "deeper depth/hoisted logical resolution no complete byte fixture"],
    "packages": ["M-whitelist, M-blacklist-replaces", "literal semicolon/no trim source rule"],
    "excludePackages": ["M-blacklist-replaces", "none for selected records"],
    "excludePrivatePackages": ["M-private-filter", "projected truthy private derivation in P-006"],
}
doc("coverage.json", {"provenance": PROVENANCE, "flags": {
    name: {"fixtures": pair[0], "limitationsOrAdditionalAssertions": pair[1], "conformance": "compatible"}
    for name, pair in coverage.items()},
    "runtimeLimitations": ["No authenticated original outputs or runtime/dependency pin", "No source/target installation or execution during fixture authoring", "DEBUG decorations, Node exception formatting, filesystem ordering/errno, nested tree rendering and full transitive SPDX/normalizer behavior are not authenticated byte cells"],
    "requiredBuilderRule": "Test committed deterministic bytes plus structural assertions for all limited surfaces; do not omit functionality or generate expected values from target"})
print("Generated", len(cases), "source-derived report cases; source/target never executed")
