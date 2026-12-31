import { useState } from 'react'

export function ContainerControlPermission({
  enabled,
  onChange,
}: {
  enabled: boolean
  onChange: (enabled: boolean) => Promise<void>
}) {
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function handleChange(nextEnabled: boolean) {
    setSaving(true)
    setError(null)
    try {
      await onChange(nextEnabled)
    } catch (changeError: unknown) {
      setError(changeError instanceof Error ? changeError.message : 'Could not change container control permission.')
    } finally {
      setSaving(false)
    }
  }

  return (
    <section className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
      <label className="flex items-start gap-3">
        <input
          checked={enabled}
          className="mt-1 size-4 accent-cyan-800"
          disabled={saving}
          onChange={(event) => void handleChange(event.target.checked)}
          type="checkbox"
        />
        <span>
          <span className="block text-sm font-semibold text-slate-900">
            Allow container lifecycle control
          </span>
          <span className="mt-1 block text-xs leading-5 text-slate-600">
            When enabled, all organization members can start, stop, restart, pause,
            resume, kill, or remove containers on this host. Removed containers keep
            their Docker volumes.
          </span>
        </span>
      </label>
      {saving && <p className="mt-3 text-xs text-slate-500" role="status">Saving permission…</p>}
      {error && <p className="mt-3 text-xs text-rose-700" role="alert">{error}</p>}
    </section>
  )
}
