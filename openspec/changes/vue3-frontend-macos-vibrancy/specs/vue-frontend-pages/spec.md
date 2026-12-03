# vue-frontend-pages Specification

## ADDED Requirements

### Requirement: Chat page SHALL expose RAG model selection and document scope

AIChatView SHALL provide a `modelType` select with values `1`, `2`, `3` (default `2`), a multi-select of `indexed` documents mapped to `document_ids`, a streaming toggle, and a send/abort control. Changing `modelType` SHALL start a new session.

#### Scenario: Send with document scope

- **WHEN** the user selects two documents and sends a question with modelType `2`
- **THEN** the request body contains `question`, `modelType: "2"` and `document_ids: [id1, id2]`

#### Scenario: Streaming response

- **WHEN** streaming is enabled and the user sends a message
- **THEN** the page parses SSE frames separated by `\n\n`, appends each `data:` payload to the assistant bubble, and stops at `[DONE]`

### Requirement: Documents page SHALL upload and poll processing status

DocumentsView SHALL accept multiple files restricted to `.txt .md .csv .html .pdf .docx .pptx .xlsx`, reject files over 10 MB before upload, call `/file/upload`, render per-file results, and poll `/file/query` every 3 seconds for `processing` documents until `indexed` or `failed` (max 60 polls).

#### Scenario: Upload then poll

- **WHEN** a file is uploaded and returned as `processing`
- **THEN** the page polls its status and updates the row to `indexed` or `failed`

#### Scenario: Oversized file

- **WHEN** the user selects an 11 MB file
- **THEN** the page rejects it before upload with an inline error

### Requirement: Auth, menu and image pages SHALL match reference behavior

LoginView SHALL post `{username,password}` and store `token`. RegisterView SHALL request a captcha, enforce a 60-second cooldown, then post `{email,captcha,password}`. MenuView SHALL link to chat, documents and image recognition and confirm logout. ImageRecognitionView SHALL upload the `image` field and display `class_name`.

#### Scenario: Login success

- **WHEN** credentials are valid
- **THEN** `token` is stored in `localStorage` and the router navigates to `/menu`

#### Scenario: Login failure

- **WHEN** the backend returns a non-1000 code
- **THEN** the page shows `status_msg` as a toast and stays on `/login`
