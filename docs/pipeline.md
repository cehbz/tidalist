# Running the pipeline

## Stages

```
source ──interpret──▶ intent.md ──curate──▶ selections.json ──materialize──▶ golden.json ──render──▶ playlist
        (LLM)                    (LLM + catalog CLI)         (Go, deterministic)          (Python, Tidal)
```

The pipeline puts an LLM exactly where judgment is needed and nowhere else.
Deciding that "Kempff & Krips & London Symphony Orchestra" means a soloist, a
conductor, and an orchestra, or which of seven catalog candidates the intent
means, requires judgment; everything mechanical (querying, field
materialization, distance scoring, playlist writes) is deterministic code.

1. **interpret**: an LLM reads the source and writes an **intent**: a markdown
   file with one heading per item and role-tagged credit lines. The intent is
   the only artifact a human edits; everything downstream is derived from it.
   The procedure is specified in [INTERPRET.md](../INTERPRET.md); the only code in
   the loop is `tidalist lint-intent`.
2. **curate**: an LLM resolves each intent item to catalog identities using the
   Go catalog CLI against local MusicBrainz and Discogs mirrors, and records its
   picks in a **selections JSON**. `tidalist materialize-golden` then builds the
   golden master from the mirrors and emits a curate report. The protocol is
   specified in [CURATE.md](../CURATE.md); the only code in the loop is
   `materialize-golden`.
3. **render**: the Python tool maps each golden entry to playable Tidal items,
   creates or syncs the playlist, and reports gaps and compromises.

The golden JSON is the seam between the stages; its rules are in
[DESIGN.md](../DESIGN.md).

## 1. Interpret: source → `intent.md`

An LLM agent following [INTERPRET.md](../INTERPRET.md) reads the source (a URL, a
saved page, a brief, or a list) and writes the intent: an `# H1` playlist name,
an optional `Brief:` line of playlist-wide criteria, then one `## Title · kind`
section per item (`kind ∈ {album, recording}`) with `- role: name` bullets.

```markdown
# Steve Winwood — a career thread
Brief: studio; no-compilation; performed-by: Steve Winwood

## John Barleycorn Must Die · album
- artist: Traffic

## Higher Love · recording
- artist: Steve Winwood
```

A classical item carries the full decomposed credit set, plus any edition cues:

```markdown
## Schumann: Concerto in A minor, Op. 54 · recording
- composer: Robert Schumann
- conductor: Josef Krips
- soloist: Wilhelm Kempff (piano)
- orchestra: London Symphony Orchestra
- work: Concerto in A minor, Op. 54
- year: 1953
- note: Kempff & Krips & London Symphony Orchestra (1953)
```

Lint validates the structure and the role/criteria vocabulary and normalizes
the file in place:

```bash
tidalist lint-intent --write intent.md
```

Worked examples, including a descriptor brief ("dark gothic post-punk") whose
candidate set is *generated* rather than extracted, are under [examples/](../examples/).

## 2. Curate: `intent.md` → `selections.json` → `golden.json`

An LLM agent following [CURATE.md](../CURATE.md) resolves each item with the
catalog tools. A non-classical album:

```bash
tidalist find-album --title "John Barleycorn Must Die" --credit artist:Traffic
```

```json
{"candidates": [
  {"mbid": "3770d5ce-e0e1-3389-9acf-cd38f0722baf", "discogs_master_id": 69017,
   "title": "John Barleycorn Must Die",
   "credits": [{"role": "artist", "name": "Traffic"}], "year": 1970,
   "sources": ["musicbrainz"],
   "match": {"artist_confirmed": true, "title_distance": 0}},
  {"discogs_master_id": 69017, "title": "John Barleycorn Must Die",
   "credits": [{"role": "artist", "name": "Traffic"}], "year": 1970,
   "styles": ["Rock", "Folk Rock", "Blues Rock", "Prog Rock"], "track_count": 6,
   "sources": ["discogs"],
   "match": {"artist_confirmed": true, "title_distance": 0}}
]}
```

A classical item, resolved as a performance (`--mb-only` skips the slower
Discogs cross-source pass):

