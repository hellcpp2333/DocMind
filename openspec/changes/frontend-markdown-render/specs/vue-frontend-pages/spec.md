# vue-frontend-pages Specification

## MODIFIED Requirements

### Requirement: Assistant messages SHALL render Markdown safely

AIChatView SHALL render assistant message content as Markdown via `marked` (GFM, breaks) sanitized by `DOMPurify` before `v-html` injection. User messages SHALL remain plain-text interpolation. The streaming cursor SHALL be rendered outside the sanitized HTML container.

#### Scenario: Markdown reply

- **WHEN** the assistant returns content containing `### 标题`, `**加粗**`, 列表 and fenced code blocks
- **THEN** the page renders semantic headings, strong text, lists and `<pre><code>` blocks styled by `.md-body` rules

#### Scenario: Malicious content

- **WHEN** content contains `<script>alert(1)</script>` or an `<img onerror>` attribute
- **THEN** DOMPurify strips the script and the event handler before injection

#### Scenario: User message

- **WHEN** the user types `**不做渲染**`
- **THEN** the user bubble shows the literal text without Markdown transformation

#### Scenario: Streaming

- **WHEN** the assistant reply is streaming
- **THEN** partial content renders incrementally and the `▍` cursor sits outside the `md-body` container
