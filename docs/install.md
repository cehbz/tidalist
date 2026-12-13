# Install and configure

## Install

Requires Go, [uv](https://docs.astral.sh/uv/) (Python ≥ 3.11), and the two
mirror databases.

```bash
go install ./cmd/tidalist   # the Go catalog/curate binary
uv sync                     # the Python render tool
```

## Configure

The Go binary locates the mirrors via flags or environment variables
(defaults: `defaultMBDB` and `defaultDCDB` in `cmd/tidalist/main.go`):

```bash
export TIDALIST_MUSICBRAINZ_DB=/path/to/musicbrainz.db
export TIDALIST_DISCOGS_DB=/path/to/discogs.db
# or per-invocation: tidalist --musicbrainz-db … --discogs-db … <subcommand>
```

The Python tool reads one XDG config file, `~/.config/tidalist/config.yaml`
(defaults: `src/tidalist/config.py`):

```yaml
mirrors:
  musicbrainz_db: /path/to/musicbrainz.db
  discogs_db: /path/to/discogs.db
```

Tidal uses OAuth on the first `render`/`publish` (a `link.tidal.com` URL to
approve); the session is cached at `~/.config/tidalist/tidal_session.json`.
