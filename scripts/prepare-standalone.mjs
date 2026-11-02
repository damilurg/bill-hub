import { cpSync, existsSync, mkdirSync, readFileSync, realpathSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, join, resolve } from 'node:path';

mkdirSync('.next/standalone/.next', { recursive: true });
cpSync('public', '.next/standalone/public', { recursive: true });
cpSync('.next/static', '.next/standalone/.next/static', { recursive: true });

// Ensure `pg` and its transitive runtime dependencies are available for standalone
// preflight/migrate scripts, working with both pnpm (.pnpm store) and flat node_modules.
function copyPkgTree(pkgName, fromFile = resolve('package.json'), seen = new Set()) {
  if (seen.has(pkgName)) return;
  const req = createRequire(fromFile);
  let pkgJsonPath;
  try {
    pkgJsonPath = realpathSync(req.resolve(`${pkgName}/package.json`));
  } catch {
    return;
  }
  seen.add(pkgName);
  const srcDir = dirname(pkgJsonPath);
  const dstDir = join('.next/standalone/node_modules', pkgName);
  if (!existsSync(dstDir)) {
    mkdirSync(dstDir, { recursive: true });
    cpSync(srcDir, dstDir, { recursive: true, dereference: true });
  }
  const pkg = JSON.parse(readFileSync(pkgJsonPath, 'utf8'));
  for (const dep of Object.keys(pkg.dependencies || {})) {
    copyPkgTree(dep, pkgJsonPath, seen);
  }
}

copyPkgTree('pg');
