# native-document-parser Specification

## ADDED Requirements

### Requirement: Non-PDF formats SHALL be parsed natively without MinerU

When the uploaded document extension is NOT `.pdf`, the system SHALL extract text directly in Go using `common/documentparser/native.go` and produce a `ParsedDocument` compatible with the existing chunker and indexing pipeline. The system SHALL NOT invoke MinerU for these formats.

#### Scenario: Plain text formats

- **WHEN** a `.txt`, `.md` or `.csv` file is ingested
- **THEN** the raw UTF-8 content is returned as a single-page `ParsedDocument` with `ContentType` set to `text/plain`
- **AND** MinerU is not called

#### Scenario: HTML format

- **WHEN** an `.html` file is ingested
- **THEN** visible text is extracted by stripping `<script>` and `<style>` elements and HTML tags
- **AND** the result is returned as a single-page `ParsedDocument` with `ContentType` set to `text/html`
- **AND** MinerU is not called

#### Scenario: DOCX format

- **WHEN** a `.docx` file is ingested
- **THEN** `word/document.xml` is extracted from the ZIP archive and paragraph text is collected from `<w:t>` elements
- **AND** the result is returned as a single-page `ParsedDocument`
- **AND** MinerU is not called

#### Scenario: PPTX format

- **WHEN** a `.pptx` file is ingested
- **THEN** each `ppt/slides/slide{N}.xml` is parsed and `<a:t>` text is collected per slide
- **AND** `PageNumber` corresponds to the slide sequence number
- **AND** MinerU is not called

#### Scenario: XLSX format

- **WHEN** an `.xlsx` file is ingested
- **THEN** `xl/sharedStrings.xml` and `xl/worksheets/sheet{N}.xml` are parsed to extract cell text
- **AND** each worksheet is returned as a page with `PageNumber` corresponding to the sheet index
- **AND** MinerU is not called

#### Scenario: Corrupt Office file

- **WHEN** a `.docx`, `.pptx` or `.xlsx` file cannot be opened as a ZIP archive or its internal XML is malformed
- **THEN** the system returns an explicit error and the document is marked `failed`
- **AND** MinerU is not called

### Requirement: PDF SHALL continue to use MinerU

When the uploaded document extension is `.pdf`, the system SHALL use the existing MinerU client (online or local mode) to parse the document. This requirement preserves the current PDF processing chain.

#### Scenario: PDF upload

- **WHEN** a `.pdf` file is ingested
- **THEN** the system generates a signed OSS URL and calls MinerU `Parse`
- **AND** the result is converted to `ParsedDocument` and passed to the chunker
