# rag-document-status

## ADDED Requirements

### Requirement: query document ingestion status
The system MUST provide an authenticated endpoint that returns the ingestion status of a document owned by the current user.

#### Scenario: query owned document
- **WHEN** the current user requests the status of a document they own
- **THEN** the system returns the document ID, file name, and current status
- **AND** uses the existing unified response structure

#### Scenario: query another user's document
- **WHEN** a user requests a document ID owned by another user
- **THEN** the system responds as if the document does not exist
- **AND** does not reveal the owner or document status

#### Scenario: query missing document
- **WHEN** the current user requests a document ID that does not exist
- **THEN** the system returns the existing record-not-found response style
- **AND** does not expose internal database errors