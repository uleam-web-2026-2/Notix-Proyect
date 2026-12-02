// Busca palabras prohibidas como palabras completas (sin importar
// mayúsculas) en los textos de la interfaz del cliente.
// «prueba» es legítima SOLO en «Pago de prueba».
// Sale con código 1 si encuentra alguna; 0 si está limpio.

import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join, relative } from 'node:path'

const RAIZ = 'src'
const PALABRAS = ['test', 'asdf', 'qwerty', 'lorem', 'ipsum', 'xxx', 'prueba']

// Extensiones con textos de interfaz.
const EXTENSIONES = ['.tsx', '.ts']

function listarArchivos(dir) {
  const out = []
  for (const nombre of readdirSync(dir)) {
    const ruta = join(dir, nombre)
    if (statSync(ruta).isDirectory()) {
      out.push(...listarArchivos(ruta))
    } else if (EXTENSIONES.some(e => nombre.endsWith(e))) {
      out.push(ruta)
    }
  }
  return out
}

function buscarPalabra(palabra, texto) {
  // Palabra completa: límite de palabra antes y después (Unicode).
  const re = new RegExp(`(?<![\\p{L}\\p{N}_])${palabra}(?![\\p{L}\\p{N}_])`, 'giu')
  return re.test(texto)
}

// Elimina las comparaciones de código con el valor del plan
// (=== 'prueba', PlanTablero = 'prueba') para no confundirlas con texto
// visible. Solo queda el texto que la persona ve en pantalla.
function sinCodigoDePlan(texto) {
  return texto
    .replace(/'prueba'/g, "''")          // string literal en TS
    .replace(/"prueba"/g, '""')          // string literal JSON
    .replace(/plan\s*===?\s*'prueba'/g, '')
    .replace(/PlanTablero\s*=\s*'prueba'/g, '')
    .replace(/'prueba'\s*\|\s*'pro'/g, '')
    .replace(/'pro'\s*\|\s*'prueba'/g, '')
    .replace(/\.test\(/g, '.«—»(')       // método .test() de RegExp: código, no texto
}

let hallazgos = []
for (const archivo of listarArchivos(RAIZ)) {
  const contenido = sinCodigoDePlan(readFileSync(archivo, 'utf-8'))
  for (const palabra of PALABRAS) {
    if (!buscarPalabra(palabra, contenido)) continue
    if (palabra === 'prueba') {
      // Legítima en «Pago de prueba»; ilegítima en cualquier otra frase.
      // Extrae cada línea que contiene la palabra y revisa.
      const lineas = contenido.split('\n')
      for (let i = 0; i < lineas.length; i++) {
        if (!buscarPalabra(palabra, lineas[i])) continue
        if (/pago de prueba/i.test(lineas[i])) continue // permitida
        hallazgos.push(`${relative('.', archivo)}:${i + 1} «prueba»`)
      }
      continue
    }
    hallazgos.push(`${relative('.', archivo)} «${palabra}»`)
  }
}

if (hallazgos.length > 0) {
  console.error('Palabras prohibidas encontradas en la interfaz:')
  for (const h of hallazgos) console.error(`  ${h}`)
  console.error(`\nTotal: ${hallazgos.length}. Corrige antes de publicar.`)
  process.exit(1)
} else {
  console.log(`✓ Sin palabras prohibidas en ${listarArchivos(RAIZ).length} archivos de la interfaz.`)
}
