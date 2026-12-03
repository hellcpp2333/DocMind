# document-list Specification

## ADDED Requirements

### Requirement: Document list SHALL return the current user's documents in stable order

`GET /api/v1/file/list` SHALL return the requesting user's documents ordered by `created_at desc`, limited by the `limit` query parameter (default 100, max 200), with each item using the shared `RAGDocumentInfo` shape.

#### Scenario: Reload document library

- **WHEN** the user opens the document library after a page refresh
- **THEN** all previously uploaded documents appear with their persisted status

#### Scenario: Cross-user isolation

- **WHEN** any user requests the list
- **THEN** only rows with `user_name` equal to the JWT identity are returned

### Requirement: Chat document scope SHALL include all indexed documents

On mount, the chat page SHALL load the user's documents and offer every `indexed` document in the scope selector, in addition to the manual `document_id` fallback.

#### Scenario: Scope selector after restart

- **WHEN** the user opens the chat page with previously indexed documents in the database
- **THEN** those documents appear as checkboxes without manual ID entry

### Requirement: Processing rows SHALL resume polling after reload

When the list contains rows with `processing` status, the document library SHALL schedule the same status polling as freshly uploaded rows.

#### Scenario: Reload during ingestion

- **WHEN** the user refreshes while a document is still processing
- **THEN** the page resumes polling and updates the row to `indexed` or `failed`
