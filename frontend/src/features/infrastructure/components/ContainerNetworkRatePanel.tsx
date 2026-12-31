import { useEffect, useRef, useState } from 'react'
import type {
  ManagedAgent,
  ManagedContainer,
  ManagedContainerNetworkInterface,
  ManagedContainerNetworkMetrics,
} from '../../agents/api/agentsApi'
import { ContainerTrafficChart } from './ContainerTrafficChart'
import type { ContainerTrafficPoint } from '../containerTraffic'
import { MetricAvailabilityNotice } from './MetricAvailabilityPanel'
import { getContainerMetricAvailability } from '../metricAvailability'

interface TrafficCounters {
  receivedBytes: number
  sentBytes: number
  receivedPackets?: number
  sentPackets?: number
  receivedErrors?: number
  sentErrors?: number
  receivedDropped?: number
  sentDropped?: number
}

type ContainerRatePoint = ContainerTrafficPoint

interface ContainerTrafficSample {
  sampledAt: number
  aggregate: TrafficCounters
  interfaces: Record<string, TrafficCounters>
}

interface ContainerNetworkHistory {
  aggregate: ContainerRatePoint[]
  interfaces: Record<string, ContainerRatePoint[]>
  latestInterfaces: Record<string, ContainerRatePoint>
}

const emptyHistory: ContainerNetworkHistory = {
  aggregate: [],
  interfaces: {},
  latestInterfaces: {},
}
const maxRatePoints = 120

