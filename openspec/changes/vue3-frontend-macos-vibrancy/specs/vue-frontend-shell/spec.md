# vue-frontend-shell Specification

## ADDED Requirements

### Requirement: Frontend SHALL live in a dedicated workspace with Vite + Vue 3 + TypeScript

The frontend SHALL be placed in `vue-frontend/` at the project root, built with Vite, Vue 3, TypeScript, Vue Router 4 and Pinia. All SFCs SHALL use `<script setup lang="ts">`. `any` and `@ts-ignore` SHALL NOT appear in source.

#### Scenario: Type-check and build

- **WHEN** `vue-tsc --noEmit` and `npm run build` are executed in `vue-frontend/`
- **THEN** both complete without errors

### Requirement: Routes SHALL mirror the reference layout with an auth guard

The router SHALL register `/` (redirect to `/login`), `/login`, `/register`, `/menu`, `/ai-chat`, `/documents`, `/image-recognition`. Pages other than login/register SHALL carry `meta.requiresAuth`.

#### Scenario: Unauthenticated access

- **WHEN** a user navigates to `/ai-chat` without a token in `localStorage`
- **THEN** the guard redirects to `/login`

#### Scenario: Authenticated access

- **WHEN** a token exists
- **THEN** navigation proceeds to the requested page

### Requirement: Theme SHALL support light and dark with persistence

The app SHALL provide a theme toggle switching between `dark` (canonical macOS Vibrancy) and `light` (macOS light variant). Initial value SHALL follow `prefers-color-scheme`; manual choice SHALL persist in `localStorage.theme`.

#### Scenario: First visit on a dark-preference system

- **WHEN** no `localStorage.theme` exists and the OS prefers dark
- **THEN** `<html>` has class `dark`

#### Scenario: Manual toggle

- **WHEN** the user clicks the theme toggle
- **THEN** the `<html>` class switches and `localStorage.theme` is updated
