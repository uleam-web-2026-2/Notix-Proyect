# Notix — Cliente

Aplicación web del gestor de tableros Kanban Notix. React + TypeScript + Vite.

## Requisitos

- Node.js 20 o superior
- npm 10 o superior

## Variables de entorno

Copia `.env.example` a `.env.local` y completa los valores:

```
VITE_API_URL=https://tu-api.onrender.com
```

## Desarrollo

```bash
npm install
npm run dev
```

## Publicación (Render)

- **Tipo:** sitio estático
- **Root Directory:** `cliente`
- **Build command:** `npm install && npm run build`
- **Publish directory:** `dist`
- **Rewrite rule:** `/*` → `/index.html`

## Dependencias de producción (versiones fijas)

| Paquete | Versión |
|---|---|
| react | 18.3.1 |
| react-dom | 18.3.1 |
| react-router-dom | 7.18.7 |
| @tanstack/react-query | 5.66.0 |
| @dnd-kit/core | 6.3.1 |
| @dnd-kit/sortable | 9.0.0 |

## Pendiente antes de publicar

1. Reemplaza `PENDIENTE_URL_ABSOLUTA_DE_LA_IMAGEN` en `index.html` con la URL real de la imagen Open Graph.
2. Pega el token de Cloudflare Web Analytics en el script del `index.html` y descomenta la línea.
3. Actualiza `VITE_API_URL` en Render con la URL de tu servicio de API.