export function ContainerNetworkRatePanel({
  agent,
  container,
}: {
  agent: ManagedAgent
  container: ManagedContainer
}) {
  const [history, setHistory] = useState(emptyHistory)
  const previous = useRef<{ containerId: string; sample: ContainerTrafficSample | null }>({
    containerId: container.id,
    sample: null,
  })
  const network = container.metrics?.network
  const sampledAt = container.metrics?.sampled_at ? Date.parse(container.metrics.sampled_at) : Number.NaN

  useEffect(() => {
    if (previous.current.containerId !== container.id) {
      previous.current = { containerId: container.id, sample: null }
      setHistory(emptyHistory)
    }

    if (!network || network.available === false || !Number.isFinite(sampledAt)) {
      previous.current.sample = null
      return
    }

    const currentSample = toTrafficSample(network, sampledAt)
    const before = previous.current.sample
    previous.current.sample = currentSample
    if (!before || sampledAt <= before.sampledAt) {
      return
    }

    const elapsedSeconds = (sampledAt - before.sampledAt) / 1000
    if (elapsedSeconds <= 0) {
      return
    }

    const aggregateRate = toRatePoint(currentSample.aggregate, before.aggregate, sampledAt, elapsedSeconds)
    const latestInterfaces: Record<string, ContainerRatePoint> = {}
    setHistory((current) => {
      const nextInterfaces = { ...current.interfaces }
      for (const [name, counters] of Object.entries(currentSample.interfaces)) {
        const previousCounters = before.interfaces[name]
        if (!previousCounters) {
          continue
        }
        const rate = toRatePoint(counters, previousCounters, sampledAt, elapsedSeconds)
        latestInterfaces[name] = rate
        nextInterfaces[name] = [...(nextInterfaces[name] ?? []), rate].slice(-maxRatePoints)
      }

      return {
        aggregate: [...current.aggregate, aggregateRate].slice(-maxRatePoints),
        interfaces: nextInterfaces,
        latestInterfaces,
      }
    })
  }, [container.id, network, sampledAt])

  if (!network || network.available === false) {
    return (
      <MetricAvailabilityNotice
        availability={getContainerMetricAvailability('network', agent, container)}
        title="Network traffic and rates"
      />
    )
  }

  const current = history.aggregate.at(-1)
  const interfaces = network.interfaces ?? []
  const rateAvailability = getContainerMetricAvailability('networkRates', agent, container)

  return (
    <section className="space-y-4">
      {rateAvailability.state !== 'available' && (
        <MetricAvailabilityNotice availability={rateAvailability} title="Live traffic rates" />
      )}
      <ContainerTrafficChart
        counterRatesAvailable={
          network.received_errors !== undefined ||
          network.sent_errors !== undefined ||
          network.received_dropped !== undefined ||
          network.sent_dropped !== undefined
        }
        currentTotals={{
          receivedBytes: network.received_bytes,
          sentBytes: network.sent_bytes,
        }}
        points={history.aggregate}
      />
      <div className="rounded-xl border border-slate-200 bg-white p-5">
        <div className="flex flex-col gap-1 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <h2 className="font-semibold text-slate-950">Packet, error, and drop rates</h2>
            <p className="mt-1 text-xs text-slate-500">Calculated between consecutive Docker samples.</p>
          </div>
          <p className="text-xs text-slate-500">
            Sample: {Number.isFinite(sampledAt) ? new Date(sampledAt).toLocaleString() : 'Not reported'}
          </p>
        </div>
        <div className="mt-4 grid gap-3 sm:grid-cols-3">
          <RateCard
            label="Packets / second"
            received={current?.receivedPacketsPerSecond}
            sent={current?.sentPacketsPerSecond}
          />
          <RateCard
            label="Errors / second"
            received={current?.receivedErrorsPerSecond}
            sent={current?.sentErrorsPerSecond}
          />
          <RateCard
            label="Drops / second"
            received={current?.receivedDroppedPerSecond}
            sent={current?.sentDroppedPerSecond}
          />
        </div>

        <div className="mt-5 overflow-x-auto">
          <table className="w-full min-w-[700px] text-left text-sm">
            <thead className="border-b border-slate-200 text-[11px] font-semibold uppercase tracking-wide text-slate-500">
              <tr>
                <th className="py-2 pr-4">Interface</th>
                <th className="py-2 px-3">RX / TX bytes/s</th>
                <th className="py-2 px-3">RX / TX packets/s</th>
                <th className="py-2 px-3">RX / TX errors/s</th>
                <th className="py-2 pl-3">RX / TX drops/s</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {interfaces.map((item) => (
                <InterfaceRateRow item={item} key={item.name} rate={history.latestInterfaces[item.name]} />
              ))}
              {interfaces.length === 0 && (
                <tr>
                  <td className="py-4 text-sm text-slate-500" colSpan={5}>
                    Per-interface counters are not present in the latest sample.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
        {interfaces.length === 0 && (
          <div className="mt-4">
            <MetricAvailabilityNotice
              availability={getContainerMetricAvailability('networkInterfaces', agent, container)}
              title="Per-interface network rates"
            />
          </div>
        )}
        <p className="mt-4 text-xs leading-5 text-slate-500">
          Network errors here are Docker packet errors, not application request failures. Rates require two valid samples;
          samples are kept only for this browser session.
        </p>
      </div>
    </section>
  )
}

function toTrafficSample(network: ManagedContainerNetworkMetrics, sampledAt: number): ContainerTrafficSample {
  return {
    sampledAt,
    aggregate: {
      receivedBytes: network.received_bytes,
      sentBytes: network.sent_bytes,
      receivedPackets: network.received_packets,
      sentPackets: network.sent_packets,
      receivedErrors: network.received_errors,
      sentErrors: network.sent_errors,
      receivedDropped: network.received_dropped,
      sentDropped: network.sent_dropped,
    },
    interfaces: Object.fromEntries(
      (network.interfaces ?? []).map((item) => [item.name, toInterfaceCounters(item)]),
    ),
  }
}

function toInterfaceCounters(item: ManagedContainerNetworkInterface): TrafficCounters {
  return {
    receivedBytes: item.received_bytes,
    sentBytes: item.sent_bytes,
    receivedPackets: item.received_packets,
    sentPackets: item.sent_packets,
    receivedErrors: item.received_errors,
    sentErrors: item.sent_errors,
    receivedDropped: item.received_dropped,
    sentDropped: item.sent_dropped,
  }
}

function toRatePoint(
  current: TrafficCounters,
  previous: TrafficCounters,
  sampledAt: number,
  elapsedSeconds: number,
): ContainerRatePoint {
  return {
    sampledAt,
    receivedBytes: current.receivedBytes,
    sentBytes: current.sentBytes,
    receivedBytesPerSecond: counterRate(current.receivedBytes, previous.receivedBytes, elapsedSeconds) ?? 0,
    sentBytesPerSecond: counterRate(current.sentBytes, previous.sentBytes, elapsedSeconds) ?? 0,
    receivedPacketsPerSecond: counterRate(current.receivedPackets, previous.receivedPackets, elapsedSeconds),
    sentPacketsPerSecond: counterRate(current.sentPackets, previous.sentPackets, elapsedSeconds),
    receivedErrorsPerSecond: counterRate(current.receivedErrors, previous.receivedErrors, elapsedSeconds),
    sentErrorsPerSecond: counterRate(current.sentErrors, previous.sentErrors, elapsedSeconds),
    receivedDroppedPerSecond: counterRate(current.receivedDropped, previous.receivedDropped, elapsedSeconds),
    sentDroppedPerSecond: counterRate(current.sentDropped, previous.sentDropped, elapsedSeconds),
  }
}

function counterRate(current: number | undefined, previous: number | undefined, elapsedSeconds: number) {
  return current !== undefined && previous !== undefined && current >= previous
    ? (current - previous) / elapsedSeconds
    : undefined
}

function RateCard({
  label,
  received,
  sent,
}: {
  label: string
  received: number | undefined
  sent: number | undefined
}) {
  return (
    <div className="rounded-lg border border-slate-200 bg-slate-50 px-3 py-2.5">
      <p className="text-[10px] font-medium uppercase tracking-wide text-slate-500">{label}</p>
      <p className="mt-1 font-mono text-sm font-semibold text-slate-900">
        RX {formatRate(received)} · TX {formatRate(sent)}
      </p>
    </div>
  )
}

function InterfaceRateRow({
  item,
  rate,
}: {
  item: ManagedContainerNetworkInterface
  rate: ContainerRatePoint | undefined
}) {
  return (
    <tr>
      <td className="py-3 pr-4 font-mono text-xs text-slate-800">{item.name}</td>
      <td className="py-3 px-3 text-xs tabular-nums text-slate-700">
        {formatByteRate(rate?.receivedBytesPerSecond)} / {formatByteRate(rate?.sentBytesPerSecond)}
      </td>
      <td className="py-3 px-3 text-xs tabular-nums text-slate-700">
        {formatRate(rate?.receivedPacketsPerSecond)} / {formatRate(rate?.sentPacketsPerSecond)}
      </td>
      <td className="py-3 px-3 text-xs tabular-nums text-slate-700">
        {formatRate(rate?.receivedErrorsPerSecond)} / {formatRate(rate?.sentErrorsPerSecond)}
      </td>
      <td className="py-3 pl-3 text-xs tabular-nums text-slate-700">
        {formatRate(rate?.receivedDroppedPerSecond)} / {formatRate(rate?.sentDroppedPerSecond)}
      </td>
    </tr>
  )
}

function formatRate(value: number | undefined): string {
  return value === undefined ? '—' : `${value.toFixed(2)}/s`
}

function formatByteRate(value: number | undefined): string {
  if (value === undefined) {
    return '—'
  }
  return value < 1024 ? `${value.toFixed(0)} B/s` : `${(value / 1024).toFixed(1)} KiB/s`
}