```bash
tidalist resolve-performance --mb-only \
  --work "Missa Papae Marcelli" \
  --credit composer:"Giovanni Pierluigi da Palestrina" \
  --credit conductor:"Peter Phillips" \
  --credit orchestra:"The Tallis Scholars"
```

```json
{"outcome": "candidates",
 "performances": [
   {"work": {"mbid": "15e9d772-6411-4063-9bfa-1fbdd3dd4de5",
             "name": "Missa Papae Marcelli",
             "composers": ["Giovanni Pierluigi da Palestrina"]},
    "recordings": [
      {"mbid": "08de755d-…", "title": "Missa Papae Marcelli: I. Kyrie", "duration_s": 289},
      {"mbid": "084244c4-…", "title": "Missa Papae Marcelli: II. Gloria", "duration_s": 375}
    ],
    "matched_credits": [{"role": "conductor", "name": "Peter Phillips"}],
    "first_year": 1980,
    "rg_mbid": "6eff5497-8f42-3f81-b1cd-c8cca32ce523",
    "rg_title": "Allegri: Miserere / Palestrina: Missa Papae Marcelli / …",
    "sources": ["musicbrainz"],
    "confidence": "medium"},
   …
 ]}
```

`outcome` is `captured` (one performance, full credit set matched),
`candidates` (pick by year/label cues), or `absent`. Each pick, or recorded
absence, becomes one entry in the selections JSON:

```json
{
  "name": "Scaruffi's Best Classical Recordings",
  "brief": {"criteria": []},
  "selections": [
    {"kind": "album",
     "rg_mbid": "8ec74528-b1d4-3bbb-8990-87b7ff9e24c3",
     "provenance": {"source": "scaruffi-classical", "note": "Sequentia Ensemble (1995)"},
     "marginal": "matched RG has first_year 1997 vs. the cue year 1995 (2-year gap)"},
    {"kind": "track",
     "recording_mbid": "…",
     "provenance": {"source": "…", "note": "…"}},
    {"kind": "album",
     "artist": "Masaaki Suzuki", "title": "Bach: Organ Works",
     "provenance": {"source": "scaruffi-classical", "note": "Masaaki Suzuki (BIS)"},
     "marginal": "absent: tried resolve-performance and find-album title variants …"}
  ]
}
```

`rg_mbid` (album) or `recording_mbid` (track) is the identity; an entry with
neither is an **absent** selection carrying a best-guess artist/title stub and a
`marginal` note recording what was tried. `marginal` is written whenever the
pick isn't the unadorned first try. Note the kind word is `track` in JSON
(`recording` in intent markdown), and criteria spell `not_live`/
`not_compilation` in JSON (`no-live`/`no-compilation` in intent markdown).

One deterministic run then materializes the golden master and the curate
report:

```bash
tidalist materialize-golden selections.json \
  -o golden.json --report report.json --report-md report.md
```

A golden album entry: identity, credits, canonical tracklist, and the
admission verdict, everything render needs:

```json
{"kind": "album",
 "mbid": "8ec74528-b1d4-3bbb-8990-87b7ff9e24c3",
 "artist": "Hildegard von Bingen, Sequentia",
 "title": "O Jerusalem",
 "year": 1997,
 "traits": [],
 "tracklist": [
   {"position": 1, "title": "Symphonia armonie celestium revelationem: O Jerusalem …",
    "mbid": "744a2781-…", "duration_s": 626},
   {"position": 2, "title": "… Quia felix pueritia …", "mbid": "1a41b459-…", "duration_s": 327}
 ],
 "sources": ["musicbrainz"],
 "credits": [
   {"artist": "Hildegard von Bingen", "role": "artist"},
   {"artist": "Sequentia", "role": "soloist"}
 ],
 "provenance": {"source": "scaruffi-classical", "note": "Sequentia Ensemble (1995)"},
 "verdict": {"admitted": true, "violations": []}}
```

A track entry carries `mbid`/`isrc`/`performance`/`credits` instead of a
tracklist. An absent selection becomes a rejected-but-reviewable entry
(`"admitted": false`, violation `"no album found"`).
A criterion that cannot be checked against the sources admits the entry and
lists it under `unverifiable` in the report rather than failing it silently.
The curate report is one item per selection:

