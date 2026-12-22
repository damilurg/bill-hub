---
layout: home

hero:
  name: Bill Hub
  text: Born from clunky utility portals, built to test Go inside Next.js
  tagline: Self-hosted personal cabinet · Next.js 16.5 Go Routes · React 19.3 · TypeScript 7 · FSD · PostgreSQL 18
  actions:
    - theme: brand
      text: Tech Stack & Decisions
      link: /DECISIONS
    - theme: alt
      text: Architecture & API
      link: /DEVELOPMENT
    - theme: alt
      text: Русская версия
      link: /ru/

features:
  - title: Native Go inside Next.js 16.5
    details: All 11 API routes (route.go) and request guard (proxy.go) compile into a CGO_ENABLED=0 Go 1.26 binary inside the standalone Next.js bundle.
  - title: Feature-Sliced Design + Steiger
    details: Clean shared, entities, features, and widgets layers verified in CI with strict public APIs, import locality, and zero wildcard exports.
  - title: Full Testing Pyramid
    details: Fast Go & Node unit tests, real PostgreSQL 18 integration tests, standalone HTTP smoke tests, and Playwright Chromium E2E tests.
  - title: Supply-Chain & Runtime Hardening
    details: Exact dependency pins, pnpm 10 trustPolicy & release-age quarantine, strict CSP/CSRF/scrypt-v1 auth, and non-root read-only Docker image linted with @eslint/docker.
---
