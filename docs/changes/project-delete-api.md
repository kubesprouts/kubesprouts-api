## Summary
- Added: `DELETE /api/v1/projects/{name}` API to delete Kubernetes namespaces as projects.
- Changed: Added project deletion handler, service logic, router mapping, and related tests.
- Removed: None.

## API Impact
- Endpoints: `DELETE /api/v1/projects/{name}`
- Request/Response changes:
  - Path parameter:
    - `name` (required): Kubernetes namespace name (DNS-1123 label)
  - Response:
    - `204 No Content` on successful deletion
    - `400 Bad Request` for invalid project name
    - `404 Not Found` when project(namespace) does not exist
    - `500 Internal Server Error` for unknown failures

## Platform Impact
- Kubernetes resources:
  - Deletes `Namespace` resource via `CoreV1().Namespaces().Delete`.
- RBAC/permissions:
  - Server service account needs cluster-scoped permission to delete namespaces.
- Migration needed:
  - None for code migration.
  - Cluster RBAC must include namespace delete permission before deployment.

## Rollback
- Steps to revert safely:
  - Revert this change set.
  - Redeploy server without `DELETE /api/v1/projects/{name}` route.
  - Deleted namespaces are not restored automatically; recovery requires backup-based restore.
