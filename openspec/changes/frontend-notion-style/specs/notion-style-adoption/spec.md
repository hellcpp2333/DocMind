# notion-style-adoption Specification

## ADDED Requirements

### Requirement: All templates SHALL pass StyleKit lint for notion-style

Every `.vue` template SHALL pass `stylekit_lint_code` with `slug = notion-style` and `checkRequired = [button, card, input]`. Forbidden classes (`rounded-2xl`, `rounded-3xl`, `rounded-full`, `shadow-2xl`, `bg-gradient-*`) SHALL NOT appear.

#### Scenario: Lint the chat page

- **WHEN** the AIChatView template classes are linted with strict required checking
- **THEN** no violation and no missing required class is reported

### Requirement: Visual tokens SHALL follow the Notion light palette with a dark adaptation

Light theme SHALL use beige page `#f7f6f3`, white panels, ink text `#37352f`, `border-gray-200` separators, hover `#efedea`, active `#e3e1db`, accent `#2eaadc`, and `duration-150` color-only transitions. Dark theme (project adaptation) SHALL use `#191919` page, `#202020` panels, `#e9e9e7` text, `white/10` borders. No translate/scale animation SHALL be used in either theme.

#### Scenario: Hover feedback

- **WHEN** the user hovers a session list item
- **THEN** only the background shifts within `#f7f6f3 → #efedea` over 150ms; no border, shadow, or transform change occurs

#### Scenario: Drag handle illusion

- **WHEN** the user hovers a session row wrapped in a `group`
- **THEN** the `⋮⋮` handle fades from `opacity-0` to `opacity-100` without layout shift

### Requirement: Typography SHALL use the system sans-serif stack

Headings and body SHALL share the system sans-serif stack with weight-based hierarchy (`font-semibold text-gray-900` headings); the serif heading mapping from macOS Vibrancy SHALL be removed.

#### Scenario: Page headings

- **WHEN** any page renders a heading
- **THEN** it uses the system sans stack with `font-semibold` and ink color, not a serif family
