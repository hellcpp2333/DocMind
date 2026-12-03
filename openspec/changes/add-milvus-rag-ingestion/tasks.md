# Tasks

## 1. Configuration and deployment

- [x] 1.1 Extend `config/config.go` with MinerU, Milvus, Rerank and chunking configuration using existing TOML struct style.
- [x] 1.2 Extend `Config.Validate()` for URLs, authentication, timeouts, dimensions, TopK/TopN and failure policy without logging secrets.
- [x] 1.3 Update `config/config.example.toml` with placeholders only; do not write real credentials.
- [x] 1.4 Add `docker-compose.milvus.yml` for Milvus and required local dependencies with a fixed verified image tag.
- [x] 1.5 Implement MinerU、百炼和 Milvus 的 HTTP 客户端时复用现有标准库 HTTP 能力，不新增第三方依赖。

## 2. Document parsing and chunking

- [x] 2.1 Add `common/documentparser` MinerU client with bounded request/task polling, response validation and sanitized errors.
- [x] 2.2 Add `common/chunker` structure-aware chunking for Markdown/structured MinerU output, preserving page and heading metadata.
- [ ] 2.3 Add tests using `httptest.Server` for MinerU success, malformed response, HTTP error, timeout and task failure.
- [x] 2.4 Add chunker tests for headings, page boundaries, long paragraphs, tables, overlap and empty content.

## 3. Milvus storage

- [x] 3.1 Add `common/milvus` connection lifecycle, health check and Collection schema management.
- [x] 3.2 Create the shared Collection and vector index; verify configured dimension against the Embedding output contract.
- [x] 3.3 Implement batch insert/upsert, scoped search, scoped delete and conversion to `schema.Document`.
- [x] 3.4 Enforce `user_id` in every search/delete expression and validate optional document filters.
- [ ] 3.5 Add unit tests for schema mapping, batch rows, filtering and external error handling.

## 4. Bailian rerank

- [x] 4.1 Add `common/rerank` Bailian client using TOML endpoint, API key, model and limits.
- [x] 4.2 Validate request/response fields, rank scores, returned indexes and duplicate/missing results.
- [x] 4.3 Implement bounded retry and configured `useVectorResults`/`returnError` behavior.
- [ ] 4.4 Add `httptest.Server` coverage for success, malformed response, authentication failure, timeout and rate-limit responses.

## 5. Document upload

- [x] 5.1 Extend `utils.ValidateFile` and related upload validation to the supported extensions, MIME/file-header checks and resource limits.
- [x] 5.2 Extend `controller/file` to bind repeated `file` multipart fields while retaining single-file compatibility.
- [x] 5.3 Add document metadata model/repository under `model` and `dao/ragdocument`, including content hash and status.
- [x] 5.4 Update `service/file` to calculate SHA-256, reject same-user duplicate content, persist OSS originals, parse, chunk, embed and batch write Milvus.
- [x] 5.5 Preserve existing response wrapper and `document_url`; add per-document result details.
- [ ] 5.6 Add controller/service tests for empty files, unsupported files, size/count limits, duplicate content, partial failure and successful multi-file upload.

## 6. RAG retrieval and chat scope

- [x] 6.1 Replace Redis Indexer/Retriever use in `common/rag` with Milvus-backed indexing and retrieval while preserving public RAG behavior.
- [x] 6.2 Add optional `document_ids` to existing session/chat request models and pass the scope through controller and service layers.
- [x] 6.3 Default an empty scope to all current-user documents; reject missing or unauthorized document IDs.
- [x] 6.4 Apply Milvus candidate retrieval followed by Bailian rerank before building the existing RAG prompt.
- [x] 6.5 Keep Redis initialization and captcha/cache operations; remove only RAG vector calls and obsolete Redis vector-index helpers.
- [ ] 6.6 Add retrieval tests for all-document scope, selected-document scope, cross-user isolation, empty results and rerank degradation.

## 7. Verification

- [x] 7.1 Run `gofmt` on changed Go files.
- [x] 7.2 Run project tests, type/build checks and vet checks.
- [ ] 7.3 Run an explicit Milvus integration test against the Docker deployment when the environment is available.
- [x] 7.4 Verify no secrets are present in tracked example/config artifacts and no RAG package imports Redis vector components.