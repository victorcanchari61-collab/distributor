import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import laravel from 'laravel-vite-plugin'
import { defineConfig, lazyPlugins } from 'vite-plus'

export default defineConfig({
  lint: {
    ignorePatterns: ['public/**', 'storage/**'],
    options: { typeAware: true, typeCheck: true },
  },
  // El mismo estilo que el Frontend .NET (Prettier): sin punto y coma, comillas simples, 120 columnas.
  fmt: {
    printWidth: 120,
    tabWidth: 2,
    semi: false,
    singleQuote: true,
    trailingComma: 'all',
    ignorePatterns: ['**/*.md', 'resources/views/**'],
  },
  plugins: lazyPlugins(() => [
    laravel({
      input: ['resources/js/main.tsx'],
      refresh: false,
      detectTls: false,
    }),
    react(),
    tailwindcss(),
  ]),
  server: {
    host: 'localhost',
    // 5173 ya lo usa el Frontend .NET; así los dos pueden correr a la vez.
    port: 5175,
    strictPort: true,
    watch: { ignored: ['**/storage/**'] },
  },
})
