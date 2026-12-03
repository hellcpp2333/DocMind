# session-history Specification

## MODIFIED Requirements

### Requirement: Chat history SHALL fall back to the database when absent from memory

`GET /AI/chat/history` SHALL first read the in-memory assistant; when absent, it SHALL verify session ownership via `user_name + id` and return persisted messages ordered by `created_at asc`. Cross-user or nonexistent sessions SHALL return `2009`.

#### Scenario: Restarted server

- **WHEN** the process has restarted and the client queries a session stored in MySQL
- **THEN** the endpoint returns the persisted messages instead of `4001`

#### Scenario: Cross-user session

- **WHEN** a user queries a session owned by another user
- **THEN** the endpoint returns `2009` 记录不存在

### Requirement: Session list SHALL use persisted titles in stable order

`GET /AI/chat/sessions` SHALL return rows from the session table with the stored `title` as `name`, ordered by `created_at desc`.

#### Scenario: Sidebar titles

- **WHEN** the client loads sessions
- **THEN** each entry shows the first question stored in `sessions.title`, and the order is identical across repeated calls

### Requirement: Restored sessions SHALL reuse the persisted modelType

`readDataFromDB` SHALL look up each session's persisted `model_type` when recreating assistants, pass `username` in config, and skip sessions whose assistant cannot be created with a log entry instead of aborting startup.

#### Scenario: RAG session after restart

- **WHEN** a session was created with `modelType="2"` and the server restarts
- **THEN** the restored assistant is a RAG model and history answers keep using retrieval
