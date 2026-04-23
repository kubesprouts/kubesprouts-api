## Summary
- Added: `PATCH /api/v1/projects/{name}` API to update Kubernetes namespace project metadata.
- Changed: Added project update handler, service logic, router mapping, and tests.
- Removed: None.

## API Impact
- Endpoints: `PATCH /api/v1/projects/{name}`
- Request/Response changes:
  - Request body supports partial metadata updates:
    - `displayName` (optional)
    - `description` (optional)
    - `labels` (optional, replaces labels when provided)
    - `annotations` (optional, replaces annotations when provided)
  - At least one field is required in request body.
  - Response: `200 OK` with updated project metadata.
  - Error responses:
    - `400 Bad Request` for invalid payload/name or empty update body
    - `404 Not Found` when project(namespace) does not exist
    - `500 Internal Server Error` for unexpected failures

## Platform Impact
- Kubernetes resources:
  - Updates existing `Namespace` metadata (`labels` and `annotations`).
- RBAC/permissions:
  - Requires `update` permission on `namespaces`.
- Migration needed:
  - None.

## Rollback
- Steps to revert safely:
  - Revert commits introducing `PATCH /api/v1/projects/{name}` route and handlers.
  - Redeploy server without the patch route.
