# vue-frontend-api Specification

## MODIFIED Requirements

### Requirement: Response DTOs SHALL match backend json tags verbatim

`HistoryItem` SHALL be `{ is_user: boolean; content: string }` and `SessionItem` SHALL be `{ sessionId: string; name: string }`, mirroring `model.History` and `model.SessionInfo` in the Go backend.

#### Scenario: Render history

- **WHEN** the backend returns `history: [{ is_user: true, content: "你好" }, { is_user: false, content: "你好，有什么可以帮你" }]`
- **THEN** the chat view renders one user bubble and one assistant bubble with the exact contents

#### Scenario: Render session titles

- **WHEN** the backend returns `sessions: [{ sessionId: "abc", name: "孔子的教学原则" }]`
- **THEN** the sidebar shows "孔子的教学原则" instead of "会话 abc"

### Requirement: Chat history SHALL degrade clearly when the server has no in-memory assistant

When `GET /AI/chat/history` returns `status_code 4001`, the page SHALL show an explanatory toast and keep the empty state, rather than the generic "服务繁忙".

#### Scenario: Session not restored after restart

- **WHEN** the user selects a session whose assistant is absent from server memory
- **THEN** the page shows a toast explaining the history is unavailable and does not render broken bubbles
