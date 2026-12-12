# CodeGraphContext (CGC) via Docker

Indexiert den Ordner `source/` dieses Repos in eine Graph-Datenbank und macht
den Graphen per CLI oder Browser-UI durchsuchbar.

## Warum Build statt Pull?

Das offizielle Image existiert aktuell nirgends, obwohl die README es bewirbt:

- Docker Hub `codegraphcontext/codegraphcontext` → 0 Tags
- GHCR `ghcr.io/codegraphcontext/codegraphcontext` → 404

Das `Dockerfile` repliziert daher den offiziellen 3-Stufen-Build als
selbstcontainten Build (Source wird beim Bauen aus GitHub geholt, gepinnt auf
den `main`-Commit `e1ec419` = Version 0.6.15, überschreibbar per Build-Arg
`CGC_REF`). Nach `v0.5.7` gibt es keine Git-Tags mehr, nur PyPI-Releases.

Beim Bauen wendet `cgc-patch.py` drei Patches an: Funktions-Sources werden
vollständig gespeichert (upstream kürzt jeden String auf 4096 Zeichen), jeder
`File`-Knoten bekommt seinen kompletten Text als `source`, und
Node-Skripte ohne Dateiendung mit `#!…node`-Zeile (z. B. `bin/license-checker`)
werden als JavaScript indexiert. Passt ein Patch nicht mehr auf den
upstream-Code, bricht der Build ab.

## Start

```bash
# Image bauen und source/ sofort indexieren (einmalig, Blocking)
docker compose up --build

# oder: im Hintergrund, Logs folgen
docker compose up -d --build
docker compose logs -f cgc
```

Beim ersten Start wird `source/` (das license-checker-Submodul) indexiert.
Der Graph liegt persistent im Docker-Volume `cgc-data`.

## CLI-Queries

```bash
# Indexierte Repos anzeigen
docker compose run --rm cgc list

# Analyse (z. B. Aufrufer einer Funktion)
docker compose run --rm cgc analyze callers <funktionsname>

# Free-Text-Query
docker compose run --rm cgc query "<frage>"
```

## Browser-UI (Visualisierung)

```bash
docker compose --profile viz up -d
# öffne http://localhost:8080
```

## MCP-Server (AI-Assistenten)

Der MCP-Server läuft im selben Container und nutzt dasselbe Volume
(`cgc-data`), d. h. er sieht denselben indexierten Graphen wie die CLI:

```bash
# aus dem Repo-Root aufgerufen (Source = ./source)
docker run -i --rm \
  -v "$(pwd)/source:/workspace" \
  -v cgc-data:/home/cgc/.codegraphcontext \
  -e CGC_MODE=mcp \
  cgc:local
```

Wichtig: `-i` (stdin offen für JSON-RPC), kein `-t`.

Für opencode ist der Server bereits in der Projekt-Config `opencode.jsonc`
registriert (Key `codegraphcontext`, startet den Container via `docker run`).
Prüfen mit:

```bash
opencode mcp list
```

Die Config erwartet, dass opencode aus dem Repo-Root gestartet wird (`cwd: "."`,
der Source wird als `./source` gemountet).

## Re-Index / Neustart

```bash
# Bei Änderungen an source/ erneut indexieren
docker compose run --rm cgc index /workspace

# Kompletten Graph zurücksetzen (Volume löschen)
docker compose down -v
```

## Konfiguration

- `CGC_REF`: Git-Ref (Commit-SHA, Tag oder Branch), aus der gebaut wird
  (Default: Commit `e1ec419…`, Version 0.6.15)
- `DEFAULT_DATABASE`: Graph-Backend (Default `falkordb` = eingebettetes
  FalkorDB Lite; Alternativen: `kuzudb`, `neo4j`, `falkordb-remote`)

Beispiel mit anderem Release:

```bash
CGC_REF=v0.5.6 docker compose up -d --build
```

## Abhängigkeiten von `source/` mitindexieren

Die Agenten lesen auch den Code der npm-Bibliotheken (nopt, read-installed,
treeify, spdx-*) über CodeGraphContext. Dafür braucht es zwei lokale Schritte,
die nicht im Repo landen (`source/node_modules/` ist im Submodul ignoriert,
die globale `.cgcignore` liegt im Volume `cgc-data`):

```bash
# 1. Abhängigkeiten exakt nach dem Referenz-Lockfile installieren
W=$(mktemp -d) && cp reference/provenance/runtime-package.json "$W/package.json" \
  && cp reference/provenance/package-lock.json "$W/" \
  && (cd "$W" && npm ci --omit=dev --ignore-scripts --no-audit --no-fund) \
  && mv "$W/node_modules" source/node_modules

# 2. node_modules in der globalen .cgcignore wieder freigeben (nach jedem Volume-Reset)
docker compose run --rm --entrypoint sh cgc -c 'printf "!node_modules/\n!**/node_modules/\n" >> /home/cgc/.codegraphcontext/global/.cgcignore'

docker compose up -d   # neu indexieren
```

`IGNORE_DIRS` ohne `node_modules` ist in `docker-compose.yml` und
`opencode.jsonc` gesetzt; eine lokale `source/.cgcignore` mit denselben
Ausnahmen ist über `info/exclude` des Submoduls vor git verborgen.
