import { execFileSync } from 'node:child_process'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig } from 'vite'

import { readFileSync } from 'node:fs'

const version: string = JSON.parse(readFileSync(new URL('./package.json', import.meta.url), 'utf8')).version
let revision = ''
try {
  revision = execFileSync('git', ['rev-parse', '--short=12', 'HEAD'], {
    cwd: new URL('.', import.meta.url),
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'ignore'],
  }).trim()
} catch {
  // Source archives and container builds can lack Git metadata.
}

export default defineConfig({
  plugins: [svelte()],
  define: { __DXREGIA_REVISION__: JSON.stringify(revision), __DXREGIA_VERSION__: JSON.stringify(version) },
})
