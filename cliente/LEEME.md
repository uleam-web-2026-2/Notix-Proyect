# Notix — Cliente

Aplicación web del gestor de tableros Kanban Notix. React + TypeScript + Vite.

## Requisitos

- Node.js 20 o superior
- npm 10 o superior

## Variables de entorno

Copia `.env.example` a `.env.local` y completa:

```
VITE_API_URL=https://tu-api.onrender.com
```

Nunca pongas secretos en variables `VITE_`: se incluyen en el bundle público.

## Desarrollo

```bash
npm install
npm run dev
```

## Verificaciones

```bash
npm run build      # compila TypeScript y produce dist/
npm run palabras   # busca palabras prohibidas en los textos de la interfaz
```

## Publicación (Render)

- **Tipo:** sitio estático
- **Root Directory:** `cliente`
- **Build command:** `npm install && npm run build`
- **Publish directory:** `dist`
- **Rewrite rule:** `/*` → `/index.html`
- **Variable:** `VITE_API_URL` = URL pública del servicio de la API

## Dependencias de producción (versiones fijas)

| Paquete | Versión | Uso |
|---|---|---|
| react | 18.3.1 | UI |
| react-dom | 18.3.1 | render |
| react-router-dom | 7.18.7 | rutas |
| @tanstack/react-query | 5.66.0 | peticiones y caché |
| @dnd-kit/core | 6.3.1 | arrastrar y soltar |
| @dnd-kit/sortable | 9.0.0 | orden en columnas |

## Arquitectura

- `src/api/` — capa única de acceso a la API (único lugar con `fetch`).
- `src/types/api.ts` — tipos escritos a mano desde `docs/openapi.yaml`.
- `src/store/` — sesión (localStorage) y llegada con `?ref=` (sessionStorage).
- `src/pages/` — pantallas. `src/components/` — UI reutilizable.
- `src/hooks/useWebSocket.ts` — conexión `wss://…/ws?token=` con reconexión.

## Reglas de la interfaz

- Los correos `@notix.test` nunca se muestran en pantalla; solo el nombre.
- El plan `prueba` se muestra como «Periodo gratuito»; `pro` como «Pro».
- «Pago de prueba» es texto legítimo del formulario de pago.
- El valor de `?ref=` no se muestra; solo guarda la llegada y prellena el cupón.
- Cada pantalla tiene sus tres momentos: cargando, sin datos y error.

## Enlace de referido (cupón automático)

Cualquier URL con `?ref=` activa el cupón `BIENVENIDA10` al llegar:

```
https://notix-mycd.onrender.com/?ref=tiktok
https://notix-mycd.onrender.com/?ref=instagram
https://notix-mycd.onrender.com/?ref=correo
```

El valor después de `ref=` identifica la fuente (máximo 40 caracteres,
minúsculas, números, guiones). **No se muestra en pantalla.** Solo guarda
la fecha de llegada (`llegada_en`) y se envía al registrarse.

El cupón `BIENVENIDA10` aparece visible con `data-cupon="BIENVENIDA10"` en la
página de bienvenida, y se prellena automáticamente en el campo de cupón de la
pantalla de pago.

1. Reemplaza `PENDIENTE_URL_ABSOLUTA_DE_LA_IMAGEN` en `index.html` con la URL real de la imagen Open Graph.
2. Pega el token de Cloudflare Web Analytics en el script del `index.html` y descomenta la línea.
3. Configura `VITE_API_URL` en Render.
4. Corre `npm run palabras` y `npm run build`: ambos deben pasar.
