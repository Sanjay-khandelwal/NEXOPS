import type { ReactNode } from 'react'

export function LoadingState({ dark = false }: { dark?: boolean }) {
  return (
    <div
      className={`rounded-xl border px-5 py-10 text-center text-sm ${
        dark ? 'border-slate-700 bg-[#0b1020] text-slate-400' : 'border-slate-200 bg-white text-slate-500'
      }`}
      role="status"
    >
      Loading infrastructure data…
    </div>
  )
}

export function EmptyState({
  title,
  description,
  action,
  dark = false,
}: {
  title: string
  description: string
  action?: ReactNode
  dark?: boolean
}) {
  return (
    <div className={`rounded-xl border border-dashed px-6 py-12 text-center ${
      dark ? 'border-slate-700 bg-[#0b1020]' : 'border-slate-300 bg-white'
    }`}>
      <h2 className={`font-semibold ${dark ? 'text-slate-100' : 'text-slate-900'}`}>{title}</h2>
      <p className={`mx-auto mt-2 max-w-lg text-sm leading-6 ${dark ? 'text-slate-400' : 'text-slate-500'}`}>
        {description}
      </p>
      {action && <div className="mt-4 text-sm">{action}</div>}
    </div>
  )
}
