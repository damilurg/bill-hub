import { defineConfig, globalIgnores } from 'eslint/config';
import docker from '@eslint/docker';

export default defineConfig([
  globalIgnores(['.next/**', 'node_modules/**', 'data/**', 'docs/.vitepress/dist/**']),
  {
    files: ['**/Dockerfile', '**/Dockerfile.*', '**/*.dockerfile', '**/Containerfile'],
    plugins: { docker },
    language: 'docker/dockerfile',
    extends: ['docker/recommended'],
    rules: {
      'docker/prefer-exec-form': 'error',
    },
  },
]);
