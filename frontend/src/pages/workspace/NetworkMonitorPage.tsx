import { useEffect, useMemo, useState } from 'react'
import { WorkspaceLayout } from '../../components/layout/WorkspaceLayout'
import { WorkspaceHeaderActions } from '../../components/layout/WorkspaceHeaderActions'
import { NetworkTrafficChart } from '../../features/infrastructure/components/NetworkTrafficChart'
import { AgentStatusBadge, DockerConnectionBadge } from '../../features/infrastructure/components/InfrastructureMetrics'
import { EmptyState, LoadingState } from '../../features/infrastructure/components/InfrastructureStates'
import {
  formatNetworkRate,
  getHostNetworkSnapshot,
  recordHostNetworkSnapshot,
  type NetworkHistoryByAgent,
} from '../../features/infrastructure/networkHistory'
import { useInfrastructure } from '../../features/infrastructure/state/InfrastructureContext'

export function NetworkMonitorPage() {
  const {
    agents,
    isLoading,
    selectedOrganizationId,
    selectedAgentId,
    selectAgent,
    liveUpdatesConnected,
  } = useInfrastructure()
  const selectedAgent = agents.find((agent) => agent.id === selectedAgentId)
  const [history, setHistory] = useState<NetworkHistoryByAgent>({})
  const [query, setQuery] = useState('')
  const [selectedInterfaces, setSelectedInterfaces] = useState<string[]>([])
  const selectedHistory = selectedAgentId ? history[selectedAgentId] : undefined
  const interfaceKey = (selectedHistory?.interfaces ?? []).map((item) => item.name).join('|')

  useEffect(() => {
    if (!selectedAgent) {
      return
    }
    const snapshot = getHostNetworkSnapshot(selectedAgent)
    if (snapshot) {
      setHistory((current) => recordHostNetworkSnapshot(current, selectedAgent.id, snapshot))
    }
  }, [selectedAgent])

  useEffect(() => {
    setSelectedInterfaces(interfaceKey ? interfaceKey.split('|') : [])
  }, [selectedAgentId, interfaceKey])

  const filteredAgents = useMemo(() => {
    const normalizedQuery = query.trim().toLowerCase()
    return agents.filter((agent) =>
      !normalizedQuery ||
      agent.name.toLowerCase().includes(normalizedQuery) ||
      agent.runtime.toLowerCase().includes(normalizedQuery),
    )
  }, [agents, query])
  const displayedInterfaces = (selectedHistory?.interfaces ?? []).filter((item) =>
    selectedInterfaces.includes(item.name),
  )

  function toggleInterface(name: string) {
    setSelectedInterfaces((current) =>
      current.includes(name)
        ? current.filter((item) => item !== name)
        : [...current, name],
    )
  }

  return (
    <WorkspaceLayout
      activeSection="network"
      contentWidth="wide"
      headerActions={<WorkspaceHeaderActions />}
    >
      <div className="space-y-5">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <p className="text-xs font-semibold uppercase tracking-[0.14em] text-cyan-800">Infrastructure / Network</p>
            <h1 className="mt-1 text-2xl font-semibold tracking-tight text-slate-950">Network monitor</h1>
            <p className="mt-1 text-sm text-slate-500">
              Live interface traffic derived from Docker network byte counters.
            </p>
          </div>
          <div className="flex items-center gap-2 text-xs">
            <span className={`size-2 rounded-full ${liveUpdatesConnected ? 'bg-emerald-500' : 'bg-amber-500'}`} />
            <span className="text-slate-600">{liveUpdatesConnected ? 'Live updates connected' : 'Reconnecting to live updates'}</span>
          </div>
        </div>

        {isLoading ? (
          <LoadingState />
        ) : !selectedOrganizationId ? (
          <EmptyState title="No organization selected" description="This account is not linked to an active organization." />
        ) : agents.length === 0 ? (
          <EmptyState title="No Docker hosts" description="Connect a Docker host before monitoring interface traffic." />
        ) : (
          <div className="grid gap-4 xl:grid-cols-[270px_minmax(0,1fr)]">
            <aside className="overflow-hidden rounded-xl border border-slate-700 bg-[#0b1020] text-slate-100">
              <div className="border-b border-slate-800 p-4">
                <h2 className="font-semibold">Docker hosts</h2>
                <p className="mt-1 text-xs text-slate-500">{agents.length} enrolled</p>
                <input
                  aria-label="Filter Docker hosts"
                  className="mt-3 min-h-9 w-full rounded-md border border-slate-700 bg-[#11182a] px-3 text-sm text-slate-100 placeholder:text-slate-500 focus:border-cyan-500 focus:outline-none"
                  onChange={(event) => setQuery(event.target.value)}
                  placeholder="Filter hosts…"
                  type="search"
                  value={query}
                />
              </div>
              <div className="max-h-[68vh] space-y-1 overflow-y-auto p-2">
                {filteredAgents.map((agent) => {
                  const snapshot = getHostNetworkSnapshot(agent)
                  const isSelected = agent.id === selectedAgentId
                  return (
                    <button
                      aria-pressed={isSelected}
                      className={`w-full rounded-lg border p-3 text-left transition ${
                        isSelected
                          ? 'border-slate-500 bg-[#182136]'
                          : 'border-transparent hover:bg-[#11182a]'
                      }`}
                      key={agent.id}
                      onClick={() => selectAgent(agent.id)}
                      type="button"
                    >
                      <span className="flex items-center justify-between gap-2">
                        <span className="truncate text-sm font-medium">{agent.name}</span>
                        <span className={`size-2 shrink-0 rounded-full ${
                          agent.status === 'online' && agent.runtime_status === 'connected'
                            ? 'bg-emerald-400'
                            : 'bg-slate-500'
                        }`} />
                      </span>
                      <span className="mt-1 flex items-center justify-between text-[11px] text-slate-500">
                        <span className="capitalize">{agent.runtime}</span>
                        <span>{snapshot?.interfaces.length ?? 0} interfaces</span>
                      </span>
                    </button>
                  )
                })}
                {filteredAgents.length === 0 && (
                  <p className="px-3 py-6 text-center text-xs text-slate-500">No hosts match this filter.</p>
                )}
              </div>
            </aside>

            <main className="min-w-0 space-y-4">
              {!selectedAgent ? (
                <div className="flex min-h-64 items-center justify-center rounded-xl border border-slate-700 bg-[#0b1020] p-8 text-center text-sm text-slate-400">
                  Select a host from the list to inspect its live network interfaces.
                </div>
              ) : selectedAgent.runtime !== 'docker' ? (
                <div className="rounded-xl border border-slate-200 bg-white p-6">
                  <h2 className="font-semibold text-slate-950">Runtime telemetry unavailable</h2>
                  <p className="mt-1 text-sm text-slate-500">
                    Network monitoring currently requires a Docker agent. {selectedAgent.runtime} collection is not enabled.
                  </p>
                </div>
              ) : (
                <>
                  <section className="rounded-xl border border-slate-700 bg-[#0b1020] p-5 text-slate-100">
                    <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
                      <div>
                        <p className="text-xs font-medium uppercase tracking-wide text-slate-500">Selected host</p>
                        <h2 className="mt-1 text-lg font-semibold">{selectedAgent.name}</h2>
                        <p className="mt-1 font-mono text-xs text-slate-500">{selectedAgent.id}</p>
                      </div>
                      <div className="flex flex-wrap gap-2">
                        <AgentStatusBadge status={selectedAgent.status} />
                        <DockerConnectionBadge status={selectedAgent.runtime_status} />
                        <span className="rounded-full border border-slate-700 px-3 py-1 text-xs text-slate-300">
                          Live · last 30 minutes
                        </span>
                      </div>
                    </div>
                    <div className="mt-5 grid gap-3 sm:grid-cols-3">
                      <DarkSummary label="Interfaces" value={String(selectedHistory?.interfaces.length ?? 0)} />
                      <DarkSummary
                        label="Current RX total"
                        value={formatNetworkRate(displayedInterfaces.reduce(
                          (total, item) => total + (selectedHistory?.rates[item.name]?.at(-1)?.receivedBytesPerSecond ?? 0),
                          0,
                        ))}
                      />
                      <DarkSummary
                        label="Current TX total"
                        value={formatNetworkRate(displayedInterfaces.reduce(
                          (total, item) => total + (selectedHistory?.rates[item.name]?.at(-1)?.sentBytesPerSecond ?? 0),
                          0,
                        ))}
                      />
                    </div>
                  </section>

                  <section className="rounded-xl border border-slate-200 bg-white p-4">
                    <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                      <div>
                        <h2 className="text-sm font-semibold text-slate-900">Interfaces</h2>
                        <p className="mt-1 text-xs text-slate-500">Choose which interfaces to plot.</p>
                      </div>
                      <p className="text-xs text-slate-500">RX = inbound · TX = outbound</p>
                    </div>
                    {(selectedHistory?.interfaces ?? []).length === 0 ? (
                      <p className="mt-4 text-sm text-slate-500">No interface counters reported yet.</p>
                    ) : (
                      <div className="mt-3 flex flex-wrap gap-2">
                        {selectedHistory?.interfaces.map((item) => (
                          <button
                            aria-pressed={selectedInterfaces.includes(item.name)}
                            className={`rounded-full border px-3 py-1.5 text-xs font-medium transition ${
                              selectedInterfaces.includes(item.name)
                                ? 'border-cyan-800 bg-cyan-50 text-cyan-950'
                                : 'border-slate-300 text-slate-600 hover:bg-slate-50'
                            }`}
                            key={item.name}
                            onClick={() => toggleInterface(item.name)}
                            type="button"
                          >
                            {item.name}
                          </button>
                        ))}
                      </div>
                    )}
                  </section>

                  {displayedInterfaces.map((item) => (
                    <NetworkTrafficChart
                      interfaceName={item.name}
                      key={item.name}
                      points={selectedHistory?.rates[item.name] ?? []}
                    />
                  ))}
                  {selectedHistory && displayedInterfaces.length === 0 && (
                    <div className="rounded-xl border border-dashed border-slate-300 bg-white p-8 text-center text-sm text-slate-500">
                      Select at least one interface to show its traffic.
                    </div>
                  )}
                  <p className="text-xs leading-5 text-slate-500">
                    Rates are calculated from cumulative Docker counters. Samples and charts remain in this browser session; historical data is not persisted.
                    Per-interface visibility depends on the Docker network driver.
                  </p>
                </>
              )}
            </main>
          </div>
        )}
      </div>
    </WorkspaceLayout>
  )
}

function DarkSummary({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-lg border border-slate-800 bg-[#11182a] px-3 py-2.5">
      <p className="text-[10px] font-medium uppercase tracking-wide text-slate-500">{label}</p>
      <p className="mt-1 font-mono text-sm font-semibold text-slate-100">{value}</p>
    </div>
  )
}
