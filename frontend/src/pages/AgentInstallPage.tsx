import { useState } from 'react'
import { Link } from 'react-router-dom'
import { AuthLayout } from '../components/layout/AuthLayout'

const installCommand = `cd backend/services/docker-agent
export DOCKER_SOCKET_PATH=/var/run/docker.sock
export DOCKER_GID="$(stat -c '%g' "$DOCKER_SOCKET_PATH")"
docker compose up --build -d`

const healthCommand = 'curl http://127.0.0.1:8085/health'

export function AgentInstallPage() {
  const [selectedRuntime, setSelectedRuntime] = useState('')
  const [showInstructions, setShowInstructions] = useState(false)
  const [copyError, setCopyError] = useState<string | null>(null)
  const [copied, setCopied] = useState<string | null>(null)

  async function copyCommand(label: string, command: string) {
    setCopyError(null)
    setCopied(null)
    try {
      await navigator.clipboard.writeText(command)
      setCopied(label)
    } catch {
      setCopyError('Clipboard access was denied. Select and copy the command instead.')
    }
  }

  return (
    <AuthLayout>
      <Link
        className="text-sm font-medium text-cyan-800 hover:text-cyan-950"
        to="/workspace"
      >
        ← Back to workspace
      </Link>

      <div className="mt-6">
        <p className="mb-2 text-xs font-semibold uppercase tracking-[0.16em] text-cyan-700">
          Agent setup
        </p>
        <h1 className="text-3xl font-semibold tracking-tight text-slate-950">
          {showInstructions ? 'Install your agent' : 'Choose an agent'}
        </h1>
        <p className="mt-3 text-sm leading-6 text-slate-600">
          {showInstructions
            ? 'Run these steps on the Linux host that has access to Docker.'
            : 'Select the runtime installed on the host you want to connect.'}
        </p>
      </div>

      <ol aria-label="Setup progress" className="mt-6 flex items-center gap-2 text-xs">
        <li
          aria-current={showInstructions ? undefined : 'step'}
          className={`rounded-full px-3 py-2 font-semibold ${showInstructions ? 'bg-slate-100 text-slate-500' : 'bg-cyan-100 text-cyan-900'}`}
        >
          1. Select runtime
        </li>
        <li
          aria-current={showInstructions ? 'step' : undefined}
          className={`rounded-full px-3 py-2 font-semibold ${showInstructions ? 'bg-cyan-100 text-cyan-900' : 'bg-slate-100 text-slate-500'}`}
        >
          2. Install
        </li>
      </ol>

      {!showInstructions ? (
        <section aria-label="Available agent runtimes" className="mt-6 space-y-3">
          <label
            className={`block cursor-pointer rounded-2xl border p-4 transition ${selectedRuntime === 'docker' ? 'border-cyan-600 bg-cyan-50 ring-2 ring-cyan-100' : 'border-slate-200 bg-white hover:border-slate-300'}`}
          >
            <span className="flex items-start gap-3">
              <input
                checked={selectedRuntime === 'docker'}
                className="mt-1 accent-cyan-700"
                name="agent-runtime"
                onChange={() => setSelectedRuntime('docker')}
                type="radio"
                value="docker"
              />
              <span>
                <span className="block font-semibold text-slate-950">
                  Docker agent
                </span>
                <span className="mt-1 block text-sm leading-5 text-slate-600">
                  Installs on a Linux Docker host and reads containers through
                  the Docker socket.
                </span>
                <span className="mt-3 inline-flex rounded-full bg-emerald-100 px-2.5 py-1 text-xs font-semibold text-emerald-800">
                  Installation steps available
                </span>
              </span>
            </span>
          </label>

          <div className="rounded-2xl border border-dashed border-slate-300 bg-slate-50 p-4">
            <p className="font-semibold text-slate-700">Kubernetes agent</p>
            <p className="mt-1 text-sm leading-5 text-slate-500">
              Not available yet. Select Docker to continue.
            </p>
          </div>

          <button
            className="mt-2 inline-flex min-h-12 w-full items-center justify-center rounded-xl bg-slate-950 px-5 py-3 text-sm font-semibold text-white transition hover:bg-slate-800 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-cyan-600 disabled:cursor-not-allowed disabled:opacity-50"
            disabled={selectedRuntime !== 'docker'}
            onClick={() => setShowInstructions(true)}
            type="button"
          >
            Continue to installation
          </button>
        </section>
      ) : (
        <section className="mt-6 space-y-5">
          <div
            className="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm leading-6 text-amber-900"
            role="status"
          >
            Current limitation: this installs the standalone Docker agent. It
            serves its local API but does not yet enroll with Agent Connector
            or appear in the NEXOPS agent list.
          </div>

          <div className="rounded-2xl border border-slate-200 bg-white p-4">
            <h2 className="font-semibold text-slate-950">Before you start</h2>
            <ul className="mt-3 list-disc space-y-2 pl-5 text-sm leading-5 text-slate-600">
              <li>Use a Linux host with Docker Engine and Docker Compose.</li>
              <li>Run the command from a NEXOPS source checkout.</li>
              <li>
                Docker socket access is highly privileged; install only on a
                host where you trust this agent.
              </li>
            </ul>
          </div>

          <CommandBlock
            copied={copied === 'install'}
            description="Build and start the Docker agent from the project checkout:"
            error={copyError}
            label="Install command"
            onCopy={() => void copyCommand('install', installCommand)}
            value={installCommand}
          />

          <CommandBlock
            copied={copied === 'health'}
            description="Run this on the Docker host to check the agent and Docker connection:"
            error={copyError}
            label="Verify installation"
            onCopy={() => void copyCommand('health', healthCommand)}
            value={healthCommand}
          />

          {copied && (
            <p aria-live="polite" className="text-sm text-emerald-700" role="status">
              Command copied.
            </p>
          )}
          {copyError && (
            <p aria-live="polite" className="text-sm text-rose-700" role="alert">
              {copyError}
            </p>
          )}

          <button
            className="inline-flex min-h-11 w-full items-center justify-center rounded-xl border border-slate-300 bg-white px-4 py-2 text-sm font-semibold text-slate-700 transition hover:bg-slate-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-cyan-600"
            onClick={() => setShowInstructions(false)}
            type="button"
          >
            Back to agent selection
          </button>

          <p className="text-xs leading-5 text-slate-500">
            Customer self-service image downloads will be available after a
            versioned Docker agent image is published.
          </p>
        </section>
      )}
    </AuthLayout>
  )
}

interface CommandBlockProps {
  copied: boolean
  description: string
  error: string | null
  label: string
  onCopy: () => void
  value: string
}

function CommandBlock({
  copied,
  description,
  error,
  label,
  onCopy,
  value,
}: CommandBlockProps) {
  return (
    <div className="rounded-2xl border border-slate-200 bg-white p-4">
      <div className="flex items-start justify-between gap-3">
        <div>
          <h2 className="font-semibold text-slate-950">{label}</h2>
          <p className="mt-1 text-sm leading-5 text-slate-600">{description}</p>
        </div>
        <button
          aria-label={`Copy ${label.toLowerCase()} command`}
          className="shrink-0 rounded-lg border border-slate-300 px-3 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-cyan-600"
          onClick={onCopy}
          type="button"
        >
          {copied && !error ? 'Copied' : 'Copy'}
        </button>
      </div>
      <pre className="mt-3 overflow-x-auto rounded-xl bg-slate-950 p-3 text-xs leading-5 text-slate-100">
        <code>{value}</code>
      </pre>
    </div>
  )
}
