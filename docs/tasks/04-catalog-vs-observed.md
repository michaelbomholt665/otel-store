# Plan 04: Known definitions and observed telemetry

**Goal:** Look up standard definitions offline, and show where received metrics differ from them, without changing or hiding what was received.

**Requirements:** [UPGRADES section 4](../otel/UPGRADES.md#4-separate-known-definitions-from-observed-telemetry)

**Maps:** [OTel reference](../codebase-map/otel-reference-map.md), [storage](../codebase-map/storage-map.md)

**Depends on:** [plan 03](03-native-metrics.md) for `metrics list`. Phase 1 can start earlier.

**Architecture:** A generated JSON snapshot is embedded in the binary by `internal/catalog`. `catalog search` reads it without a server. The server uses the same package to annotate `metrics list`.

## Assumptions

- The catalog covers metrics, spans and events, as the current appendix does. Attribute definitions are not included.
- Received data is stored exactly as in plan 03. This plan adds no ingest rule and no migration.
- The appendix has 113 deprecated names and no replacement for any of them (F-OTELREF-2). Alias lookup needs another source.

## Decision

**D5: Where does the catalog come from?**

- **O1 (recommended, assumed below):** Generate it from the three registries at pinned commits. This gives replacements, full descriptions and reproducible provenance. Regenerating needs network access. Lookup does not.
- **O2:** Parse the current appendix once and commit the result. This is faster, but every deprecated name reports `replacement unknown`, 70 descriptions stay cut off and the source commit is unknown.
- **O3:** Use O2 now and add a hand-written replacement table for the names that matter. Someone must maintain it.

## Shape comparison

| Catalog instrument | Matching received shape |
|---|---|
| counter | Sum, monotonic |
| updowncounter | Sum, not monotonic |
| gauge | Gauge |
| histogram | Histogram or exponential histogram |

Compare the unit as an exact string. A difference is information, not an error.

## Review focus

- A catalog entry never appears as an observed row.
- A deprecated and a current name are never added together.
- The normal build and tests need no network.

## Steps

### 1. Generate the snapshot

- [ ] Read the registry YAML at the chosen commits and write down how deprecation and replacement are expressed there. Do this before writing the parser, because the format was not checked for this plan.
- [ ] Add a generator in its own module, `tools/catalog/`, so its YAML dependency stays out of the main `go.mod`. It takes three local checkouts and writes `internal/catalog/catalog.json`, sorted by kind and name.
- [ ] Record repository, commit and generation date per registry in the file. Store name, kind, instrument, unit, span kind, stability, description, deprecated flag and replacement. Use null when the registry gives no replacement. Never guess one from a similar name.
- [ ] Add `task catalog:gen`. Do not add it to `task check`. → verify: two runs on the same commits give identical files.
- [ ] Compare the counts with the appendix: 505 metrics, 44 spans, 31 events, 113 deprecated. → verify: every difference is explained by a newer commit or fixed.

### 2. Look up definitions

- [ ] Add `internal/catalog/catalog.go` with the embedded file, an exact lookup and a literal case-insensitive search over name and description. → verify: a test loads the file, and names are unique per kind.
- [ ] Add `ots catalog search TEXT` with `--kind metric|span|event`, `--limit` and `--cursor`. It runs without a server. Exact name matches come first, then order by kind and name. Bind the cursor to text, kind and limit.
- [ ] End `--ai` output with a completion record of kind `catalog` that has no project or time bounds. Its `source` holds the registry commits. Add the evidence code `CatalogDefinitionsOnly`. → verify: a definition that was never sent is found here and is absent from `metrics list`.

### 3. Annotate observed metrics

- [ ] Add a `catalog` object to `metrics list` rows: `status` (`stable`, `release_candidate`, `development`, `deprecated` or `unknown`), `replacement`, and `mismatches` with field, expected and received. Keep the received name, unit and type unchanged. → verify: `http.server.request.duration` sent in `ms` reports expected `s` and received `ms`.
- [ ] Add `metrics list --name NAME`. It returns rows for the exact name and for its deprecated or replacement names. Each keeps its own row and counts, with `alias_of` set when the name differs from the request. Bind `name` to the cursor. → verify: old and new names sent together give two rows, and neither count includes the other.
- [ ] Keep `metrics points NAME` exact. It never follows an alias.

### 4. Check that stored attributes can be filtered fast enough

Identity, timing, status and correlation fields are already columns after plans 02 and 03. Other attributes are reachable with `--attr`.

- [ ] Fill a temporary store with 100,000 spans of 12 attributes and time `traces list --attr span:string:http.route=/x --last 1h`. → verify: under 1 second. If it is slower, promote only the attribute that was measured and record the numbers in the change.

### 5. Verify and document

- [ ] Test the section 4 check end to end: an unknown metric, a deprecated name and a catalog entry that was never sent.
- [ ] Document `catalog search`, the `catalog` object and `task catalog:gen` in `README.md`. Point the appendix header to the generated file as the current source.
- [ ] Run `go test ./...`, `go vet ./...` and `task check`. Tick only verified items.

## Done when

- A custom metric is stored, listed as `unknown` and read back unchanged.
- A deprecated name shows its replacement, or null when the registry has none.
- `metrics list` never contains a name that was not received in the window.
