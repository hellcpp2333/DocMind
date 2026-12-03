# vue-frontend-pages Specification

## MODIFIED Requirements

### Requirement: Chat request body SHALL use the question captured at send time

`requestBody` SHALL accept the question as a parameter captured before the input is cleared, instead of reading `inputMessage` state. The request body SHALL never contain an empty `question` for a send that passed the guard.

#### Scenario: Send a message

- **WHEN** the user sends "孔子的教学原则有哪些？"
- **THEN** the outgoing request body contains `question: "孔子的教学原则有哪些？"` and the backend binding succeeds
