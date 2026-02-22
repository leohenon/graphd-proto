# graphd-proto

`graphd` is a local code graph daemon for exploring a repository from the command line.

It indexes source files into a SQLite database and exposes a small Unix-socket API. `graphctl` is the CLI client.

## What it does

- Indexes files, symbols, and imports into a graph database
- Supports Go, TypeScript/TSX, JavaScript, Python, and Rust (via tree-sitter)
- Exposes query commands through `graphctl`
- Stores project-local data in `.graphd/`

## Quick start

### 1) Build

```bash
make build
```

This creates:

- `./graphd` (daemon)
- `./graphctl` (CLI client)

### 2) Start the daemon for a repo

```bash
./graphd --root /path/to/repo
```

The daemon runs in the foreground and creates:

- `/path/to/repo/.graphd/graphd.db`
- `/path/to/repo/.graphd/graphd.sock`
- `/path/to/repo/.graphd/graphd.pid`

### 3) Query from another terminal

```bash
./graphctl --root /path/to/repo ping
./graphctl --root /path/to/repo index status
./graphctl --root /path/to/repo query files
./graphctl --root /path/to/repo query symbol New --fuzzy
./graphctl --root /path/to/repo query symbols internal/indexer/indexer.go
./graphctl --root /path/to/repo query imports internal/indexer/indexer.go
./graphctl --root /path/to/repo query importers fmt
```

## CLI overview

- `ping` - daemon health/version
- `query files [--language <name>]`
- `query symbol <name> [--fuzzy]`
- `query symbols <file>`
- `query imports <file>`
- `query importers <module>`
- `query neighbors <node_id>`
- `index status`
- `index reindex`
- `task create|get|update|list|delete`

## Prototype notes

- API, schema, and CLI may change without compatibility guarantees
- Error handling and edge-case behavior are still being refined
- No stability/SLA expectations

## License

MIT
