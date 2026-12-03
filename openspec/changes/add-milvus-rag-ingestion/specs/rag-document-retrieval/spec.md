# RAG document retrieval

## ADDED Requirements
### Requirement: search only the current user's documents
The system MUST include the authenticated user's identity in every Milvus search filter and MUST never trust a client-provided user ID.

#### Scenario: default all-document retrieval
- **WHEN** a RAG request has no `document_ids` or an empty `document_ids` array
- **THEN** the system searches all indexed chunks belonging to the authenticated user

#### Scenario: selected-document retrieval
- **WHEN** a RAG request includes one or more `document_ids`
- **THEN** the system verifies that every ID belongs to the authenticated user
- **AND** searches only chunks belonging to those documents

#### Scenario: unauthorized document ID
- **WHEN** a requested document ID does not belong to the authenticated user or does not exist
- **THEN** the system rejects the scope request
- **AND** does not issue a cross-user Milvus search

### Requirement: rerank Milvus candidates with Bailian
The system MUST use Milvus to retrieve up to configured `candidateTopK` chunks and MUST use the configured Bailian Rerank model to reorder candidates before building the RAG prompt.

#### Scenario: rerank succeeds
- **WHEN** Milvus returns candidates and Bailian returns a valid ranking response
- **THEN** the system orders candidates by the returned relevance score
- **AND** sends at most configured `topN` chunks to the existing RAG prompt builder

#### Scenario: rerank fails with vector fallback
- **WHEN** Bailian returns an external error, malformed response or timeout and the failure policy is `useVectorResults`
- **THEN** the system records a rerank degradation event
- **AND** returns the bounded Milvus candidate results instead of silently returning no context

#### Scenario: rerank failure is fatal
- **WHEN** the failure policy is `returnError`
- **THEN** the system returns the existing RAG failure status
- **AND** does not construct a prompt from unvalidated rerank output

### Requirement: preserve chat API compatibility
The system MUST preserve existing JWT authentication, request/response wrappers and chat routes while adding optional document scope fields.

#### Scenario: chat request without document scope
- **WHEN** an existing client sends a chat request without `document_ids`
- **THEN** the request remains valid
- **AND** RAG searches the authenticated user's complete document set

#### Scenario: chat request with document scope
- **WHEN** a client sends valid `document_ids`
- **THEN** the scope is passed through the existing controller and service layers
- **AND** the final prompt uses only chunks from the validated document set