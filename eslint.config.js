import { defineConfig, globalIgnores } from 'eslint/config';
import docker from '@eslint/docker';

export default defineConfig([
  globalIgnores(['.next/**', 'node_modules/**', 'data/**']),
  {
    files: ['**/Dockerfile', '**/Dockerfile.*', '**/*.dockerfile', '**/Containerfile'],
    plugins: { docker },
    language: 'docker/dockerfile',
    extends: ['docker/recommended'],
  },
]);
