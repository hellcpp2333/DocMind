# vue-frontend-api Specification

## ADDED Requirements

### Requirement: HTTP client SHALL inject auth and normalize errors

`src/api/http.ts` SHALL create an axios instance with `baseURL = '/api'`. The request interceptor SHALL add `Authorization: Bearer <token>` when present. The response interceptor SHALL clear the token and redirect to `/login` on HTTP 401. Business responses with `status_code !== 1000` SHALL be rejected with `status_msg`.

#### Scenario: Authorized request

- **WHEN** a token exists and any API function is called
- **THEN** the outgoing request carries `Authorization: Bearer <token>`

#### Scenario: Business failure

- **WHEN** the backend returns `{ status_code: 2004, status_msg: "密码错误" }`
- **THEN** the API function rejects with an error carrying `status_code` 2004 and message `密码错误`

### Requirement: API modules SHALL cover every backend endpoint used by the pages

`auth.ts`, `chat.ts`, `document.ts`, `tts.ts`, `image.ts` SHALL expose typed functions for the endpoints listed in design.md, with request and response types defined in `types/api.ts`.

#### Scenario: Upload multiple documents

- **WHEN** `uploadDocuments(files: File[])` is called with three files
- **THEN** a `multipart/form-data` request is sent to `/file/upload` with the `file` field repeated three times

#### Scenario: Query document status

- **WHEN** `queryDocument(id)` is called
- **THEN** a GET request is sent to `/file/query?document_id=<id>`
