import { useState } from 'react'
import { useAuth } from '../../auth/state/AuthContext'
import {
  executeManagedContainerAction,
  type ManagedAgent,
  type ManagedContainer,
} from '../../agents/api/agentsApi'
import { useInfrastructure } from '../state/InfrastructureContext'

const actionLabels: Record<string, string> = {
  start: 'Start',
  stop: 'Stop',
  restart: 'Restart',
  pause: 'Pause',
  unpause: 'Resume',
  kill: 'Kill',
  remove: 'Remove',
}

export function ContainerLifecycleActions({
  agent,
  container,
}: {
  agent: ManagedAgent
  container: ManagedContainer
}) {
  const { session } = useAuth()
  const { selectedOrganizationId } = useInfrastructure()
  const [runningAction, setRunningAction] = useState('')
  const [message, setMessage] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

  if (!agent.container_control_enabled) {
    return <span className="text-xs text-slate-400">Control disabled</span>
  }
  if (agent.status !== 'online' || agent.runtime_status !== 'connected') {
    return <span className="text-xs text-slate-400">Host offline</span>
  }

  const actions =
    container.state === 'running'
      ? ['stop', 'restart', 'pause', 'kill']
      : container.state === 'paused'
        ? ['unpause', 'stop', 'restart']
        : ['start', 'remove']

  async function runAction(action: string) {
    if (!session || !selectedOrganizationId) {
      setError('Select an organization before controlling containers.')
      return
    }
    if (
      (action === 'kill' || action === 'remove') &&
      !window.confirm(
        action === 'remove'
          ? `Remove ${container.name || 'this container'}? Its Docker volumes will be kept.`
          : `Send SIGKILL to ${container.name || 'this container'}?`,
      )
    ) {
      return
    }

    setRunningAction(action)
    setMessage(null)
    setError(null)
    try {
      await executeManagedContainerAction(
        session.access_token,
        selectedOrganizationId,
        agent.id,
        container.id,
        action,
      )
      setMessage(`${actionLabels[action]} completed`)
    } catch (actionError: unknown) {
      setError(actionError instanceof Error ? actionError.message : 'Container action failed.')
    } finally {
      setRunningAction('')
    }
  }

  return (
    <div className="min-w-40 space-y-2">
      <div className="flex flex-wrap gap-1">
        {actions.map((action) => (
          <button
            className={`min-h-8 rounded-md border px-2 text-xs font-medium disabled:cursor-not-allowed disabled:opacity-50 ${
              action === 'remove' || action === 'kill'
                ? 'border-rose-200 text-rose-700 hover:bg-rose-50'
                : 'border-slate-300 text-slate-700 hover:bg-slate-100'
            }`}
            disabled={Boolean(runningAction)}
            key={action}
            onClick={() => void runAction(action)}
            type="button"
          >
            {runningAction === action ? 'Working…' : actionLabels[action]}
          </button>
        ))}
      </div>
      {message && <p className="text-xs text-emerald-700" role="status">{message}</p>}
      {error && <p className="max-w-56 text-xs text-rose-700" role="alert">{error}</p>}
    </div>
  )
}
