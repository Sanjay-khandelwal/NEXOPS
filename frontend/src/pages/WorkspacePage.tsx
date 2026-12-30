import { Fragment, useEffect, useState, type ReactNode } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { WorkspaceLayout } from '../components/layout/WorkspaceLayout'
import { useAuth } from '../features/auth/state/AuthContext'
import {
  listManagedAgents,
  listOrganizationIds,
  type ManagedAgent,
  type ManagedContainerPort,
  watchManagedAgentEvents,
} from '../features/agents/api/agentsApi'

export function WorkspacePage() {
  const { logout, session } = useAuth()
  const navigate = useNavigate()
  const [organizationIds, setOrganizationIds] = useState<string[]>([])
  const [selectedOrganizationId, setSelectedOrganizationId] = useState('')
  const [agents, setAgents] = useState<ManagedAgent[]>([])
  const [agentsOrganizationId, setAgentsOrganizationId] = useState('')
  const [agentsLoadFailed, setAgentsLoadFailed] = useState(false)
  const [liveUpdatesConnected, setLiveUpdatesConnected] = useState(false)
  const [liveUpdateError, setLiveUpdateError] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loadingOrganizations, setLoadingOrganizations] = useState(true)
  const [isLoggingOut, setIsLoggingOut] = useState(false)
  const loadingAgents = Boolean(
    selectedOrganizationId && agentsOrganizationId !== selectedOrganizationId,
  )

  useEffect(() => {
    if (!session) {
      return
    }
    let active = true
    void listOrganizationIds(session.access_token)
      .then((ids) => {
        if (!active) {
          return
        }
        setOrganizationIds(ids)
        const preferred = session.user.default_organization_id
        setSelectedOrganizationId(
          preferred && ids.includes(preferred) ? preferred : (ids[0] ?? ''),
        )
        setError(null)
      })
      .catch((loadError: unknown) => {
        if (active) {
          setError(errorMessage(loadError, 'Could not load organizations.'))
        }
      })
      .finally(() => {
        if (active) {
          setLoadingOrganizations(false)
        }
      })
    return () => {
      active = false
    }
  }, [session])

  useEffect(() => {
    if (!session || !selectedOrganizationId) {
      return
    }
    let active = true
    const controller = new AbortController()
    let loading = false
    const refreshAgents = async () => {
      if (loading) {
        return
      }
      loading = true
      try {
        const result = await listManagedAgents(session.access_token, selectedOrganizationId)
        if (active) {
          setAgents(result)
          setAgentsOrganizationId(selectedOrganizationId)
          setAgentsLoadFailed(false)
          setError(null)
        }
      } catch (loadError: unknown) {
        if (active) {
          setAgentsOrganizationId(selectedOrganizationId)
          setAgentsLoadFailed(true)
          setError(errorMessage(loadError, 'Could not load managed agents.'))
        }
      } finally {
        loading = false
      }
    }
    void refreshAgents()
    const waitBeforeReconnect = () =>
      new Promise<void>((resolve) => {
        const finish = () => {
          window.clearTimeout(reconnectTimer)
          controller.signal.removeEventListener('abort', finish)
          resolve()
        }
        const reconnectTimer = window.setTimeout(finish, 3000)
        controller.signal.addEventListener('abort', finish, { once: true })
      })
    const connectToLiveUpdates = async () => {
      while (active) {
        try {
          await watchManagedAgentEvents(
            session.access_token,
            selectedOrganizationId,
            controller.signal,
            () => {
              if (active) {
                setLiveUpdatesConnected(true)
                setLiveUpdateError(null)
              }
            },
            () => void refreshAgents(),
          )
          if (active) {
            throw new Error('Live update stream closed.')
          }
        } catch (watchError: unknown) {
          if (!active) {
            return
          }
          setLiveUpdatesConnected(false)
          setLiveUpdateError(errorMessage(watchError, 'Live updates disconnected.'))
          await waitBeforeReconnect()
        }
      }
    }
    void connectToLiveUpdates()
    return () => {
      active = false
      controller.abort()
    }
  }, [selectedOrganizationId, session])

  if (!session) {
    return null
  }

  async function handleLogout() {
    setIsLoggingOut(true)
    setError(null)
    try {
      await logout()
      navigate('/login', { replace: true })
    } catch (logoutError) {
      setError(errorMessage(logoutError, 'Logout could not be completed.'))
    } finally {
      setIsLoggingOut(false)
    }
  }

  return (
    <WorkspaceLayout
      activeSection="overview"
      headerActions={
        <>
          <span className="hidden text-sm text-slate-500 sm:block">
            {session.user.email}
          </span>
          <button
            className="rounded-lg border border-slate-300 px-3 py-2 text-sm font-medium text-slate-700 transition hover:bg-slate-50 disabled:opacity-50"
            disabled={isLoggingOut}
            onClick={() => void handleLogout()}
            type="button"
          >
            {isLoggingOut ? 'Signing out…' : 'Sign out'}
          </button>
        </>
      }
    >
      <div className="flex flex-col justify-between gap-5 sm:flex-row sm:items-end">
        <div>
          <p className="text-sm font-medium text-cyan-800">Overview</p>
          <h1 className="mt-1 text-3xl font-semibold tracking-tight text-slate-950">
            Good to see you, {session.user.full_name}
          </h1>
          <p className="mt-2 text-sm text-slate-600">
            Manage the infrastructure connectors connected to your organization.
          </p>
        </div>
        <Link
          className="inline-flex min-h-11 items-center justify-center rounded-lg bg-slate-900 px-4 py-2 text-sm font-semibold text-white transition hover:bg-slate-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-cyan-700"
          to="/workspace/agents/install"
        >
          Connect Docker host
        </Link>
      </div>

      {error && (
        <p
          aria-live="assertive"
          className="mt-6 rounded-lg border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800"
          role="alert"
        >
          {error}
        </p>
      )}

      <section className="mt-8 rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h2 className="font-semibold text-slate-950">Docker connectors</h2>
            <p className="mt-1 text-sm text-slate-500">
              Host health and live container inventory.
            </p>
          </div>
          <div className="text-sm">
            <span className={liveUpdatesConnected ? 'text-emerald-700' : 'text-amber-700'} role="status">
              {liveUpdatesConnected ? 'Live updates connected' : 'Connecting to live updates…'}
            </span>
            {liveUpdateError && (
              <p className="mt-1 text-xs text-rose-700">{liveUpdateError} Retrying…</p>
            )}
          </div>
          {organizationIds.length > 1 && (
            <label className="text-sm text-slate-600">
              <span className="sr-only">Organization</span>
              <select
                className="min-h-10 max-w-full rounded-lg border border-slate-300 bg-white px-3 text-sm text-slate-800 focus:border-cyan-700 focus:outline-none focus:ring-2 focus:ring-cyan-100"
                onChange={(event) => setSelectedOrganizationId(event.target.value)}
                value={selectedOrganizationId}
              >
                {organizationIds.map((id) => (
                  <option key={id} value={id}>
                    Organization {id}
                  </option>
                ))}
              </select>
            </label>
          )}
        </div>

        {loadingOrganizations || loadingAgents ? (
          <p className="mt-6 text-sm text-slate-500" role="status">
            Loading agent status…
          </p>
        ) : !selectedOrganizationId ? (
          <p className="mt-6 rounded-lg bg-slate-50 px-4 py-5 text-sm text-slate-600">
            No active organization is linked to this account.
          </p>
        ) : agentsLoadFailed ? (
          <p className="mt-6 rounded-lg bg-slate-50 px-4 py-5 text-sm text-slate-600">
            Agent data could not be loaded. Check Agent Connector availability and try again.
          </p>
        ) : agentsOrganizationId !== selectedOrganizationId || agents.length === 0 ? (
          <div className="mt-6 rounded-lg border border-dashed border-slate-300 bg-slate-50 px-4 py-7 text-center">
            <p className="font-medium text-slate-800">No Docker hosts connected yet</p>
            <p className="mt-1 text-sm text-slate-500">
              Connect a Docker host to begin monitoring its availability.
            </p>
            <Link
              className="mt-4 inline-flex min-h-10 items-center rounded-lg border border-slate-300 bg-white px-3 text-sm font-semibold text-slate-700 hover:bg-slate-100"
              to="/workspace/agents/install"
            >
              Connect a Docker host
            </Link>
          </div>
        ) : (
          <div className="mt-5 overflow-x-auto">
            <table className="w-full min-w-[640px] border-collapse text-left text-sm">
              <thead>
                <tr className="border-b border-slate-200 text-xs uppercase tracking-wide text-slate-500">
                  <th className="pb-3 pr-4 font-semibold">Host</th>
                  <th className="pb-3 pr-4 font-semibold">Runtime</th>
                  <th className="pb-3 pr-4 font-semibold">Status</th>
                  <th className="pb-3 pr-4 font-semibold">Docker connection</th>
                  <th className="pb-3 font-semibold">Last check-in</th>
                </tr>
              </thead>
              <tbody>
                {agents.map((agent) => (
                  <Fragment key={agent.id}>
                    <tr className="border-b border-slate-100">
                      <td className="py-4 pr-4">
                        <p className="font-medium text-slate-900">{agent.name}</p>
                        <p className="mt-1 font-mono text-xs text-slate-500">{agent.id}</p>
                      </td>
                      <td className="py-4 pr-4 capitalize text-slate-600">{agent.runtime}</td>
                      <td className="py-4 pr-4">
                        <AgentStatus status={agent.status} />
                      </td>
                      <td className="py-4 pr-4">
                        <DockerConnectionStatus status={agent.runtime_status} />
                      </td>
                      <td className="py-4 text-slate-600">
                        {agent.last_seen_at ? new Date(agent.last_seen_at).toLocaleString() : '—'}
                      </td>
                    </tr>
                    <tr className="border-b border-slate-200 last:border-0">
                      <td className="px-3 py-4 sm:px-5" colSpan={5}>
                        <div className="rounded-lg bg-slate-50 p-4">
                          <div className="flex flex-col justify-between gap-1 sm:flex-row sm:items-center">
                            <h3 className="text-sm font-semibold text-slate-900">
                              Containers ({agent.containers?.length ?? 0})
                            </h3>
                            <p className="text-xs text-slate-500">
                              Inventory updated{' '}
                              {agent.container_inventory_at
                                ? new Date(agent.container_inventory_at).toLocaleString()
                                : 'waiting for first report'}
                            </p>
                          </div>
                          {!agent.container_inventory_at ? (
                            <p className="mt-3 text-sm text-slate-500">
                              Waiting for the Docker agent to report container inventory.
                            </p>
                          ) : (
                            <ContainerInventory containers={agent.containers ?? []} />
                          )}
                        </div>
                      </td>
                    </tr>
                  </Fragment>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </WorkspaceLayout>
  )
}

function ContainerInventory({
  containers,
}: {
  containers: NonNullable<ManagedAgent['containers']>
}) {
  if (containers.length === 0) {
    return (
      <p className="mt-3 text-sm text-slate-500">
        No containers were reported by this Docker host.
      </p>
    )
  }

  const runningContainers = containers.filter((container) => container.state === 'running')
  const measuredContainers = containers.filter((container) => container.metrics_available)
  const cpuPercent = measuredContainers.reduce(
    (total, container) => total + (container.cpu_percent ?? 0),
    0,
  )
  const cpuCount = measuredContainers.reduce(
    (count, container) => Math.max(count, container.cpu_count ?? 0),
    0,
  )
  const memoryUsage = measuredContainers.reduce(
    (total, container) => total + (container.memory_usage ?? 0),
    0,
  )
  return (
    <>
      <div className="mt-4 grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <InventoryMetric label="Running" value={`${runningContainers.length} / ${containers.length}`} />
        <InventoryMetric
          label="Aggregate CPU"
          value={measuredContainers.length > 0 ? `${cpuPercent.toFixed(1)}%` : '—'}
          detail={cpuCount > 0 ? `of ${cpuCount * 100}% available` : 'Waiting for samples'}
        />
        <InventoryMetric
          label="Container memory"
          value={measuredContainers.length > 0 ? formatBytes(memoryUsage) : '—'}
          detail="combined usage across sampled containers"
        />
        <InventoryMetric
          label="Resource samples"
          value={`${measuredContainers.length} / ${runningContainers.length}`}
          detail="running containers"
        />
      </div>
      <div className="mt-3 grid gap-3 md:grid-cols-2 xl:grid-cols-3">
        {containers.map((container) => (
          <article
            className="min-w-0 rounded-lg border border-slate-200 bg-white p-4"
            key={container.id}
          >
            <div className="flex items-start justify-between gap-3">
              <h4 className="break-all font-semibold text-slate-900">
                {container.name || 'Unnamed container'}
              </h4>
              <span
                className={`shrink-0 rounded-full px-2 py-1 text-[11px] font-medium capitalize ${
                  container.state === 'running'
                    ? 'bg-emerald-50 text-emerald-800'
                    : 'bg-slate-100 text-slate-700'
                }`}
              >
                {container.state || 'unknown'}
              </span>
            </div>
            <dl className="mt-3 grid grid-cols-2 gap-x-3 gap-y-3 text-xs">
              <ContainerDetail label="CPU">
                {container.metrics_available
                  ? `${(container.cpu_percent ?? 0).toFixed(1)}%`
                  : 'No sample'}
              </ContainerDetail>
              <ContainerDetail label="Memory">
                {container.metrics_available
                  ? `${formatBytes(container.memory_usage ?? 0)} / ${formatBytes(container.memory_limit ?? 0)}`
                  : 'No sample'}
              </ContainerDetail>
              <ContainerDetail label="Last started">
                {formatStartedAt(container.started_at)}
              </ContainerDetail>
              <ContainerDetail label="Restarts">
                {container.restart_count ?? '—'}
              </ContainerDetail>
              <ContainerDetail label="Network received">
                {container.metrics_available ? formatBytes(container.network_rx ?? 0) : '—'}
              </ContainerDetail>
              <ContainerDetail label="Network sent">
                {container.metrics_available ? formatBytes(container.network_tx ?? 0) : '—'}
              </ContainerDetail>
              <div className="col-span-2">
                <dt className="font-medium text-slate-500">Ports</dt>
                <dd className="mt-1 break-words text-slate-700">
                  {(container.ports ?? []).length > 0
                    ? container.ports?.map(formatPort).join(', ')
                    : 'None published'}
                </dd>
              </div>
              <div className="col-span-2">
                <dt className="font-medium text-slate-500">Image</dt>
                <dd className="mt-0.5 break-all text-slate-700">{container.image}</dd>
              </div>
              <div className="col-span-2">
                <dt className="font-medium text-slate-500">Status · ID</dt>
                <dd className="mt-0.5 break-all font-mono text-slate-700">
                  {container.status} · {container.id}
                </dd>
              </div>
            </dl>
          </article>
        ))}
      </div>
    </>
  )
}

function InventoryMetric({
  label,
  value,
  detail,
}: {
  label: string
  value: string
  detail?: string
}) {
  return (
    <div className="rounded-lg border border-slate-200 bg-white p-3">
      <p className="text-xs font-medium text-slate-500">{label}</p>
      <p className="mt-1 text-lg font-semibold text-slate-900">{value}</p>
      {detail && <p className="mt-0.5 text-xs text-slate-500">{detail}</p>}
    </div>
  )
}

function ContainerDetail({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="min-w-0">
      <dt className="font-medium text-slate-500">{label}</dt>
      <dd className="mt-0.5 break-words text-slate-700">{children}</dd>
    </div>
  )
}

function formatBytes(bytes: number): string {
  if (bytes < 1024) {
    return `${bytes} B`
  }
  const units = ['KB', 'MB', 'GB', 'TB']
  let value = bytes / 1024
  let unitIndex = 0
  while (value >= 1024 && unitIndex < units.length - 1) {
    value /= 1024
    unitIndex += 1
  }
  return `${value.toFixed(1)} ${units[unitIndex]}`
}

function formatPort(port: ManagedContainerPort): string {
  const target = `${port.private_port}/${port.protocol}`
  if (!port.public_port) {
    return `${target} (not published)`
  }
  const address = port.ip || '0.0.0.0'
  return `${address}:${port.public_port} → ${target}`
}

function formatStartedAt(value: string | undefined): string {
  if (!value || value.startsWith('0001-01-01')) {
    return '—'
  }
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '—' : date.toLocaleString()
}

function AgentStatus({ status }: { status: ManagedAgent['status'] }) {
  const styles: Record<string, string> = {
    online: 'bg-emerald-50 text-emerald-800 ring-emerald-200',
    pending: 'bg-amber-50 text-amber-800 ring-amber-200',
    offline: 'bg-slate-100 text-slate-700 ring-slate-200',
    revoked: 'bg-rose-50 text-rose-800 ring-rose-200',
  }
  return (
    <span
      className={`inline-flex rounded-full px-2.5 py-1 text-xs font-semibold capitalize ring-1 ring-inset ${styles[status] ?? styles.offline}`}
    >
      {status}
    </span>
  )
}

function DockerConnectionStatus({ status }: { status: string }) {
  const styles: Record<string, string> = {
    connected: 'bg-emerald-50 text-emerald-800 ring-emerald-200',
    unreachable: 'bg-rose-50 text-rose-800 ring-rose-200',
  }
  const label =
    status === 'connected'
      ? 'Connected'
      : status === 'unreachable'
        ? 'Unreachable'
        : 'Waiting for check-in'

  return (
    <span
      className={`inline-flex rounded-full px-2.5 py-1 text-xs font-semibold ring-1 ring-inset ${styles[status] ?? 'bg-slate-100 text-slate-700 ring-slate-200'}`}
    >
      {label}
    </span>
  )
}

function errorMessage(error: unknown, fallback: string): string {
  return error instanceof Error ? error.message : fallback
}
