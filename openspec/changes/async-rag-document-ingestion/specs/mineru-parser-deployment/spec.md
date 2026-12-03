# mineru-parser-deployment

## ADDED Requirements

### Requirement: select MinerU deployment mode
The system MUST read the MinerU deployment mode from TOML and restrict it to `online` or `local`.

#### Scenario: online mode is configured
- **WHEN** MinerU mode is `online` and its URL and token are valid
- **THEN** document parsing uses the existing online batch API
- **AND** request, polling, response, and timeout validation remain unchanged

#### Scenario: local mode is configured
- **WHEN** MinerU mode is `local`
- **THEN** configuration validation accepts the local deployment settings
- **AND** the parser boundary remains in `common/documentparser`
- **AND** the system returns an explicit unsupported-mode error until the local MinerU protocol is implemented

#### Scenario: invalid mode is configured
- **WHEN** MinerU mode is empty or not `online`/`local`
- **THEN** configuration validation fails with the configuration key name
- **AND** the application does not start with an ambiguous parser mode