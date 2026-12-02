import React from 'react'

interface Props extends React.InputHTMLAttributes<HTMLInputElement> {
  label: string
  error?: string
  ayuda?: string
}

export default function Input({ label, error, ayuda, id, ...resto }: Props) {
  const inputId = id ?? label.toLowerCase().replace(/\s+/g, '-')
  return (
    <div className="flex flex-col gap-1">
      <label htmlFor={inputId} className="text-sm font-medium text-slate-700">
        {label}
      </label>
      <input
        {...resto}
        id={inputId}
        className={`border rounded px-3 py-2 text-slate-900 focus:outline-2 focus:outline-blue-500 ${error ? 'border-red-500' : 'border-slate-300'}`}
      />
      {ayuda && !error && <p className="text-xs text-slate-500">{ayuda}</p>}
      {error && <p className="text-xs text-red-600">{error}</p>}
    </div>
  )
}
