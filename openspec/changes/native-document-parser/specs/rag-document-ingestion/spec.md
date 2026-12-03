# rag-document-ingestion Specification

## MODIFIED Requirements

### Requirement: Background ingestion SHALL route parsing by file extension

The background ingestion flow SHALL call `ParseByExtension(filename, content, contentType)` instead of directly calling the MinerU client. For `.pdf`, the function SHALL delegate to MinerU; for all other supported extensions, it SHALL use the native parser.

#### Scenario: Upload non-PDF document

- **WHEN** a `.txt`, `.md`, `.html`, `.docx`, `.pptx` or `.xlsx` file is ingested
- **THEN** the system parses the document natively without calling MinerU
- **AND** the parsed result is passed to the chunker and indexed into Milvus

#### Scenario: Upload PDF document

- **WHEN** a `.pdf` file is ingested
- **THEN** the system delegates to MinerU as before and the existing PDF flow is unchanged
