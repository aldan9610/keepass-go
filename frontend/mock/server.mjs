// Visual test server: serves the built frontend with mocked Wails bindings.
// The app imports bindings from frontend/wailsjs/go/main/App.js; in the
// browser build Vite bundles them statically. To mock, we alias that path.
import { createServer } from 'vite'
import { fileURLToPath } from 'node:url'
import path from 'node:path'

const root = path.dirname(fileURLToPath(import.meta.url))

const server = await createServer({
  configFile: path.join(root, '../vite.config.ts'),
  resolve: {
    alias: [
      {
        // any import of the wailsjs App module resolves to the mock
        find: /wailsjs\/go\/main\/App$/,
        replacement: path.join(root, 'mock/App.js'),
      },
    ],
  },
  server: {
    port: 5175,
    strictPort: true,
  },
  logLevel: 'error',
})

await server.listen()
console.log('VISUAL SERVER READY on http://localhost:5175')
