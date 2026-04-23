# Projects API

Contract source: `docs/openapi/openapi.yaml`

## Create Project

- Method: `POST`
- Path: `/api/v1/projects`
- Description: Creates a Kubernetes `Namespace` as a project.

### Request

```json
{
  "name": "team-a",
  "displayName": "Team A",
  "description": "Development project",
  "labels": {
    "tenant": "team-a",
    "env": "dev"
  },
  "annotations": {
    "owner": "platform-team"
  }
}
```

### Success Response (`201`)

```json
{
  "name": "team-a",
  "displayName": "Team A",
  "description": "Development project",
  "labels": {
    "tenant": "team-a",
    "env": "dev"
  },
  "annotations": {
    "owner": "platform-team",
    "kubesprouts.io/display-name": "Team A",
    "kubesprouts.io/description": "Development project"
  },
  "status": "Active"
}
```

### Error Responses

- `400`: Invalid request body or invalid name.
- `409`: Namespace already exists.
- `500`: Unexpected server-side failure.

### Example

```bash
curl -X POST http://localhost:8080/api/v1/projects \
  -H "Content-Type: application/json" \
  -d '{
    "name":"team-a",
    "displayName":"Team A",
    "description":"Development project",
    "labels":{"tenant":"team-a","env":"dev"},
    "annotations":{"owner":"platform-team"}
  }'
```

## Delete Project

- Method: `DELETE`
- Path: `/api/v1/projects/{name}`
- Description: Deletes the Kubernetes `Namespace` project.

### Success Response (`204`)

- No response body.

### Error Responses

- `400`: Invalid project name.
- `404`: Project(namespace) not found.
- `500`: Unexpected server-side failure.

### Example

```bash
curl -X DELETE http://localhost:8080/api/v1/projects/team-a
```
