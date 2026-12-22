---
layout: home

hero:
  name: Bill Hub
  text: Из боли неудобных госсервисов ЖКХ — в живой стенд Go внутри Next.js
  tagline: Личный self-hosted кабинет · Next.js 16.5 Go Routes · React 19.3 · TypeScript 7 · FSD · PostgreSQL 18
  actions:
    - theme: brand
      text: Технологии и решения
      link: /ru/DECISIONS
    - theme: alt
      text: Архитектура и API
      link: /ru/DEVELOPMENT
    - theme: alt
      text: English Docs
      link: /

features:
  - title: Нативный Go внутри Next.js 16.5
    details: Все 11 API-роутов (route.go) и прокси (proxy.go) компилируются в бинарник Go 1.26 (CGO_ENABLED=0) внутри standalone-сборки Next.js.
  - title: Feature-Sliced Design + Steiger
    details: Чёткие слои shared, entities, features и widgets со строгими публичными API, проверкой локальности импортов и запретом wildcard-экспортов.
  - title: Полная пирамида тестирования
    details: Быстрые юнит-тесты Go и Node 24, интеграционные тесты PostgreSQL 18, HTTP smoke-тест standalone и браузерные E2E-тесты на Playwright.
  - title: Безопасность (ИБ) и контейнеризация
    details: Точно зафиксированные версии, pnpm 10 trustPolicy и карантин релизов, CSP/CSRF/scrypt-v1 и read-only Docker-образ с жёстким @eslint/docker.
---
