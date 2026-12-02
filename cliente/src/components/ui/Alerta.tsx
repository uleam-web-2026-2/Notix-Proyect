interface Props {
  tipo: 'error' | 'exito' | 'info'
  mensaje: string
}

const estilos = {
  error: 'bg-red-50 border-red-300 text-red-800',
  exito: 'bg-green-50 border-green-300 text-green-800',
  info: 'bg-blue-50 border-blue-300 text-blue-800',
}

export default function Alerta({ tipo, mensaje }: Props) {
  return (
    <div role="alert" className={`border rounded px-4 py-3 text-sm ${estilos[tipo]}`}>
      {mensaje}
    </div>
  )
}
