# RAG document ingestion

## ADDED Requirements
### Requirement: accept multiple supported document files
The system MUST allow an authenticated user to upload one or more files through `POST /api/v1/file/upload` using repeated multipart `file` fields, and MUST support `.txt`, `.md`, `.html`, `.pdf`, `.docx`, `.pptx`, `.xlsx` and `.csv`.

#### Scenario: upload multiple valid files
- **WHEN** an authenticated user submits multiple supported, non-empty files within configured count and size limits
- **THEN** the system assigns a server-generated `document_id` to each file and returns one result per file
- **AND** the original files are stored in OSS

#### Scenario: reject an unsupported file
- **WHEN** a file has an unsupported extension, MIME type, file signature or exceeds a configured limit
- **THEN** the system rejects that file with the existing invalid-parameter response style
- **AND** the file is not sent to MinerU or Milvus

### Requirement: parse files with MinerU
The system MUST use MinerU configured by TOML to parse accepted files and MUST validate every external response before using it.

#### Scenario: parse succeeds
- **WHEN** MinerU accepts a task and returns a completed Markdown/structured result before the configured task timeout
- **THEN** the system normalizes the result into the internal parsed-document model
- **AND** preserves source file name, document ID, page number and heading metadata when available

#### Scenario: parse fails or times out
- **WHEN** MinerU returns a task failure, malformed response, non-success HTTP status or exceeds the configured timeout
- **THEN** the system marks the document ingestion as failed
- **AND** does not write empty or partial chunks to Milvus
- **AND** does not log the API token

### Requirement: chunk parsed documents
The system MUST split MinerU output into non-empty chunks at heading, paragraph, page or table boundaries before embedding.

#### Scenario: long structured document
- **WHEN** a parsed document contains sections larger than the configured chunk size
- **THEN** the system creates multiple chunks with bounded size and configured overlap
- **AND** each chunk retains document ID, chunk ID, source and available page/heading metadata

### Requirement: write chunks to Milvus
The system MUST generate embeddings for chunks and batch write them to the configured Milvus Collection with user, document and content metadata.

#### Scenario: indexed document
- **WHEN** parsing, chunking and embedding complete successfully
- **THEN** the system writes all chunks with the configured vector dimension
- **AND** the document result reports indexed status only after the write succeeds

#### Scenario: duplicate document content
- **WHEN** the same user uploads content with a content hash already registered for that user
- **THEN** the system rejects the duplicate without creating another document or Milvus chunk set

### Requirement: retain Redis non-vector responsibilities
The system MUST continue to initialize Redis and support existing captcha/cache behavior while no longer using Redis for RAG vector indexing or retrieval.

#### Scenario: captcha operation after migration
- **WHEN** a user requests or verifies a captcha
- **THEN** the existing Redis captcha behavior remains available
- **AND** RAG vector operations use Milvus instead of Redis