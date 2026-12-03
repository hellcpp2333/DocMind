# rag-document-status Specification

## MODIFIED Requirements

### Requirement: Document status SHALL be queried via query parameter

The document status endpoint SHALL be `GET /api/v1/file/query?document_id=xxx`, using a query parameter instead of a path parameter, consistent with the existing `/chat/tts/query?task_id=` style.

#### Scenario: Query by document_id

- **WHEN** a client sends `GET /api/v1/file/query?document_id=<id>` with a valid JWT
- **THEN** the system returns the document status scoped to the current user
- **AND** the response JSON structure is unchanged

#### Scenario: Missing document_id

- **WHEN** a client sends `GET /api/v1/file/query` without `document_id`
- **THEN** the system returns `CodeInvalidParams`

#### Scenario: Cross-user access

- **WHEN** a client queries a `document_id` that belongs to another user
- **THEN** the system returns `CodeRecordNotFound`
