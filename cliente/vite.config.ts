import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import { resolve } from 'path'

export default defineConfig({
  plugins: [
    react(),
    // Si VITE_CF_TOKEN está vacío en el momento de compilar, elimina el
    // script de Cloudflare del HTML para que no se cargue con token inválido.
    // Un bloqueador de anuncios puede bloquear el script externo sin afectar
    // la app (el script es de analytics, no de funcionalidad).
    {
      name: 'cf-analytics-guard',
      transformIndexHtml(html) {
        const token = process.env.VITE_CF_TOKEN ?? ''
        if (!token) {
          // Elimina el bloque <script ... cloudflareinsights ...></script>
          return html.replace(
            /<script[^>]*cloudflareinsights[^>]*>[\s\S]*?<\/script>/gi,
            '<!-- Cloudflare Analytics: VITE_CF_TOKEN no configurado -->',
          )
        }
        return html
      },
    },
  ],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src'),
    },
  },
})
