# navo

navo is a lightweight role database for batch machine management. It organizes host lists by namespace and role hierarchy, and supports role references plus range expression expansion.

## Features

- Hierarchical roles: `<namespace>.<role>` form a tree by prefix
- Role references: `@<namespace>.<role>`
- rangeexpr expansion: e.g. `node{01-03}.dev`
- Deduped output: first occurrence wins
- Cycle handling: ignore the role reference that introduces a cycle (warns to stderr)
- REST API server with an embedded web UI

## Configuration

Config uses XDG paths and is stored at `~/.config/navo/config`.

- Default data directory: `~/.navo/data`
- Set the data directory:

```bash
navo config data-dir=/path/to/data-dir
```

View config:

```bash
navo config
navo config data-dir
```

## Quick Start

Build the CLI:

```bash
make build
```

Build the server:

```bash
make build-server
```

Create a namespace and add a role:

```bash
./navo namespace create navo
./navo role navo.zookeeper add 192.168.11.110
./navo role navo.zookeeper add node{01-02}.zk.dev
```

Expand a role:

```bash
./navo role get @navo.zookeeper
```

Run tests or format code:

```bash
make test
make fmt
```

## Server

Run the API server:

```bash
./navo-server -addr :8080
```

The server uses the same config and data directory as the CLI.

### Web UI

The web UI is embedded in the `navo-server` binary and served from `/`.

It provides:

- Namespace list and delete
- Role tree navigation
- Role content editing
- Expanded host preview (up to 500 lines)

For frontend development, you can serve assets from a local directory:

```bash
./navo-server -addr :8080 -web-dir ./internal/server/web
```

## API

See `docs/api.md` for the REST API specification.

## Data Layout

Roles are stored under `<data-dir>` using namespace and dot-separated role segments:

```
<data-dir>/
  navo/
    zookeeper/
      role.txt
      dev/
        role.txt
```

Examples:

- `navo.zookeeper` -> `<data-dir>/navo/zookeeper/role.txt`
- `navo.zookeeper.dev` -> `<data-dir>/navo/zookeeper/dev/role.txt`

## Role File Format

- One item per line: IP / hostname / rangeexpr / `@role`
- Empty lines are ignored
- Comments:
  - Line comments: `#` or `//`
  - Block comments: `/* ... */`
  - Inline comments: `10.0.0.1 # primary`

## CLI

See `docs/cli.md` for a full command reference and examples.

## Example

Role `navo.zookeeper`:

```
@navo.master.zookeeper.dev
@navo.slave.zookeeper.dev
192.168.11.110
node01.zk.dev.pek.home.lab
node02.zk.dev.pek.home.lab
node{03-04}.zk.dev.pek.home.lab
```

Role `navo.master.zookeeper.dev`:

```
10.20.117.10
10.20.117.20
```

Role `navo.slave.zookeeper.dev`:

```
172.16.100.10
172.16.100.20
```

Run:

```bash
navo role get @navo.zookeeper
```

Output:

```
10.20.117.10
10.20.117.20
172.16.100.10
172.16.100.20
192.168.11.110
node01.zk.dev.pek.home.lab
node02.zk.dev.pek.home.lab
node03.zk.dev.pek.home.lab
node04.zk.dev.pek.home.lab
```
