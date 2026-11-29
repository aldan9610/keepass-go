// Simple static server over the prebuilt frontend for visual checks.
// The wailsjs App module is replaced by mock/App.js in-place.
import { createServer } from 'vite'
import { fileURLToPath } from 'node:url'
import path from 'node:path'

const root = path.dirname(fileURLToPath(import.meta.url))

const server = await createServer({
  configFile: path.join(root, '../vite.config.ts'),
  server: { port: 5175, strictPort: true },
  logLevel: 'error',
})

await server.listen()
console.log('VISUAL SERVER READY on http://localhost:5175')
