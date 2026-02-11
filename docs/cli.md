# navo CLI

This document describes the current CLI commands for the file-system based MVP.

## Global Notes

- Roles must include the namespace prefix (e.g. `navo.zookeeper.dev`).
- Role references must use the full form: `@<namespace>.<role>`.
- `data-dir` defaults to `~/.navo/data` and is configurable via `navo config`.

## Commands

### Create a namespace

```bash
navo namespace create <namespace>
```

Example:

```bash
navo namespace create navo
```

### List namespaces

```bash
navo namespace list
```

### Set role content from a file

```bash
navo role set <role> --from-file /path/to/file
```

Example:

```bash
navo role set navo.zookeeper --from-file ./zookeeper.txt
```

### Add an item to a role

```bash
navo role <role> add <item>
```

Example:

```bash
navo role navo.zookeeper add 192.168.11.110
navo role navo.zookeeper add node{03-04}.zk.dev.pek.home.lab
navo role navo.zookeeper add @navo.master.zookeeper.dev
```

### Delete items from a role

```bash
navo role <role> del <item>
```

Delete supports:

- Exact match after trim and inline comment removal
- Glob match (`*`, `?`, `[]`)

Examples:

```bash
navo role navo.zookeeper del 192.168.11.110
navo role navo.zookeeper del node0*
```

### Expand a role

```bash
navo role get @<role>
```

Example:

```bash
navo role get @navo.zookeeper
```

## Configuration

List all config:

```bash
navo config
```

Read a key:

```bash
navo config data-dir
```

Set a key:

```bash
navo config data-dir=/path/to/data-dir
```

## Server Binary

The server is shipped as a separate binary: `navo-server`.

Run the server:

```bash
./navo-server -addr :8080
```

Serve frontend assets from a local directory (for UI development):

```bash
./navo-server -addr :8080 -web-dir ./internal/server/web
```

## Role File Format

- One item per line: IP / hostname / rangeexpr / `@role`
- Empty lines are ignored
- Comments:
  - Line comments: `#` or `//`
  - Block comments: `/* ... */`
  - Inline comments: `10.0.0.1 # primary`
