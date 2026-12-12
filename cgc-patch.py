"""Build-time patches for CodeGraphContext, applied in the Dockerfile.

1. Store full function source: upstream truncates every graph string to 4096
   characters, which cut long functions such as license-checker's `flatten`.
2. Index extensionless Node scripts (`#!...node` first line, e.g.
   `bin/license-checker`) as JavaScript; upstream selects files by suffix only.
3. Store each file's full text as `File.source`; upstream keeps only
   declarations, so top-level statements (a CLI's main logic) and the content
   of README/package.json were unreachable.

Each replacement must match exactly once, so an upstream change fails the build
instead of silently dropping a patch.
"""
import sys
from pathlib import Path

root = Path(sys.argv[1]) / "codegraphcontext" / "tools"

HELPER = '''

def is_node_script(path) -> bool:
    """True for an extensionless file whose first line is a node shebang."""
    if path.suffix:
        return False
    try:
        with open(path, "rb") as fh:
            first = fh.readline(200)
    except OSError:
        return False
    return first.startswith(b"#!") and b"node" in first
'''

PATCHES = [
    ("indexing/sanitize.py",
     "MAX_STR_LEN = 4096",
     "MAX_STR_LEN = 1_000_000"),
    ("indexing/discovery.py",
     "from .constants import DEFAULT_IGNORE_PATTERNS\n",
     "from .constants import DEFAULT_IGNORE_PATTERNS\n" + HELPER),
    ("indexing/discovery.py",
     "(f.suffix in allowed_exts or f.name in _GENERIC_FILENAMES)",
     "(f.suffix in allowed_exts or f.name in _GENERIC_FILENAMES or is_node_script(f))"),
    ("graph_builder.py",
     "        ext = path.suffix\n        if path.name.endswith(\".d.ts\"):",
     "        ext = path.suffix\n"
     "        from .indexing.discovery import is_node_script\n"
     "        if is_node_script(path):\n"
     "            ext = \".js\"\n"
     "        if path.name.endswith(\".d.ts\"):"),
    ("indexing/persistence/writer.py",
     "                SET f.name = $name, f.relative_path = $relative_path, f.is_dependency = $is_dependency,\n"
     "                    f.language = $language\n"
     "            \"\"\",\n"
     "                path=file_path_str,\n",
     "                SET f.name = $name, f.relative_path = $relative_path, f.is_dependency = $is_dependency,\n"
     "                    f.language = $language, f.source = $source\n"
     "            \"\"\",\n"
     "                source=_read_text(file_path_str),\n"
     "                path=file_path_str,\n"),
    ("indexing/persistence/writer.py",
     "                SET f.name = $file_name,\n"
     "                    f.is_dependency = $is_dependency\n"
     "                \"\"\",\n",
     "                SET f.name = $file_name,\n"
     "                    f.is_dependency = $is_dependency, f.source = $source\n"
     "                \"\"\",\n"
     "                source=_read_text(file_path_str),\n"),
    ("indexing/persistence/writer.py",
     "from ..sanitize import MAX_STR_LEN\n",
     "from ..sanitize import MAX_STR_LEN\n\n\n"
     "def _read_text(path):\n"
     "    try:\n"
     "        return Path(path).read_text(encoding=\"utf-8\", errors=\"replace\")\n"
     "    except OSError:\n"
     "        return None\n"),
]

for rel, old, new in PATCHES:
    f = root / rel
    text = f.read_text()
    count = text.count(old)
    if count != 1:
        sys.exit(f"cgc-patch: expected 1 match in {rel}, found {count}: {old!r}")
    f.write_text(text.replace(old, new))
    print(f"cgc-patch: patched {rel}")
