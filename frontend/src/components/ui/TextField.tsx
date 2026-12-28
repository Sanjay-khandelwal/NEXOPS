import type { InputHTMLAttributes, ReactNode } from 'react'

interface TextFieldProps extends InputHTMLAttributes<HTMLInputElement> {
  id: string
  label: string
  error?: string
  hint?: string
  trailing?: ReactNode
}

export function TextField({
  error,
  hint,
  id,
  label,
  trailing,
  ...inputProps
}: TextFieldProps) {
  const descriptionId = error ? `${id}-error` : hint ? `${id}-hint` : undefined

  return (
    <div className="space-y-2">
      <label className="block text-sm font-medium text-slate-800" htmlFor={id}>
        {label}
      </label>
      <div className="relative">
        <input
          {...inputProps}
          aria-describedby={descriptionId}
          aria-invalid={Boolean(error)}
          className={`min-h-12 w-full rounded-xl border bg-white px-4 py-3 text-sm text-slate-950 outline-none transition placeholder:text-slate-400 focus:border-cyan-600 focus:ring-4 focus:ring-cyan-600/10 ${
            error ? 'border-rose-400' : 'border-slate-200'
          } ${trailing ? 'pr-12' : ''}`}
          id={id}
        />
        {trailing && (
          <div className="absolute inset-y-0 right-3 flex items-center">
            {trailing}
          </div>
        )}
      </div>
      {error && (
        <p className="text-xs text-rose-700" id={`${id}-error`}>
          {error}
        </p>
      )}
      {!error && hint && (
        <p className="text-xs text-slate-500" id={`${id}-hint`}>
          {hint}
        </p>
      )}
    </div>
  )
}
