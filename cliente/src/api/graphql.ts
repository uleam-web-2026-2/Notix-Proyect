import { post } from './client'

// Las consultas de la hoja van aquí y en ningún otro lugar del cliente.

const CONSULTA_TAREAS_POR_COLUMNA = `
  { tareasPorColumna {
      id titulo
      columnas { id nombre tareas { id titulo estado prioridad } }
    }
  }
`

const CONSULTA_TAREAS_POR_PRIORIDAD = `
  { tareasPorPrioridad {
      id titulo
      prioridades { prioridad total }
    }
  }
`

const CONSULTA_PAGOS_POR_METODO = `
  { pagosPorMetodo { metodo cantidad montoCobrado } }
`

interface GQLResponse<T> {
  data?: T
  errors?: Array<{ message: string }>
}

async function gql<T>(consulta: string): Promise<T> {
  const resp = await post<GQLResponse<T>>('/graphql', { query: consulta })
  if (resp.errors && resp.errors.length > 0) {
    throw new Error(resp.errors[0].message)
  }
  if (!resp.data) throw new Error('Respuesta GraphQL vacía.')
  return resp.data
}

export interface TableroConColumnas {
  id: string
  titulo: string
  columnas: Array<{
    id: string
    nombre: string
    tareas: Array<{ id: string; titulo: string; estado: string; prioridad: string }>
  }>
}

export interface TableroConPrioridades {
  id: string
  titulo: string
  prioridades: Array<{ prioridad: string; total: number }>
}

export interface PagoPorMetodo {
	metodo: string
	cantidad: number
	montoCobrado: number
}

export const getTareasPorColumna = () =>
  gql<{ tareasPorColumna: TableroConColumnas[] }>(CONSULTA_TAREAS_POR_COLUMNA)

export const getTareasPorPrioridad = () =>
  gql<{ tareasPorPrioridad: TableroConPrioridades[] }>(CONSULTA_TAREAS_POR_PRIORIDAD)

export const getPagosPorMetodo = () =>
	gql<{ pagosPorMetodo: PagoPorMetodo[] }>(CONSULTA_PAGOS_POR_METODO)
