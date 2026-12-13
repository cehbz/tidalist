# Architecture

The domain model is in [DESIGN.md](../DESIGN.md). Two executables share the name `tidalist`:

- **The Go binary** (`cmd/tidalist`): the catalog and curate side. A single
  cobra binary of JSON-in/JSON-out subcommands, designed to be composed by an
  LLM agent:

  | subcommand | purpose |
  |---|---|
  | `resolve-artist` | artist name → ranked MusicBrainz candidates |
  | `resolve-work` | work (composition) name → ranked candidates |
  | `resolve-performance` | classical item → federated performance (MB + Discogs) |
  | `find-recording` | ranked recording candidates (by title, or by `--work`) |
  | `find-album` | ranked album candidates (MusicBrainz + Discogs peers) |
  | `find-by-attributes` | Discogs masters by style/genre/year (no title needed) |
  | `tracklist` | canonical tracklist (`--rg` MBID or `--master` Discogs id) |
  | `album-editions` | an album's editions |
  | `lint-intent` | validate and canonicalize an intent markdown file |
  | `materialize-golden` | selections JSON → golden master + curate report |

  Every query tool returns ranked candidates carrying a `match` object of
  independent signals (`fts_rank`, `artist_confirmed`, `isrc_exact`,
  `title_distance`, `year_match`) rather than one conflated score, so the agent
  can see *why* a candidate matches. Credits pass as repeated
  `--credit role:name[:k=v,…]` flags.

  Go packages: `core` (domain types), `catalog` (mirror queries), `intent`
  (markdown parse/lint), `curate` (golden materialization),
  `internal/mirrorfixture` (offline test fixtures).

- **The Python package** (`src/tidalist/`): the render side, kept in Python
  because the Tidal client library (`tidalapi`) is Python-only:

  ```
  src/tidalist/
    core/       domain: album, recording, golden, fidelity, render, diff, sync, spec
    metadata/   local-mirror MetadataProvider adapters (MusicBrainz, Discogs)
    render/     Renderer adapters: tidal
    tidal/      Tidal Platform adapter + OAuth session
    nl/         the intent-JSON contract (parse_intent)
    cli.py      verbs: curate, review, render, publish, diff, sync, run
  ```

  Ports and adapters around an I/O-free core of frozen value objects; provider
  and Tidal wire shapes never leak into `core/`.

**The catalog is two local SQLite mirrors, not APIs.** Full MusicBrainz and
Discogs mirrors (built by the sibling projects
[cehbz/musicbrainz](https://github.com/cehbz/musicbrainz) and
[cehbz/discogs](https://github.com/cehbz/discogs)) are attached into one
connection, with FTS5 search: no network, no rate limits. Cross-source
agreement on a performance is correlated through the materialized MB→Discogs
artist-id bridge.

**Render distance.** The facets summed to score a platform candidate against a
golden item are identity (ISRC-exact, else title/artist/duration closeness),
edition (distance from the canonical tracklist) and performance (studio/live),
in `src/tidalist/core/fidelity.py`; an album assembled track by track reports
its shortfall as an `album-source` compromise.
