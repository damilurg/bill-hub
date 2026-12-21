import { defineConfig } from 'vitepress';

export default defineConfig({
  title: 'Bill Hub',
  description:
    'Self-hosted utility dashboard: Next.js 16.5 Go Routes, React 19.3, TypeScript 7, FSD, PostgreSQL 18.',
  base: '/bill-hub/',
  cleanUrls: true,
  lastUpdated: true,
  ignoreDeadLinks: [/^\.\/\.\.\//, /nginx\.conf\.example$/],
  head: [['link', { rel: 'icon', type: 'image/svg+xml', href: '/bill-hub/favicon.svg' }]],
  themeConfig: {
    search: {
      provider: 'local',
      options: {
        locales: {
          ru: {
            translations: {
              button: {
                buttonText: 'Поиск',
                buttonAriaLabel: 'Поиск по документации',
              },
              modal: {
                noResultsText: 'Ничего не найдено по запросу',
                resetButtonTitle: 'Очистить запрос',
                footer: {
                  selectText: 'выбрать',
                  navigateText: 'переход',
                  closeText: 'закрыть',
                },
              },
            },
          },
        },
      },
    },
    socialLinks: [{ icon: 'github', link: 'https://github.com/damilurg/bill-hub' }],
  },
  locales: {
    root: {
      label: 'English',
      lang: 'en',
      themeConfig: {
        nav: [
          { text: 'Decisions', link: '/DECISIONS' },
          { text: 'Architecture', link: '/DEVELOPMENT' },
          { text: 'Testing', link: '/TESTING' },
          { text: 'Deployment', link: '/DEPLOYMENT' },
          { text: 'Providers', link: '/PROVIDERS' },
        ],
        sidebar: [
          {
            text: 'Engineering',
            items: [
              { text: 'Overview', link: '/' },
              { text: 'Tech Stack & Decisions (ADR)', link: '/DECISIONS' },
              { text: 'Architecture & HTTP API', link: '/DEVELOPMENT' },
              { text: 'Testing Pyramid', link: '/TESTING' },
            ],
          },
          {
            text: 'Operations & Sources',
            items: [
              { text: 'Deployment & Backups', link: '/DEPLOYMENT' },
              { text: 'Providers & Public Sources', link: '/PROVIDERS' },
            ],
          },
        ],
        footer: {
          message: 'Released under the MIT License.',
          copyright: 'Copyright © 2026 damilurg',
        },
      },
    },
    ru: {
      label: 'Русский',
      lang: 'ru',
      link: '/ru/',
      description:
        'Личный кабинет ЖКХ: Next.js 16.5 Go Routes, React 19.3, TypeScript 7, FSD, PostgreSQL 18.',
      themeConfig: {
        nav: [
          { text: 'Решения', link: '/ru/DECISIONS' },
          { text: 'Архитектура', link: '/ru/DEVELOPMENT' },
          { text: 'Тестирование', link: '/ru/TESTING' },
          { text: 'Развёртывание', link: '/ru/DEPLOYMENT' },
          { text: 'Поставщики', link: '/ru/PROVIDERS' },
        ],
        sidebar: [
          {
            text: 'Инженерия',
            items: [
              { text: 'Обзор', link: '/ru/' },
              { text: 'Технологии и решения (ADR)', link: '/ru/DECISIONS' },
              { text: 'Архитектура и HTTP API', link: '/ru/DEVELOPMENT' },
              { text: 'Пирамида тестирования', link: '/ru/TESTING' },
            ],
          },
          {
            text: 'Эксплуатация и источники',
            items: [
              { text: 'Развёртывание и бэкапы', link: '/ru/DEPLOYMENT' },
              { text: 'Поставщики и открытые данные', link: '/ru/PROVIDERS' },
            ],
          },
        ],
        outlineTitle: 'На этой странице',
        docFooter: { prev: 'Назад', next: 'Далее' },
        returnToTopLabel: 'Наверх',
        sidebarMenuLabel: 'Меню',
        darkModeSwitchLabel: 'Тема',
        footer: {
          message: 'Распространяется под лицензией MIT.',
          copyright: 'Copyright © 2026 damilurg',
        },
      },
    },
  },
});
