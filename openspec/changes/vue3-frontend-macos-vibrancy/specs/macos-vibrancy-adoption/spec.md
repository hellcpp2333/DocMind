# macos-vibrancy-adoption Specification

## ADDED Requirements

### Requirement: All templates SHALL pass StyleKit lint for macos-vibrancy

Every `.vue` template SHALL pass `stylekit_lint_code` with `slug = macos-vibrancy` and `checkRequired = [button, card, input]` where applicable. No forbidden class or pattern SHALL appear.

#### Scenario: Lint a card template

- **WHEN** a `<div class="bg-[#e8e8ed] dark:bg-[#2c2c2e] border border-white/8 dark:border-white/8 rounded-xl">` is linted
- **THEN** no violation is reported

#### Scenario: Forbidden class

- **WHEN** any template contains `bg-gradient-to-r`, `shadow-lg`, `rounded-full`, `animate-pulse` or `border-2`
- **THEN** the lint reports a violation and the change is rejected

### Requirement: Visual tokens SHALL follow the three-depth grey system in both themes

Dark theme SHALL use `#1c1c1e → #2c2c2e → #3a3a3c` with `white/8–white/12` borders and `rgba(28,28,30,.8)` + `backdrop-blur-xl` sidebar. Light theme SHALL use `#f5f5f7 → #e8e8ed → #d1d1d6` with `black/8–black/12` borders and `rgba(245,245,247,.8)` sidebar. Headings SHALL be serif, body sans-serif, code monospace. Transitions SHALL be limited to `transition-colors duration-200 ease-out`.

#### Scenario: Depth hierarchy

- **WHEN** the chat page is rendered
- **THEN** the sidebar is the deepest layer, message bubbles the middle layer, and interactive surfaces the lightest layer, in both themes

### Requirement: Motion SHALL respect reduced-motion preference

Transform-based transitions SHALL be disabled under `prefers-reduced-motion: reduce`; opacity/color feedback SHALL be preserved.

#### Scenario: Reduced motion enabled

- **WHEN** the OS requests reduced motion
- **THEN** no transform animation plays on route or state change
