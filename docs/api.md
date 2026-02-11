# navo Server API v1

This document describes the REST/JSON API for the navo server. It mirrors the current CLI behavior.

## Base

Base URL:

```
/api/v1
```

Default content type:

```
Content-Type: application/json
```

## Error Format

```
{
  "error": {
    "code": "NAMESPACE_NOT_FOUND",
    "message": "namespace \"navo\" does not exist"
  }
}
```

## Conventions

- Role names must be fully qualified: `<namespace>.<role>`.
- Role references use `@<namespace>.<role>` in role files, but API inputs use plain role names.
- Expansion is deduplicated (first occurrence wins).
- Cycles: the role reference that introduces a cycle is ignored (server may emit warnings/logs).
- Role item delete supports exact match after trim+inline comment removal or glob (`*?[]`).
- `PUT /roles/{role}` also accepts `Content-Type: text/plain` for raw content.
- `GET /roles` requires `namespace` query parameter.

## Health

### Check health

```
GET /api/v1/health
```

Response:

```
{ "status": "ok" }
```

## Namespace

### Create a namespace

```
POST /api/v1/namespaces
```

Body:

```
{ "name": "navo" }
```

Response:

```
201 Created
{ "name": "navo" }
```

### List namespaces

```
GET /api/v1/namespaces
```

Response:

```
{ "namespaces": ["navo", "ops"] }
```

### Get namespace

```
GET /api/v1/namespaces/{name}
```

- `200` if exists
- `404` if not found

### Delete namespace

```
DELETE /api/v1/namespaces/{name}
```

Response:

```
200 OK
{ "name": "navo" }
```

## Role

### Get role content

```
GET /api/v1/roles/{role}
```

Response:

```
{ "role": "navo.zookeeper", "content": "...raw text..." }
```

### Set role content (overwrite)

```
PUT /api/v1/roles/{role}
```

Body:

```
{ "content": "...raw text..." }
```

Response:

```
200 OK
{ "role": "navo.zookeeper" }
```

### Delete a role

```
DELETE /api/v1/roles/{role}
```

Response:

```
200 OK
{ "role": "navo.zookeeper" }
```

### Add a role item

```
POST /api/v1/roles/{role}/items
```

Body:

```
{ "item": "node{01-03}.zk.dev" }
```

Response:

```
201 Created
{ "role": "navo.zookeeper" }
```

### Delete a role item

```
POST /api/v1/roles/{role}/items:delete
```

Body:

```
{ "item": "node0*" }
```

Response:

```
{ "removed": 2 }
```

## Expand

### Expand a role

```
GET /api/v1/roles/@{role}
```

Response:

```
{ "items": ["10.0.0.1", "node01.zk.dev", "..."] }
```

Also supported:

```
GET /api/v1/roles/{role}/expand
```

## Role Listing

```
GET /api/v1/roles?namespace=navo&prefix=zookeeper
```

Response:

```
{ "roles": ["navo.zookeeper", "navo.zookeeper.dev"] }
```
