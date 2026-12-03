# session-history Specification

## MODIFIED Requirements

### Requirement: Stream errors SHALL use the unified data channel

The stream controllers SHALL report failures as `data: {"error": …}` frames instead of `event: error`, so that all clients receive them.

#### Scenario: Session creation failure

- **WHEN** creating the session fails during a stream request
- **THEN** the client receives a data error frame and the stream ends
