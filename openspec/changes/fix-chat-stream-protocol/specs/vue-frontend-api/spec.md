# vue-frontend-api Specification

## MODIFIED Requirements

### Requirement: SSE parser SHALL join multi-line data frames and surface error frames

`streamChat` SHALL join all `data:` lines of one frame with `\n` into a single payload. Payloads matching `{"error": …}` SHALL be routed to `onError`; session-id frames SHALL only be parsed when `expectsSessionId` is set and no content frame has been received.

#### Scenario: Reply with blank lines

- **WHEN** the model emits a chunk containing `\n\n`
- **THEN** the escaped multi-line `data:` frame is reassembled and rendered without loss

#### Scenario: Backend failure mid-stream

- **WHEN** the server sends `data: {"error": "Failed to send message"}`
- **THEN** the page shows the error in a toast and stops the streaming cursor

# session-history Specification

## MODIFIED Requirements

### Requirement: Stream errors SHALL use the unified data channel

The stream controllers SHALL report failures as `data: {"error": …}` frames instead of `event: error`, so that all clients receive them.

#### Scenario: Session creation failure

- **WHEN** creating the session fails during a stream request
- **THEN** the client receives a data error frame and the stream ends
