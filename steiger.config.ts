import { defineConfig } from 'steiger';
import fsd from '@feature-sliced/steiger-plugin';

export default defineConfig([
  ...fsd.configs.recommended,
  {
    ignores: ['**/app/**'],
  },
  {
    // Next.js App Router entrypoints live outside ./src (in root app/),
    // and this single-dashboard app intentionally keeps distinct user-action
    // features isolated even when currently mounted from one shell widget.
    rules: {
      'fsd/insignificant-slice': 'off',
      'fsd/no-wildcard-exports': 'error',
      'fsd/import-locality': 'error',
    },
  },
]);
