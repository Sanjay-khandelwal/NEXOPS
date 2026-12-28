import { useState } from 'react'
import type { InputHTMLAttributes } from 'react'
import { TextField } from './TextField'

interface PasswordFieldProps
  extends Omit<InputHTMLAttributes<HTMLInputElement>, 'id' | 'type'> {
  id: string
  label: string
  error?: string
  hint?: string
}

export function PasswordField({
  id,
  label,
  error,
  hint,
  ...inputProps
}: PasswordFieldProps) {
  const [visible, setVisible] = useState(false)

  return (
    <TextField
      {...inputProps}
      error={error}
      hint={hint}
      id={id}
      label={label}
      trailing={
        <button
          aria-label={visible ? 'Hide password' : 'Show password'}
          className="rounded-md p-1 text-slate-500 hover:text-slate-900 focus-visible:outline-2 focus-visible:outline-cyan-600"
          onClick={() => setVisible((current) => !current)}
          type="button"
        >
          {visible ? (
            <svg
              aria-hidden="true"
              className="size-5"
              fill="none"
              viewBox="0 0 24 24"
            >
              <path
                d="M3 3l18 18M10.6 10.6a2 2 0 0 0 2.8 2.8M9.9 5.2A10.7 10.7 0 0 1 12 5c5.2 0 8.6 4.1 9.5 6-.4.8-1.3 2-2.6 3.2M6.2 6.2C4.2 7.5 3 9.3 2.5 11c.9 1.9 4.3 6 9.5 6 1 0 1.9-.2 2.7-.5"
                stroke="currentColor"
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth="1.7"
              />
            </svg>
          ) : (
            <svg
              aria-hidden="true"
              className="size-5"
              fill="none"
              viewBox="0 0 24 24"
            >
              <path
                d="M2.5 12s3.4-6 9.5-6 9.5 6 9.5 6-3.4 6-9.5 6-9.5-6-9.5-6Z"
                stroke="currentColor"
                strokeWidth="1.7"
              />
              <circle
                cx="12"
                cy="12"
                r="2.5"
                stroke="currentColor"
                strokeWidth="1.7"
              />
            </svg>
          )}
        </button>
      }
      type={visible ? 'text' : 'password'}
    />
  )
}
