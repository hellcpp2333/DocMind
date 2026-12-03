# rag-document-ingestion

## MODIFIED Requirements

### Requirement: accept multiple supported document files
The system MUST allow an authenticated user to upload one or more files through `POST /api/v1/file/upload` using repeated multipart `file` fields, and MUST support `.txt`, `.md`, `.html`, `.pdf`, `.docx`, `.pptx`, `.xlsx` and `.csv`.

#### Scenario: upload multiple valid files
- **WHEN** an authenticated user submits multiple supported, non-empty files within configured count and size limits
- **THEN** the system assigns a server-generated `document_id` to each file and returns one result per file
- **AND** each original file is stored in OSS
- **AND** each document is returned as `processing` after its message is published

#### Scenario: reject an unsupported file
- **WHEN** a file has an unsupported extension, MIME type, file signature or exceeds a configured limit
- **THEN** the system rejects that file with the existing invalid-parameter response style
- **AND** the file is not sent to MinerU or Milvus

### Requirement: parse files with MinerU
The system MUST use the configured MinerU deployment mode to parse accepted files and MUST validate every external response before using it.

#### Scenario: parse succeeds
- **WHEN** the configured MinerU deployment accepts a task and returns a completed Markdown/structured result before the configured task timeout
- **THEN** the system normalizes the result into the internal parsed-document model
- **AND** preserves source file name, document ID, page number and heading metadata when available

#### Scenario: parse fails or times out
- **WHEN** MinerU returns a task failure, malformed response, non-success HTTP status or exceeds the configured timeout
- **THEN** the system marks the document ingestion as failed
- **AND** does not write empty or partial chunks to Milvus
- **AND** does not log the API token

### Requirement: duplicate document content
The system MUST reject duplicate content for the same user when an existing document is not failed, and MUST allow a failed document to be submitted again.

#### Scenario: indexed duplicate is rejected
- **WHEN** the same user uploads content whose hash matches an `indexed` or `processing` document
- **THEN** the system rejects the duplicate without creating another document or Milvus chunk set

#### Scenario: failed document is retried
- **WHEN** the same user uploads content whose hash matches a `failed` document
- **THEN** the system may create a new ingestion attempt and publish a new document message
- **AND** the previous failed record is not silently changed to `indexed`