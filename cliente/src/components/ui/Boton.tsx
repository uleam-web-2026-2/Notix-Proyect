import React from 'react'

interface Props extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variante?: 'primario' | 'secundario' | 'peligro'
  cargando?: boolean
}

export default function Boton({
  variante = 'primario',
  cargando = false,
  children,
  disabled,
  ...resto
}: Props) {
  const base = 'inline-flex items-center gap-2 px-4 py-2 rounded font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2'
  const variantes = {
    primario: 'bg-blue-600 text-white hover:bg-blue-700 focus-visible:outline-blue-600',
    secundario: 'bg-white text-slate-700 border border-slate-300 hover:bg-slate-50',
    peligro: 'bg-red-600 text-white hover:bg-red-700 focus-visible:outline-red-600',
  }
  return (
    <button
      {...resto}
      disabled={disabled || cargando}
      className={`${base} ${variantes[variante]} ${disabled || cargando ? 'opacity-50 cursor-not-allowed' : ''}`}
    >
      {cargando ? 'Cargando…' : children}
    </button>
  )
}
