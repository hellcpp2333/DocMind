# tts-latency Specification

## MODIFIED Requirements

### Requirement: Access token SHALL be cached until near expiry

`TTSService.GetAccessToken` SHALL reuse a cached token until 5 minutes before its `expires_in` deadline; only then SHALL it request a new one. When the upstream response lacks `expires_in`, the service SHALL NOT cache.

#### Scenario: Repeated synthesis

- **WHEN** two TTS tasks are created within the token lifetime
- **THEN** the token endpoint is called only once

#### Scenario: Missing expires_in

- **WHEN** the token response has no `expires_in`
- **THEN** each task request fetches a fresh token (legacy behavior)

### Requirement: Frontend polling SHALL start without a fixed delay

`playTTS` SHALL poll for the first time after 1 second instead of a fixed 5-second wait, with a 2-second interval and a 45-attempt ceiling.

#### Scenario: Fast synthesis

- **WHEN** the upstream task completes within 1 second
- **THEN** audio playback starts about 1 second after clicking 朗读, instead of 5+
