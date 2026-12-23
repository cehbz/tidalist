# TODO

Active work only. Completed work is in git history; architecture/design in `docs/superpowers/`.

## Redesign (2026-06): intent → curate → render, Go reimplementation

Specs (gitignored): `docs/superpowers/specs/2026-06-28-intent-curate-render-design.md` (overall) + `2026-06-28-cli-grammar-intent-schema-design.md` (CLI grammar + intent markdown). Work is on the unmerged `slice1-credit-set-model` branch (git log is the record). The full pipeline runs end-to-end unattended (2026-07-02 measured run: `docs/superpowers/runs/2026-07-02-scaruffi-e2e/RUN.md`). **Slices 1–6 complete** (render rename, `diff`/`sync` productized dry-run-validated live, descriptor discovery 4A+4B shipped 2026-07-03).

- [5 sm, rated 2026-12-23] Apply the Scaruffi sync plan: `tidalist sync … --apply` (additive; 1,972 additions, 0 removals; from the 2026-07-04 full re-render with the shipped render mechanisms — `docs/superpowers/runs/2026-07-04-render-search-quality/delta-final.json` supersedes the 2026-07-03 1,715-addition plan) — user decision, not agent-initiated.

### Performance resolution — open follow-ups

**Decision (2026-07-02): keep the existing GM model (`Album | Recording`).** The Work/Performance core-model collapse and the unified derived DB were considered and deferred (not declined; the questions could not be settled now). Scaruffi items are Album entries; Winwood is a Recording with a loose spec (`studio`, prefer earliest performance and release, no pin).
- [1 lg, rated 2026-12-23] **Candidate-generation coverage residual.** Candidates are (master, credited release) pairs from the performer intersection: a constraint credited only on releases *outside* the credited release of a master is missed, and masterless Discogs releases are not candidates (the primitive's unit is the master). Full credit-anywhere at scale stays build-time-concordance scope.
- [1 med, rated 2026-12-23, blocked: revisit only if needed] Intersection semantics trade recorded: partial-credit Discogs albums (orchestra not separately credited) aren't candidates → those performances stay MB-only Medium. Revisit only if real Medium admissions prove to need the partial-credit High path.
- [2 epic, rated 2026-12-23, blocked: deferred until a consumer needs it] **Explicit Work/Performance domain model** (first-class `core` entities) — **DEFERRED 2026-07-02: keeping `Album | Recording`; revisit if a consumer needs it.** Hierarchy: **Work** (owns composer, composed-year, and recursively movement sub-Works — NOT tracks) → **Performance** (a performance OF a Work by performers; owns the forces conductor/orchestra/soloist/chorus + the pop "artist", and performed-year; is NOT a Work) → **Album** (a collection of Performances — usually 1, sometimes several; owns album/session credits: producer/engineer/mixer/mastering) → **Release/Edition** (a publication of an Album; owns label/catno/format/country/release-year + the tracklist; a Track is a Release-level slot; 1 Album → many Releases). Two payoffs it delivers: (1) **three distinct years** — composed / performed / released — so "discriminate performances by first-release date, not reissue year" = use `Performance.performed` (≈ earliest Release year), never a later Release's year; (2) the **role vocabulary partitions onto owners** (composer→Work; forces→Performance; production→Album) instead of one flat `core.Credits` bag. Reconstructed from mirror evidence at the provider boundary (neither DB models Work first-class), clean in `core`. Revisits the "Work is a discovery input, not stored" decision (made before performance-resolution existed). Open: does `Performance` subsume today's `Recording` golden unit (→ golden = `Performance | Album`)? name for a Work's components (Movement = a sub-Work)? Home: the slice-4 curate boundary (where golden units get stored); modelling it makes the grain-check *structural* (manipulate `Performance`, can't slip to track rows). (Deletable elaboration: `docs/superpowers/specs/2026-07-01-domain-model-work-performance.md`.)
- [1 lg, rated 2026-12-23] Build-time materialised concordance table (corpus-scale batch): the query path resolves on-the-fly via the `artist.discogs_artist_id` bridge, so this is a scale optimisation. Trigger: resolving a whole Scaruffi corpus at once; the *right* home for Discogs work-group reconstruction. Refresh tied to the mirror rebuild. (2026-07-02: the discussed generalization, a full domain-model-shaped derived DB fusing MB+Discogs with per-field provenance, is the same idea at larger scope; deferred with the domain model.)
### Classical resolution — open refinements
- [1 med, rated 2026-12-23] **Same-composer sibling works are flagged, not discriminated**: a `performer-fallback` (or ambiguous) resolution can land on a sibling (Matthäus/Johannes); arcs cannot discriminate same-composer same-form works, so the mandatory cross-check in `CURATE.md` (keyed on `work_resolution`/warnings) is the control. A deterministic discriminator (prefix-stemmed distinctive tokens with the full must-pass/must-reject matrix) stays open only if flagged-weak proves insufficient in practice.
### Render search quality — residual (mechanisms shipped 2026-07-04)
The four 2026-07-03 mechanisms (fold, credit variants, anchor generation, VA survivor) plus the track-fallback verification gate and the composer-conditioned `work_alias` harvest are shipped; full-corpus re-render measured 24/41 prior gaps converted, zero weak-quality items, 34 honest gaps (`docs/superpowers/runs/2026-07-04-render-search-quality/RUN.md`). Remaining, by mechanism:
- [2 lg, rated 2026-12-23] **Title-variant materialization** (German↔English work wording: "Symphonie Nr. 7" vs "Symphony No. 7", indices 78/20/24/34-class): harvest `work_alias` *title* forms at materialize time — requires resolving each album's work-group at curate; the known next mechanism if the German-wording class dominates the 34-gap residual. Leading collector-prefix titles (index 24) have no generic rule; candidate: composer-led-title anchor or LLM rephrase.
- [1 sm, rated 2026-12-23] **Anchor-budget tuning bucket**: `_credit_forms` dedups by `casefold` not `_fold` (fold-equal punctuation variants burn cap slots); the `_MAX_CREDIT_QUERIES` cap applies before yield-time dedup (same person as conductor+artist burns two slots); only the first composer credit joins two-credit combos (two-composer couplings miss the second). No measured starvation on this corpus — tune together when the residual warrants.
- [1 sm, rated 2026-12-23] Go `core.NormalizeName` omits U+2010 (the GM carries it, e.g. "Yo‐Yo Ma"); the Python render fold compensates. Add U+2010 to `punctuationFolder` and re-run the Go credit-match live gate if a curate-side match ever misses on it.
- [1 sm, rated 2026-12-23] `nameVariantsForRole`'s alias query lacks `ORDER BY` — which-4-under-cap variants can flip across mirror rebuilds (spurious GM diffs). One-line `ORDER BY name` for a hard determinism guarantee.
- [2 med, rated 2026-12-23] Track credits (`m2TrackEntry`) carry no `variants`: the render artist filter gaps a recording whose act is credited differently across catalogs ("DAF" vs "Deutsch Amerikanische Freundschaft") when no ISRC hit anchors it. Materialize variants on track credits as on album credits.
- [1 sm, rated 2026-12-23] `_credit_from_dict` accepts malformed `variants` (bare string → per-char tuple would poison `_artist_match_album`; non-string entries crash at render). Unreachable from the Go writer; validate list-of-str if hand-edited GMs enter scope.
- [1 med, rated 2026-12-23] materialize-golden now ≈7.5 min on the 267-item corpus (was 2.9 s pre-variants; 14.5 min unmemoized): residual is per-unique-key artist FTS resolution in `catalog` (1,216 unique (role,name) keys). Batch or precompute if curate wall time matters.
- [1 sm, rated 2026-12-23] B1 EXPLAIN test only rules out `SCAN work_alias`, not `SCAN l_artist_work`; the 30 s latency budget is the backstop. One-line strengthening.
- [2 med, rated 2026-12-23] **ISRCs are not gospel.** MB ISRC data has been observed wrong, and render (`TidalRenderer.resolve`'s ISRC lookup, `IdentityFacet`) treats ISRC equality as identity, so a wrong ISRC renders the wrong track. Confirmed once: Bauhaus "In the Flat Field" carries Double Dare's GBAFL9800114, which MB also has on Double Dare. One unconfirmed Scaruffi suspect (Weihnachts-Oratorium XIII rendered as Tidal's No. 11). A cross-catalog title check is out (111 of 221 Scaruffi ISRC hits differ by translation); an MB-internal check (one ISRC on recordings with different titles) catches the confirmed case.
- [3 lg, rated 2026-12-23] **Post-render LLM audit pass**: for each rendered entry (survivor album or track-fallback assembly), an LLM judges the platform result against the golden credits + canonical tracklist and emits a typed verdict (`confirmed | suspect | fabrication`) with cited evidence (title/credit/tracklist agreement, ref duplication, quality grades). Mechanizes the hand audit that caught the 36/103 fabrications (`runs/2026-07-04-render-search-quality/RUN.md`); complements the structural assembly gate by catching classes the deterministic matchers can't (their documented ceiling — the realize-stage LLM-judge item below is the selection-time counterpart). Batch, read-only, post-render; verdicts feed the diff/sync review.

### Review follow-ups (2026-07-03 whole-branch triage)
- [1 sm, rated 2026-12-23] Extract a shared `climbToRoot` helper for the duplicated bounded-ascent loop (`resolveWorkGroups` step (c) vs `workGroupFromPerformers`, catalog/work.go).
- [1 sm, rated 2026-12-23] Test gaps: `filterByLabel` name-equality fallback path; `matchedForces` non-conductor umbrella branches; repeated `- edition:` bullet merge in intent parse.
- [1 sm, rated 2026-12-23] `- edition: label=` (empty cue value) is silently dropped — emit a diagnostic like unknown keys.
- [1 sm, rated 2026-12-23] `ReportItem.ID` carries a bare Discogs master id next to MBIDs in the same report section — consider a `master:` prefix.
- [1 sm, rated 2026-12-23] Discogs-only album selections still run the always-empty `AlbumByRG("")` query first — reorder the branch.
- [1 sm, rated 2026-12-23] Normalize the `match{}` grammar: `find-by-attributes` omits `year_match` when no window; `find-album` emits `null`. Pick one.
- [1 sm, rated 2026-12-23] `TidalPlatform.playlist_tracks` termination assumes a firm 100-item server page; a mid-list short page would truncate silently.
- [2 sm, rated 2026-12-23] `sync --apply` mid-failure output carries neither the DRY RUN banner nor the "applied." tail — print the plan after applying, or an explicit failure marker.
- [2 med, rated 2026-12-23] Python and Go disagree on credit roles: Python's performer matching (`Recording.performs`, `fidelity.recording_artist_match`) looks only for role `performer`, which `materialize-golden` never writes (it writes `artist`, `soloist` and the rest of the Go vocabulary). On Go-produced golden files performer matching presumably falls back to the artist string (inferred from reading, not tested).
- [2 sm, rated 2026-12-23] The default mirror path, a local volume name, is hard-coded in `cmd/tidalist/main.go` and `src/tidalist/config.py` in this public repo; take it from the config file instead.

### Go catalog — follow-ups
- [2 med, rated 2026-12-23] `--credit` collapses a name to one artist (`resolveArtistID`: exact name/alias, then FTS rank, then lowest id), so a homonym-heavy name binds to the wrong artist and the search finds nothing ("Desire", "DAF": 2 of 44 items on the play-party run). Candidate: keep the homonym set and let title ∧ credit select.
- [1 med, rated 2026-12-23] `TracklistByReleaseGroup` returns the tracklist of whichever release `canonical_musicbrainz_data` names for the group's first recording, unconstrained to the group: a single resolves to its album or a box set (This Corrosion → Floodland, Pursuit → Aleph, Bela Lugosi's Dead → the Mask omnibus). Feeds `EditionFacet`'s tracklist overlap; unmeasured on album entries.
- [1 sm, rated 2026-12-23] **Discogs mirror rebuild must re-run the full ANALYZE (stat4)** or the unpinned `dc.track` queries regress to the idx_track_parent walk (~6 min): the 2026-07-03 stat4 experiment landed histograms on the live mirror and the pins were dropped (`tracksFor`, `track_count`); the durable writer step belongs in the cehbz/discogs importer (its repo TODO); tidalist's `//go:build integration` latency gates are the regression guard.

The items below predate the redesign — they describe the current Python pipeline (replaced slice-by-slice); several are real requirements the Go version must carry.

## Realize — remaining fidelity work

- [1 med, rated 2026-12-23, blocked: no stable fixture] Live no-silent-substitution integration test (deferred: no stable fixture).
- [1 lg, rated 2026-12-23, blocked: needs rich-metadata backend] `ReleaseClassFacet` + `source_kind` (original vs comp) observation — needs a rich-metadata backend; title heuristics are unreliable.
- [1 sm, rated 2026-12-23] Per-track source-release attribution in the `album-source` compromise (name the releases, not just counts).
- [1 med, rated 2026-12-23] Album-edition quality tiebreak: have `PlatformAlbum` carry `audio_quality`/`popularity` and apply `QualityPreference` in `resolve_album`.
- [1 lg, rated 2026-12-23] LLM judge for fuzzy title/identity matching (the deterministic string metrics' ceiling).

## Intent & curation

- [2 med, rated 2026-12-23] Playlist ordering: an ordering directive in the intent (e.g. "by decreasing best-ness") the Curator preserves and publish honors.
- [2 sm, rated 2026-12-23] Dedup: drop a track whose recording is already on an album in the same playlist.
- [1 med, rated 2026-12-23] `performed_by(member)` over-rejects band recordings credited to the group; needs band-membership / MB relationship awareness, not a performer-credit string match.
- [2 med, rated 2026-12-23] Recording selection sometimes picks a later re-recording (e.g. "I'm a Man" -> 1988); prefer the original. (The performance-resolution design addresses this via first-release-date clustering.) **Winwood is the validation case: `studio` gate plus prefer earliest performance and release, no pin.**
- [1 sm, rated 2026-12-23] Per-run caching: memoize the Tidal discography per artist (MB artist resolution is now a fast local mirror query, so less pressing).
- [1 lg, rated 2026-12-23] Local-file realizer (VLC / local files) and a persistent Tidal lookup cache. (The local MB/Discogs SQLite mirrors are done.)

## Metadata / edition reliability

- [1 med, rated 2026-12-23] Canonical-tracklist choice for divergent national editions (US "Heaven Is in Your Mind" vs UK "Mr. Fantasy"); validate against a corpus.
- [1 med, rated 2026-12-23] Cross-source drift when MB / Discogs / Tidal disagree on the release.
- [1 med, rated 2026-12-23] Edition-distance weights (`core/fidelity.py`) are first-cut; the `year=None` bound and dominance invariant are unproven. Revisit if a playlist misselects.
- [1 sm, rated 2026-12-23] `num_tracks` coarse-shortlist (skip far-off editions' track fetches) was dropped; re-add if a discography is deep enough to matter.
- [1 sm, rated 2026-12-23] Narrow `album_editions`' broad `except` (`tidal/platform.py`) if it ever masks a real bug.
- [1 sm, rated 2026-12-23] `_track_matches` (ISRC-on-ref-absent-on-track -> title fallback) lacks a unit test.
- [1 med, rated 2026-12-23] Discogs track-level recording corroboration: build a track-title FTS in the cehbz/discogs mirror (we own it), then `DiscogsMetadata.recordings_for` can discover tracks by artist+title (a track has a `(release, position)` identity, no global recording id). Deferred until valuable.
- [1 med, rated 2026-12-23] Artist-first discovery: resolve the artist, then fuzzy-match the title within that artist's (bounded) discography, for title-variant recall. Both the MB and Discogs mirror adapters currently use title-FTS + artist filter.
- [1 med, rated 2026-12-23] FK-direct Discogs fetch: when an MB album carries `discogs_master_id`, look up the Discogs master by primary key (`DiscogsMetadata.album_by_master_id`) instead of relying on title-FTS + exact-artist re-discovery — the FK is the reliable reconciliation signal, currently used only as a comparison key.
- [1 sm, rated 2026-12-23] Discogs format -> `ReleaseTrait` mapping (Live / Compilation) so a Discogs-only album can be filtered by `NotLive` / `NotCompilation` (Discogs-only albums currently carry no traits).

## Other

- [1 sm, rated 2026-12-23] Golden JSON back-compat reader (`traits` else legacy `secondary_types`) — only if external pre-`ReleaseTrait` golden files need to load.
- [1 sm, rated 2026-12-23] Integration test for the recording `resolve`/`emit` realize path. (The MB/Discogs HTTP-shape tests are obsolete; the mirrors have their own live tests.)

## Docs

- [1 sm, rated 2026-12-23] Remix handling is unsettled: DESIGN.md (Model: Recording) says curate stores the candidate renderings when rendering markers are requested, and the KB's decision is that curate normalizes take-preserving remixes to the root original, but nothing outside tests sets `core.Recording.Rendering`/`Renderings` and nothing normalizes remixes. Decide the behavior, then align DESIGN.md or the code.
- [1 sm, rated 2026-12-23] INTERPRET.md defines the intent schema by pointing at the gitignored `docs/superpowers/specs/2026-06-28-cli-grammar-intent-schema-design.md` §3, so the public repo doesn't carry the format.
- [1 sm, rated 2026-12-23] `.gitignore`'s comment on `docs/superpowers/` ("durable content lives in the KB / TODO.md") and this file's header ("architecture/design in `docs/superpowers/`") predate DESIGN.md, which now holds the model.
- [1 sm, rated 2026-12-23] The Redesign section's "The full pipeline runs end-to-end unattended" contradicts INTERPRET.md Pass 1, which presents the structure reading for confirmation before extracting.
