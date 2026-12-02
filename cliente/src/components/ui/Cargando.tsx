interface Props { texto?: string }

export default function Cargando({ texto = 'Cargando…' }: Props) {
  return (
    <div className="flex items-center justify-center py-12 text-slate-500">
      <span className="animate-spin mr-2">⏳</span>
      {texto}
    </div>
  )
}
