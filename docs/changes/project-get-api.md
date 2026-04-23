# Project Get API

## Summary

- Added single project detail endpoint `GET /api/v1/projects/{name}`.
- Added handler/service logic to read Kubernetes Namespace metadata and return project fields.
- Added unit tests for handler and service success/error paths.

## API Impact

- New endpoint:
  - `GET /api/v1/projects/{name}`
- Success response returns project name, display name, description, labels, annotations, and namespace status.
- Error responses:
  - `400` invalid project name
  - `404` project not found
  - `500` internal failure

## Platform Impact

- Read-only operation on Kubernetes Namespace resources.
- No schema migration or controller changes.

## Rollback

- Remove route, handler/service method, and OpenAPI/docs entries for `GET /api/v1/projects/{name}`.