```json
{"index": 0, "kind": "album", "id": "8ec74528-b1d4-3bbb-8990-87b7ff9e24c3",
 "note": "Sequentia Ensemble (1995)", "disposition": "resolved", "admitted": true,
 "marginal": "matched RG has first_year 1997 vs. the cue year 1995 (2-year gap)"}
```

## 3. Render: `golden.json` → Tidal

The Python verbs operate on the golden file:

```bash
uv run tidalist review golden.json    # print entries and verdicts
uv run tidalist render golden.json    # resolve onto Tidal, no writes
uv run tidalist publish golden.json   # resolve and create the playlist
```

`review` and `render` print per-entry status lines:

```
Scaruffi's Best Classical Recordings — 267 entries, 233 admitted
  ✓ Hildegard von Bingen, Sequentia — O Jerusalem  [1997]
  ✗ Masaaki Suzuki — Bach: Organ Works  — no album found

My Playlist — 8 resolved, 1 gap
  ✓ Traffic — John Barleycorn Must Die → 6 tracks
  ✓ Steve Winwood — Higher Love → 77646437  [isrc]
  ✗ Blind Faith — Presence of the Lord  — gap (no platform match)
```

For long runs and for diff/sync, `scripts/render_dump.py` renders read-only and
writes one JSON line per entry (crash-safe, resumable):

```bash
uv run python scripts/render_dump.py golden.json rendering.jsonl
```

```json
{"index": 7,
 "golden": {"kind": "album", "title": "Odes for St Cecilia's Day / Music for Queen Mary",
            "admitted": true, "artist": "Henry Purcell, The Taverner Choir, …",
            "mbid": "ade4bab9-…", "tracks": 21,
            "note": "Parrott & Taverner Consort (1985 & 1988)"},
 "items": [{"ref": "1379785", "title": "March and Canzona for Queen Mary's Funeral, Z. 860: March",
            "artists": ["Andrew Parrott", "Taverner Players"],
            "isrc": "GBAYC8801516", "quality": "isrc"}],
 "compromises": [{"facet": "album-source", "desired": "original album",
                  "used": "assembled 3/21 tracks",
                  "note": "album unavailable; assembled 3/21 tracks … (missing positions: 1, 2, …)"}],
 "gap": false}
```

`diff` compares a rendering against an existing platform playlist; `sync`
reconciles the rendering into it (additive; dry-run unless `--apply`; removals
only with `--prune --apply`):

```bash
uv run tidalist diff rendering.jsonl --playlist-id <id> --report report.json --json delta.json
uv run tidalist sync rendering.jsonl --playlist-id <id>            # prints the plan, writes nothing
uv run tidalist sync rendering.jsonl --playlist-id <id> --apply    # executes the plan
```

`diff` prints a markdown delta report (counts, per-entry status for non-matched
entries, existing tracks no entry claims); `sync` prints the plan, opening with
a `DRY RUN` banner unless `--apply` is given. `--existing snapshot.json` on
either verb substitutes an offline playlist snapshot for the live fetch.

## Direct intent-JSON front end

The Python tool also accepts an intent JSON directly (no LLM stages), useful
for hand-written or programmatic playlists:

```bash
uv run tidalist curate intent.json -o golden.json   # discover + judge via the mirrors
uv run tidalist run intent.json -o golden.json      # curate → render → publish
```

```json
{"name": "Steve Winwood — Albums & Classics",
 "brief": {"criteria": [{"type": "not_compilation"}]},
 "candidates": [
   {"artist": "Traffic", "title": "John Barleycorn Must Die", "kind": "album"},
   {"artist": "Steve Winwood", "title": "Higher Love", "kind": "track",
    "criteria": [{"type": "performed_by", "artist": "Steve Winwood"}],
    "edition": {"markers": ["steven wilson"], "prefer_original": true}}
 ]}
```

## Credits

Recommendations by Piero Scaruffi (scaruffi.com); metadata from MusicBrainz and
Discogs; streaming via Tidal.
