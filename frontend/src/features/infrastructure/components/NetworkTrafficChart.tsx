import type { NetworkRatePoint } from '../networkHistory'
import { formatNetworkRate } from '../networkHistory'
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

export function NetworkTrafficChart({
  interfaceName,
  points,
}: {
  interfaceName: string
  points: NetworkRatePoint[]
}) {
  const current = points.at(-1)
  const receivedAverage = average(points.map((point) => point.receivedBytesPerSecond))
  const sentAverage = average(points.map((point) => point.sentBytesPerSecond))
  const receivedPeak = Math.max(0, ...points.map((point) => point.receivedBytesPerSecond))
  const sentPeak = Math.max(0, ...points.map((point) => point.sentBytesPerSecond))

  return (
    <article className="overflow-hidden rounded-xl border border-slate-700 bg-[#0b1020]">
      <header className="flex flex-col gap-3 border-b border-slate-800 px-5 py-4 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <h2 className="font-semibold text-slate-100">{interfaceName}</h2>
          <p className="mt-1 text-xs text-slate-500">Estimated live throughput from Docker byte counters</p>
        </div>
        <div className="flex items-center gap-4 text-xs">
          <span className="text-blue-300">RX / In</span>
          <span className="text-emerald-300">TX / Out</span>
        </div>
      </header>
      <div className="grid gap-3 border-b border-slate-800 px-5 py-4 sm:grid-cols-3">
        <RateSummary
          label="Current RX / TX"
          received={current?.receivedBytesPerSecond}
          sent={current?.sentBytesPerSecond}
        />
        <RateSummary
          label="Average RX / TX"
          received={points.length > 0 ? receivedAverage : undefined}
          sent={points.length > 0 ? sentAverage : undefined}
        />
        <RateSummary
          label="Peak RX / TX"
          received={points.length > 0 ? receivedPeak : undefined}
          sent={points.length > 0 ? sentPeak : undefined}
        />
      </div>
      <div className="px-5 py-4">
        {points.length < 2 ? (
          <div className="flex h-52 items-center justify-center rounded-lg border border-dashed border-slate-700 text-sm text-slate-500">
            Waiting for another Docker sample to calculate throughput.
          </div>
        ) : (
          <div>
            <div className="h-56 w-full">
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
                    domain={['dataMin', 'dataMax']}
                    minTickGap={48}
                    tick={{ fill: '#94a3b8', fontSize: 11 }}
                    tickFormatter={(value: number) => formatSampleTime(value)}
                    tickLine={false}
                    type="number"
                  />
                  <YAxis
                    axisLine={false}
                    domain={[0, 'auto']}
                    tick={{ fill: '#94a3b8', fontSize: 11 }}
                    tickFormatter={(value: number) => formatNetworkRate(value)}
                    tickLine={false}
                    width={82}
                  />
                  <Tooltip
                    contentStyle={{
                      backgroundColor: '#111827',
                      border: '1px solid #334155',
                      borderRadius: 8,
                      color: '#e2e8f0',
                    }}
                    formatter={(value, name) => [
                      formatNetworkRate(Number(value ?? 0)),
                      name === 'receivedBytesPerSecond' ? 'RX / In' : 'TX / Out',
                    ]}
                    labelFormatter={(value) => formatSampleTime(Number(value))}
                  />
                  <Legend
                    formatter={(value: string) =>
                      value === 'receivedBytesPerSecond' ? 'RX / In' : 'TX / Out'
                    }
                    wrapperStyle={{ color: '#cbd5e1', fontSize: 12 }}
                  />
                  <Line
                    dataKey="receivedBytesPerSecond"
                    dot={false}
                    animationDuration={450}
                    isAnimationActive
                    name="receivedBytesPerSecond"
                    stroke="#60a5fa"
                    strokeWidth={2}
                    type="monotone"
                  />
                  <Line
                    dataKey="sentBytesPerSecond"
                    dot={false}
                    animationDuration={450}
                    isAnimationActive
                    name="sentBytesPerSecond"
                    stroke="#34d399"
                    strokeWidth={2}
                    type="monotone"
                  />
                </LineChart>
              </ResponsiveContainer>
            </div>
            <div className="mt-2 flex justify-between text-[11px] text-slate-500">
              <span>{formatSampleTime(points[0].sampledAt)}</span>
              <span>Last {points.length} samples · session only</span>
              <span>{formatSampleTime(points[points.length - 1].sampledAt)}</span>
            </div>
          </div>
        )}
      </div>
    </article>
  )
}

function RateSummary({
  label,
  received,
  sent,
}: {
  label: string
  received: number | undefined
  sent: number | undefined
}) {
  return (
    <div>
      <p className="text-[11px] font-medium uppercase tracking-wide text-slate-500">{label}</p>
      <p className="mt-1 flex flex-wrap gap-x-3 gap-y-1 font-mono text-sm">
        <span className="text-blue-300">{received === undefined ? '—' : formatNetworkRate(received)}</span>
        <span className="text-emerald-300">{sent === undefined ? '—' : formatNetworkRate(sent)}</span>
      </p>
    </div>
  )
}

function average(values: number[]): number {
  if (values.length === 0) {
    return 0
  }
  return values.reduce((total, value) => total + value, 0) / values.length
}

function formatSampleTime(value: number): string {
  return new Date(value).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}
