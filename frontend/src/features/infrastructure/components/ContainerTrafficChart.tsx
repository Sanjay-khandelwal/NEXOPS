import {
  CartesianGrid,
  Legend,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import { formatBytes } from '../metrics'
import type { ContainerTrafficPoint } from '../containerTraffic'
import { formatNetworkRate } from '../networkHistory'

export function ContainerTrafficChart({
  currentTotals,
  counterRatesAvailable,
  points,
}: {
  currentTotals: { receivedBytes: number; sentBytes: number }
  counterRatesAvailable: boolean
  points: ContainerTrafficPoint[]
}) {
  const current = points.at(-1)
  return (
    <article className="overflow-hidden rounded-xl border border-slate-200 bg-white">
      <header className="border-b border-slate-200 px-5 py-4">
        <h2 className="font-semibold text-slate-950">Container network traffic</h2>
        <p className="mt-1 text-xs text-slate-500">
          Received and transmitted Docker counters with measured throughput.
        </p>
        <div className="mt-3 flex flex-wrap gap-x-6 gap-y-2 font-mono text-xs">
          <span className="text-blue-300">
            RX {formatBytes(currentTotals.receivedBytes)} · {current ? formatNetworkRate(current.receivedBytesPerSecond) : '—'}
          </span>
          <span className="text-emerald-300">
            TX {formatBytes(currentTotals.sentBytes)} · {current ? formatNetworkRate(current.sentBytesPerSecond) : '—'}
          </span>
        </div>
      </header>
      <div className="grid gap-5 p-5 xl:grid-cols-2">
        <TrafficLineChart
          dataKeyReceived="receivedBytes"
          dataKeySent="sentBytes"
          formatValue={formatBytes}
          points={points}
          title="Cumulative I/O"
          unit="bytes"
        />
        <TrafficLineChart
          dataKeyReceived="receivedBytesPerSecond"
          dataKeySent="sentBytesPerSecond"
          formatValue={formatNetworkRate}
          points={points}
          title="Throughput"
          unit="bits per second"
        />
      </div>
      <div className="px-5 pb-5">
        <CounterRateChart counterRatesAvailable={counterRatesAvailable} points={points} />
      </div>
      <p className="px-5 pb-4 text-[11px] text-slate-500">
        I/O counters are cumulative; rates use the difference between samples. Rate history is session-only.
      </p>
    </article>
  )
}

function CounterRateChart({
  counterRatesAvailable,
  points,
}: {
  counterRatesAvailable: boolean
  points: ContainerTrafficPoint[]
}) {
  return (
    <section aria-label="Packet error and drop rates">
      <h3 className="mb-2 text-xs font-semibold uppercase tracking-wide text-slate-400">
        Packet errors and drops / second
      </h3>
      <div className="h-52 w-full">
        {points.length < 2 || !counterRatesAvailable ? (
          <div className="flex h-full items-center justify-center rounded-lg border border-dashed border-slate-200 text-center text-xs text-slate-500">
            {counterRatesAvailable
              ? 'Waiting for a second Docker sample to calculate the graph.'
              : 'Packet error and drop counters are not reported.'}
          </div>
        ) : (
          <ResponsiveContainer height="100%" width="100%">
            <LineChart
              accessibilityLayer
              data={points}
              margin={{ top: 8, right: 12, bottom: 4, left: 12 }}
            >
              <CartesianGrid stroke="#273247" strokeDasharray="3 6" vertical={false} />
              <XAxis
                axisLine={{ stroke: '#273247' }}
                dataKey="sampledAt"
                minTickGap={48}
                tick={{ fill: '#94a3b8', fontSize: 10 }}
                tickFormatter={(value: number) => formatSampleTime(value)}
                tickLine={false}
                type="number"
              />
              <YAxis
                axisLine={false}
                domain={[0, 'auto']}
                tick={{ fill: '#94a3b8', fontSize: 10 }}
                tickFormatter={(value: number) => `${value.toFixed(1)}/s`}
                tickLine={false}
                width={64}
              />
              <Tooltip
                contentStyle={{
                  backgroundColor: '#111827',
                  border: '1px solid #334155',
                  borderRadius: 8,
                  color: '#e2e8f0',
                }}
                formatter={(value, name) => [`${Number(value ?? 0).toFixed(2)}/s`, name]}
                labelFormatter={(value) => formatSampleTime(Number(value))}
              />
              <Legend wrapperStyle={{ color: '#cbd5e1', fontSize: 11 }} />
              <Line
                dataKey="receivedErrorsPerSecond"
                dot={false}
                animationDuration={450}
                isAnimationActive
                name="RX errors"
                stroke="#fb7185"
                strokeWidth={2}
                type="monotone"
              />
              <Line
                dataKey="sentErrorsPerSecond"
                dot={false}
                animationDuration={450}
                isAnimationActive
                name="TX errors"
                stroke="#f97316"
                strokeWidth={2}
                type="monotone"
              />
              <Line
                dataKey="receivedDroppedPerSecond"
                dot={false}
                animationDuration={450}
                isAnimationActive
                name="RX drops"
                stroke="#fbbf24"
                strokeWidth={2}
                type="monotone"
              />
              <Line
                dataKey="sentDroppedPerSecond"
                dot={false}
                animationDuration={450}
                isAnimationActive
                name="TX drops"
                stroke="#a3e635"
                strokeWidth={2}
                type="monotone"
              />
            </LineChart>
          </ResponsiveContainer>
        )}
      </div>
    </section>
  )
}

function TrafficLineChart({
  dataKeyReceived,
  dataKeySent,
  formatValue,
  points,
  title,
  unit,
}: {
  dataKeyReceived: 'receivedBytes' | 'receivedBytesPerSecond'
  dataKeySent: 'sentBytes' | 'sentBytesPerSecond'
  formatValue: (value: number) => string
  points: ContainerTrafficPoint[]
  title: string
  unit: string
}) {
  return (
    <section aria-label={`${title} in ${unit}`}>
      <h3 className="mb-2 text-xs font-semibold uppercase tracking-wide text-slate-400">{title}</h3>
      <div className="h-52 w-full">
        {points.length < 2 ? (
          <div className="flex h-full items-center justify-center rounded-lg border border-dashed border-slate-200 text-center text-xs text-slate-500">
            Waiting for a second Docker sample to calculate the graph.
          </div>
        ) : (
          <ResponsiveContainer height="100%" width="100%">
            <LineChart
              accessibilityLayer
              data={points}
              margin={{ top: 8, right: 12, bottom: 4, left: 12 }}
            >
              <CartesianGrid stroke="#273247" strokeDasharray="3 6" vertical={false} />
              <XAxis
                axisLine={{ stroke: '#273247' }}
                dataKey="sampledAt"
                minTickGap={48}
                tick={{ fill: '#94a3b8', fontSize: 10 }}
                tickFormatter={(value: number) => formatSampleTime(value)}
                tickLine={false}
                type="number"
              />
              <YAxis
                axisLine={false}
                domain={[0, 'auto']}
                tick={{ fill: '#94a3b8', fontSize: 10 }}
                tickFormatter={(value: number) => formatValue(value)}
                tickLine={false}
                width={74}
              />
              <Tooltip
                contentStyle={{
                  backgroundColor: '#111827',
                  border: '1px solid #334155',
                  borderRadius: 8,
                  color: '#e2e8f0',
                }}
                formatter={(value, name) => [
                  formatValue(Number(value ?? 0)),
                  name === 'received' ? 'Received / RX' : 'Transmitted / TX',
                ]}
                labelFormatter={(value) => formatSampleTime(Number(value))}
              />
              <Legend
                formatter={(value: string) => value === 'received' ? 'Received / RX' : 'Transmitted / TX'}
                wrapperStyle={{ color: '#cbd5e1', fontSize: 11 }}
              />
              <Line
                dataKey={dataKeyReceived}
                dot={false}
                animationDuration={450}
                isAnimationActive
                name="received"
                stroke="#60a5fa"
                strokeWidth={2}
                type="monotone"
              />
              <Line
                dataKey={dataKeySent}
                dot={false}
                animationDuration={450}
                isAnimationActive
                name="sent"
                stroke="#34d399"
                strokeWidth={2}
                type="monotone"
              />
            </LineChart>
          </ResponsiveContainer>
        )}
      </div>
    </section>
  )
}

function formatSampleTime(value: number): string {
  return new Date(value).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}
