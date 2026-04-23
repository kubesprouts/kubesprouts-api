## Summary
- Added: `POST /api/v1/projects` API to create Kubernetes namespaces as projects.
- Added: OpenAPI contract file `docs/openapi/openapi.yaml` for Web UI/server API agreement.
- Changed: Added server bootstrap, router wiring, and Kubernetes client initialization.
- Removed: None.

## API Impact
- Endpoints: `POST /api/v1/projects`
- Request/Response changes:
  - Request body:
    - `name` (required): Kubernetes namespace name (DNS-1123 label)
    - `displayName` (optional)
    - `description` (optional)
    - `labels` (optional)
    - `annotations` (optional)
  - Response:
    - `201 Created` with created project metadata
    - `400 Bad Request` for invalid input
    - `409 Conflict` when project(namespace) already exists
    - `500 Internal Server Error` for unknown failures

## Platform Impact
- Kubernetes resources:
  - Creates `Namespace` resource via `CoreV1().Namespaces().Create`.
- RBAC/permissions:
  - Server service account needs cluster-scoped permission to create/list/get namespaces.
- Migration needed:
  - None for code migration.
  - Cluster RBAC must be provisioned before deployment.

## Rollback
- Steps to revert safely:
  - Revert this change set.
  - Redeploy server without `POST /api/v1/projects` route.
  - Existing namespaces are not deleted automatically; cleanup must be manual.
