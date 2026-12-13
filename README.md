# tidalist

Turns a description of a playlist into an actual playlist on a streaming platform.

## What

tidalist turns a description of a playlist (a natural-language brief such as "Steve Winwood's best work, studio only", a web page such as a critic's list of classical recordings, or a plain list) into a playlist on a streaming platform. Its primary artifact is a golden playlist: a JSON document listing what should be on the ideal playlist, each entry a durable identifier (MusicBrainz ID, Discogs ID, ISRC) rather than a name, since names are ambiguous and resolving that ambiguity is the point of curation. A platform playlist is one rendering of that document: what the platform happens to have never influences what belongs on the playlist, and every gap or compromise is reported rather than silently substituted. Tidal is the only render target today; the platform seam is designed so Spotify or a local file library could be added without re-curating anything.

## Why

TODO(user): Why are you building tidalist: what problem with making playlists by hand or with existing tools does it solve for you?

## How

Three stages, interpret, curate and render, put an LLM exactly where judgment is needed and nowhere else. An LLM agent following [INTERPRET.md](INTERPRET.md) turns the source into an intent, a markdown file of role-tagged items and the only artifact a person edits. An agent following [CURATE.md](CURATE.md) resolves each item with the Go `tidalist` catalog tools against local MusicBrainz and Discogs mirrors and records its picks, and `tidalist materialize-golden` builds the golden playlist from them deterministically. The Python `tidalist` tool, in Python because the Tidal client library `tidalapi` is Python-only, renders the golden playlist onto Tidal and publishes or syncs the platform playlist. The domain model is in [DESIGN.md](DESIGN.md).

## How it differs

TODO(user): Which similar projects or tools should tidalist be compared with, and how does it differ from each?

## What it doesn't do

It renders only to Tidal: Spotify and local files are designed for but not built. An intent can't ask for an ordering such as by decreasing merit. The `tidalist` commands call no LLM: interpret and curate are run by an LLM agent following the two protocols.

## More

- [DESIGN.md](DESIGN.md): the domain model, and how the tests run.
- [docs/architecture.md](docs/architecture.md): the two executables, their packages and the catalog mirrors.
- [docs/install.md](docs/install.md): install and configure.
- [docs/pipeline.md](docs/pipeline.md): running interpret, curate and render, with example inputs and outputs.
- [INTERPRET.md](INTERPRET.md), [CURATE.md](CURATE.md): the agent protocols for the two LLM stages.
- [examples/](examples/): worked briefs, structure readings and intents.
- [TODO.md](TODO.md): the backlog.
