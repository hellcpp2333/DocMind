# rag-document-async-ingestion

## ADDED Requirements

### Requirement: asynchronously ingest uploaded documents
The system MUST accept an authenticated document upload, persist its metadata as `processing`, publish a document message to the configured RAG Kafka topic, and return without waiting for parsing, embedding, or Milvus writes.

#### Scenario: upload is accepted
- **WHEN** an authenticated user uploads one or more valid files
- **THEN** each file receives a document ID and is stored in OSS
- **AND** each document metadata record is created as `processing`
- **AND** one document message is published for each accepted document
- **AND** the upload response returns immediately with per-document `processing` results

#### Scenario: Kafka publish fails
- **WHEN** an accepted document cannot be published to Kafka
- **THEN** the document metadata record is marked `failed`
- **AND** the upload response includes that document's failed result and error message
- **AND** other documents in the same request continue to be processed independently

### Requirement: consume document messages idempotently
The system MUST consume RAG document messages from a dedicated topic and consumer group and MUST prevent duplicate ingestion of already indexed documents.

#### Scenario: indexed document message is replayed
- **WHEN** a document message is consumed after its document is already `indexed`
- **THEN** the consumer acknowledges the message without calling MinerU, embedding, or Milvus

#### Scenario: processing document message is consumed
- **WHEN** a valid `processing` document message is consumed
- **THEN** the consumer parses, chunks, embeds, and writes the document to Milvus
- **AND** marks the document `indexed` only after all writes succeed

#### Scenario: ingestion fails
- **WHEN** parsing, chunking, embedding, Milvus, or metadata update fails
- **THEN** the document is marked `failed`
- **AND** the consumer logs the failed stage and error without exposing credentials or signed URLs
- **AND** the message is acknowledged without marking the document `indexed`

### Requirement: isolate chat and document Kafka traffic
The system MUST use a dedicated RAG document topic and consumer group while preserving the existing chat message topic, consumer group, and behavior.

#### Scenario: both consumers run
- **WHEN** the application starts with chat and RAG document Kafka enabled
- **THEN** chat messages continue to use the existing chat consumer
- **AND** document ingestion uses the dedicated document topic and consumer group