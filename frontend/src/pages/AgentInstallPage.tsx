import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { WorkspaceLayout } from '../components/layout/WorkspaceLayout'
import { useAuth } from '../features/auth/state/AuthContext'
import {
  createEnrollmentToken,
  listOrganizationIds,
  replaceEnrollmentToken,
} from '../features/agents/api/agentsApi'

type SetupStep = 1 | 2 | 3
const dockerAgentImage =
  import.meta.env.VITE_DOCKER_AGENT_IMAGE?.trim() ||
  'sanjay932/nexops:tagname'

export function AgentInstallPage() {
  const { session } = useAuth()
  const [step, setStep] = useState<SetupStep>(1)
  const [organizationIds, setOrganizationIds] = useState<string[]>([])
  const [selectedOrganizationId, setSelectedOrganizationId] = useState('')
  const [agentName, setAgentName] = useState(createDefaultHostLabel)
  const [containerControlEnabled, setContainerControlEnabled] = useState(true)
  const managerURL = getPublicManagerURL()
  const [enrollmentToken, setEnrollmentToken] = useState('')
  const [expiresAt, setExpiresAt] = useState('')
  const [loadingOrganizations, setLoadingOrganizations] = useState(true)
  const [creatingToken, setCreatingToken] = useState(false)
  const [resettingToken, setResettingToken] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [copyState, setCopyState] = useState<
    'idle' | 'token' | 'save' | 'install' | 'health' | 'cleanup' | 'failed'
  >('idle')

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
          setError(errorMessage(loadError, 'Could not load your organizations.'))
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

  const installScript = `set -e
AGENT_MANAGER_URL=${shellQuote(managerURL)}
AGENT_ENROLLMENT_TOKEN_FILE=/etc/nexops/docker-agent/enrollment-token
DOCKER_SOCKET_PATH=/var/run/docker.sock
DOCKER_GID="$(stat -c '%g' "$DOCKER_SOCKET_PATH")"
read -r -s -p 'Paste the one-time enrollment token, then press Enter: ' AGENT_ENROLLMENT_TOKEN
printf '\\n'
if [ -z "$AGENT_ENROLLMENT_TOKEN" ]; then
  printf 'Enrollment token cannot be empty.\\n' >&2
  exit 1
fi
sudo install -d -o root -g 10001 -m 0750 /etc/nexops/docker-agent
printf '%s' "$AGENT_ENROLLMENT_TOKEN" | sudo tee /etc/nexops/docker-agent/enrollment-token >/dev/null
unset AGENT_ENROLLMENT_TOKEN
sudo chown root:10001 /etc/nexops/docker-agent/enrollment-token
sudo chmod 0440 /etc/nexops/docker-agent/enrollment-token
if ! sudo test -s "$AGENT_ENROLLMENT_TOKEN_FILE"; then
  printf 'Enrollment token file is empty after saving it.\\n' >&2
  exit 1
fi
docker volume create nexops-docker-agent-state
if docker container inspect nexops-docker-agent >/dev/null 2>&1; then
  printf 'An existing Docker agent container was found. Replace it? [y/N] '
  read -r replace_existing
  case "$replace_existing" in
    y|Y) docker rm -f nexops-docker-agent ;;
    *) printf 'Install cancelled; existing container was left unchanged.\\n'; exit 1 ;;
  esac
fi
docker run -d --name nexops-docker-agent \\
  --restart unless-stopped \\
  --user 10001:10001 \\
  --group-add "$DOCKER_GID" \\
  --read-only --tmpfs /tmp --cap-drop ALL \\
  --security-opt no-new-privileges:true \\
  -p 127.0.0.1:8085:8085 \\
  -e DOCKER_HOST=unix:///var/run/docker.sock \\
  -e AGENT_MANAGER_URL="$AGENT_MANAGER_URL" \\
  -e AGENT_ENROLLMENT_TOKEN_FILE=/run/secrets/agent_enrollment_token \\
  -e AGENT_STATE_DIR=/var/lib/docker-agent \\
  -e OTEL_EXPORTER_OTLP_ENDPOINT \\
  -e OTEL_EXPORTER_OTLP_METRICS_ENDPOINT \\
  -v /var/run/docker.sock:/var/run/docker.sock:ro \\
  -v nexops-docker-agent-state:/var/lib/docker-agent \\
  -v "$AGENT_ENROLLMENT_TOKEN_FILE:/run/secrets/agent_enrollment_token:ro" \\
  ${shellQuote(dockerAgentImage)}`
  const installCommand = `bash -c ${shellQuote(installScript)}`

  if (!session) {
    return null
  }

  async function handleGenerateToken(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!session) {
      return
    }
    setError(null)
    setEnrollmentToken('')
    setCopyState('idle')
    if (!selectedOrganizationId) {
      setError('No default organization is available for this account.')
      return
    }
    const trimmedName = agentName.trim()
    if (!trimmedName || trimmedName.length > 128) {
      setError('Enter an agent name with 1 to 128 characters.')
      return
    }
    if (!managerURL) {
      setError('Docker Connector is not configured for this NEXOPS deployment.')
      return
    }
    let parsedManagerURL: URL
    try {
      parsedManagerURL = new URL(managerURL)
    } catch {
      setError('Docker Connector is not configured correctly. Contact your NEXOPS administrator.')
      return
    }
    const isLocalDockerDesktopURL =
      import.meta.env.DEV &&
      parsedManagerURL.hostname === 'host.docker.internal' &&
      parsedManagerURL.protocol === 'http:'
    if (
      !isLocalDockerDesktopURL &&
      (isLocalhost(parsedManagerURL.hostname) || parsedManagerURL.protocol !== 'https:')
    ) {
      setError('Docker Connector is not configured for remote installation. Contact your NEXOPS administrator.')
      return
    }

    setCreatingToken(true)
    try {
      const result = await createEnrollmentToken(
        session.access_token,
        selectedOrganizationId,
        trimmedName,
        containerControlEnabled,
      )
      setEnrollmentToken(result.enrollment_token)
      setExpiresAt(result.expires_at)
      setStep(3)
    } catch (createError: unknown) {
      setError(errorMessage(createError, 'Could not create an enrollment token.'))
    } finally {
      setCreatingToken(false)
    }
  }

  async function copyValue(
    label: 'token' | 'install' | 'health' | 'cleanup',
    value: string,
  ) {
    setCopyState('idle')
    try {
      await navigator.clipboard.writeText(value)
      setCopyState(label)
    } catch {
      setCopyState('failed')
    }
  }

  async function handleResetToken() {
    if (!session || !selectedOrganizationId || !enrollmentToken) {
      return
    }
    setError(null)
    setResettingToken(true)
    try {
      const result = await replaceEnrollmentToken(
        session.access_token,
        selectedOrganizationId,
        agentName.trim(),
        enrollmentToken,
        containerControlEnabled,
      )
      setEnrollmentToken(result.enrollment_token)
      setExpiresAt(result.expires_at)
      setCopyState('idle')
    } catch (resetError: unknown) {
      setError(errorMessage(resetError, 'Could not reset the enrollment token.'))
    } finally {
      setResettingToken(false)
    }
  }

  return (
    <WorkspaceLayout activeSection="agents">
      <div className="flex flex-col justify-between gap-5 border-b border-slate-200 pb-6 sm:flex-row sm:items-end">
        <div>
          <Link className="text-sm font-medium text-slate-500 hover:text-slate-900" to="/workspace">
            Connectors
          </Link>
          <p className="mt-5 text-sm font-medium text-cyan-800">Docker connector</p>
          <h1 className="mt-1 text-3xl font-semibold tracking-tight text-slate-950">
            Connect a Docker host
          </h1>
          <p className="mt-2 max-w-2xl text-sm leading-6 text-slate-600">
            Install one lightweight connector on each Linux Docker host you
            want to manage.
          </p>
        </div>
        <span className="inline-flex w-fit items-center gap-2 rounded-full bg-emerald-50 px-3 py-1.5 text-xs font-semibold text-emerald-800 ring-1 ring-inset ring-emerald-200">
          Docker connector
        </span>
      </div>

      <ol aria-label="Docker Connector setup steps" className="mt-6 grid gap-2 sm:grid-cols-3">
        <StepIndicator active={step === 1} complete={step > 1} number="01" title="Connector" />
        <StepIndicator active={step === 2} complete={step > 2} number="02" title="Host details" />
        <StepIndicator active={step === 3} complete={false} number="03" title="Install" />
      </ol>

      {error && (
        <p
          aria-live="assertive"
          className="mt-5 rounded-lg border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800"
          role="alert"
        >
          {error}
        </p>
      )}

      <section className="mt-6 rounded-xl border border-slate-200 bg-white p-5 shadow-sm sm:p-7">
        {step === 1 && (
          <>
            <SectionHeading
              eyebrow="Step 1"
              title="Select a connector"
              description="Choose the infrastructure runtime to connect to your NEXOPS workspace."
            />
            <div className="mt-6 grid gap-3 md:grid-cols-2">
              <button
                aria-pressed="true"
                className="rounded-xl border border-slate-900 bg-white p-5 text-left ring-1 ring-slate-900"
                type="button"
              >
                <span className="flex items-center justify-between">
                  <span className="font-semibold text-slate-950">Docker Connector</span>
                  <span className="rounded-full bg-emerald-50 px-2.5 py-1 text-xs font-semibold text-emerald-800">
                    Available
                  </span>
                </span>
                <span className="mt-2 block text-sm leading-5 text-slate-600">
                  Connects one Linux Docker host to your NEXOPS workspace.
                </span>
              </button>
              <div className="rounded-xl border border-slate-200 bg-slate-50 p-5">
                <span className="flex items-center justify-between">
                  <span className="font-semibold text-slate-700">Kubernetes</span>
                  <span className="rounded-full bg-slate-200 px-2.5 py-1 text-xs font-semibold text-slate-600">
                    Coming later
                  </span>
                </span>
                <span className="mt-2 block text-sm leading-5 text-slate-500">
                  Kubernetes agent installation is not available yet.
                </span>
              </div>
            </div>
            <button
              className="mt-6 inline-flex min-h-11 items-center justify-center rounded-lg bg-slate-900 px-4 text-sm font-semibold text-white hover:bg-slate-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-cyan-700"
              onClick={() => {
                setError(null)
                setStep(2)
              }}
              type="button"
            >
              Continue
            </button>
          </>
        )}

        {step === 2 && (
          <form className="space-y-5" onSubmit={(event) => void handleGenerateToken(event)}>
            <SectionHeading
              eyebrow="Step 2"
              title="Configure the Docker host"
              description="Your connector is attached to your organization automatically. Each host gets a one-use enrollment token."
            />

            {loadingOrganizations ? (
              <p className="text-sm text-slate-500" role="status">Loading organizations…</p>
            ) : organizationIds.length === 0 ? (
              <p className="rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">
                Your account has no active organizations. Join or create an
                organization before connecting a Docker host.
              </p>
            ) : (
              <div className="rounded-lg bg-slate-50 px-4 py-3 text-sm text-slate-600">
                This connector will be added to your default organization automatically.
              </div>
            )}

            <label className="block">
              <span className="mb-1.5 block text-sm font-medium text-slate-800">
                Host label
              </span>
              <input
                autoComplete="off"
                className="min-h-11 w-full rounded-lg border border-slate-300 px-3 text-sm text-slate-900 focus:border-cyan-700 focus:outline-none focus:ring-2 focus:ring-cyan-100"
                maxLength={128}
                onChange={(event) => setAgentName(event.target.value)}
                required
                value={agentName}
              />
              <span className="mt-1 block text-xs text-slate-500">
                A default label is generated. You can change it to identify this server.
              </span>
            </label>

            <label className="flex items-start gap-3 rounded-lg border border-amber-200 bg-amber-50 p-4">
              <input
                checked={containerControlEnabled}
                className="mt-1 size-4 accent-cyan-800"
                onChange={(event) => setContainerControlEnabled(event.target.checked)}
                type="checkbox"
              />
              <span>
                <span className="block text-sm font-semibold text-slate-900">
                  Allow container lifecycle control
                </span>
                <span className="mt-1 block text-xs leading-5 text-slate-700">
                  Enabled by default for new agents. All members of this organization can
                  start, stop, restart, pause, resume, kill, or remove containers on this
                  host. Removing a container does not remove its volumes. Uncheck to keep
                  this host inventory-only.
                </span>
              </span>
            </label>

            {!managerURL && (
              <p className="rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">
                A public HTTPS Docker Connector URL is unavailable. Local development
                cannot use localhost for customer installs; configure
                VITE_AGENT_CONNECTOR_PUBLIC_URL or deploy behind the NEXOPS HTTPS domain.
              </p>
            )}

            <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-between">
              <button
                className="min-h-11 rounded-lg border border-slate-300 px-4 text-sm font-semibold text-slate-700 hover:bg-slate-50"
                onClick={() => setStep(1)}
                type="button"
              >
                Back
              </button>
              <button
                className="min-h-11 rounded-lg bg-slate-900 px-4 text-sm font-semibold text-white hover:bg-slate-700 disabled:cursor-not-allowed disabled:opacity-50"
                disabled={
                  creatingToken ||
                  loadingOrganizations ||
                  organizationIds.length === 0 ||
                  !managerURL
                }
                type="submit"
              >
                {creatingToken ? 'Preparing connector…' : 'Prepare Docker Connector'}
              </button>
            </div>
          </form>
        )}

        {step === 3 && (
          <div className="space-y-6">
            <SectionHeading
              eyebrow="Step 3"
              title="Install the Docker Connector"
              description={`Host “${agentName.trim()}” is ready. Run the commands on that Linux Docker server.`}
            />

            <div className="rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm leading-5 text-amber-950">
              The enrollment token is shown only once and expires at{' '}
              <time dateTime={expiresAt}>{new Date(expiresAt).toLocaleString()}</time>.
              Keep it private.
            </div>

            <div className="rounded-xl border border-slate-200 p-4">
              <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
                <div>
                  <h2 className="text-sm font-semibold text-slate-900">One-time enrollment token</h2>
                  <p className="mt-1 text-xs text-slate-500">
                    Paste this into the hidden prompt in the server terminal.
                  </p>
                </div>
                <button
                  className="min-h-9 rounded-lg border border-slate-300 px-3 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                  onClick={() => void copyValue('token', enrollmentToken)}
                  type="button"
                >
                  Copy token
                </button>
              </div>
              <code className="mt-3 block overflow-x-auto rounded-lg bg-slate-950 p-3 font-mono text-sm text-slate-100">
                {enrollmentToken}
              </code>
            </div>
            <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
              <p className="text-sm text-slate-600">
                Resetting immediately invalidates this unused token and creates a replacement.
              </p>
              <button
                className="min-h-9 rounded-lg border border-slate-300 px-3 text-xs font-semibold text-slate-700 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-50"
                disabled={resettingToken}
                onClick={() => void handleResetToken()}
                type="button"
              >
                {resettingToken ? 'Resetting token…' : 'Reset token'}
              </button>
            </div>

            <div className="rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm leading-5 text-amber-950">
              The Docker socket grants broad control over the host. The permission above
              gates Manager-issued lifecycle commands; the socket itself is not a
              read-only Docker API. Only install this agent on a server you administer
              and trust.
            </div>

            <div
              className="rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm leading-5 text-amber-950"
              role="status"
            >
              Confirm that <code>{dockerAgentImage}</code> is available to this
              Docker host before running the install command.
            </div>

            <p className="text-sm leading-5 text-slate-600">
              Optional OpenTelemetry export: set <code>OTEL_EXPORTER_OTLP_ENDPOINT</code>{' '}
              in the host shell before running this command. Dashboard CPU metrics work
              without an external collector.
            </p>

            <CommandBlock
              copied={copyState === 'install'}
              description="Copy this single command into the Linux Docker host terminal. It securely prompts for the token, saves it, and starts the agent."
              label="Install and start the Docker agent"
              onCopy={() => void copyValue('install', installCommand)}
              value={installCommand}
            />

            <CommandBlock
              copied={copyState === 'health'}
              description="Run on the Docker host to confirm the agent can reach Docker."
              label="Verify the agent"
              onCopy={() => void copyValue('health', 'curl http://127.0.0.1:8085/health')}
              value="curl http://127.0.0.1:8085/health"
            />

            <CommandBlock
              copied={copyState === 'cleanup'}
              description="After the dashboard shows the agent online, clear the one-time token file."
              label="Remove the one-time token"
              onCopy={() => void copyValue(
                'cleanup',
                'sudo truncate -s 0 "$AGENT_ENROLLMENT_TOKEN_FILE"',
              )}
              value='sudo truncate -s 0 "$AGENT_ENROLLMENT_TOKEN_FILE"'
            />

            {copyState !== 'idle' && copyState !== 'failed' && (
              <p aria-live="polite" className="text-sm text-emerald-700" role="status">
                Copied to clipboard.
              </p>
            )}
            {copyState === 'failed' && (
              <p aria-live="assertive" className="text-sm text-rose-700" role="alert">
                Could not access the clipboard. Select and copy the text instead.
              </p>
            )}

            <button
              className="min-h-10 rounded-lg border border-slate-300 px-3 text-sm font-semibold text-slate-700 hover:bg-slate-50"
              onClick={() => {
                setStep(2)
                setEnrollmentToken('')
                setExpiresAt('')
              }}
              type="button"
            >
              Start over
            </button>
          </div>
        )}
      </section>

      <p className="mt-4 text-xs leading-5 text-slate-500">
        Image: <code>{dockerAgentImage}</code>.{' '}
        Set <code>VITE_DOCKER_AGENT_IMAGE</code> in the frontend build
        environment to change it.
      </p>
    </WorkspaceLayout>
  )
}

function StepIndicator({
  active,
  complete,
  number,
  title,
}: {
  active: boolean
  complete: boolean
  number: string
  title: string
}) {
  return (
    <li
      aria-current={active ? 'step' : undefined}
      className={`flex items-center gap-3 rounded-lg border px-3 py-2.5 ${
        active
          ? 'border-slate-900 bg-white'
          : complete
            ? 'border-emerald-200 bg-emerald-50'
            : 'border-slate-200 bg-slate-100'
      }`}
    >
      <span className="font-mono text-xs font-semibold text-slate-500">{number}</span>
      <span className="text-sm font-medium text-slate-800">{title}</span>
    </li>
  )
}

function SectionHeading({
  description,
  eyebrow,
  title,
}: {
  description: string
  eyebrow: string
  title: string
}) {
  return (
    <div>
      <p className="text-xs font-semibold uppercase tracking-[0.12em] text-cyan-800">
        {eyebrow}
      </p>
      <h2 className="mt-1 text-xl font-semibold tracking-tight text-slate-950">{title}</h2>
      <p className="mt-2 max-w-2xl text-sm leading-6 text-slate-600">{description}</p>
    </div>
  )
}

function CommandBlock({
  copied,
  description,
  label,
  onCopy,
  value,
}: {
  copied: boolean
  description: string
  label: string
  onCopy: () => void
  value: string
}) {
  return (
    <div className="rounded-xl border border-slate-200 p-4">
      <div className="flex flex-col justify-between gap-2 sm:flex-row sm:items-start">
        <div>
          <h2 className="text-sm font-semibold text-slate-900">{label}</h2>
          <p className="mt-1 text-sm leading-5 text-slate-600">{description}</p>
        </div>
        <button
          className="min-h-9 shrink-0 rounded-lg border border-slate-300 px-3 text-xs font-semibold text-slate-700 hover:bg-slate-50"
          onClick={onCopy}
          type="button"
        >
          {copied ? 'Copied' : 'Copy'}
        </button>
      </div>
      <pre className="mt-3 max-h-80 overflow-auto rounded-lg bg-slate-950 p-4 text-xs leading-5 text-slate-100">
        <code>{value}</code>
      </pre>
    </div>
  )
}

function shellQuote(value: string): string {
  return `'${value.replace(/'/g, "'\\''")}'`
}

function createDefaultHostLabel(): string {
  const suffix = Math.random().toString(36).slice(2, 8)
  return `docker-host-${suffix}`
}

function getPublicManagerURL(): string {
  const configuredURL = import.meta.env.VITE_AGENT_CONNECTOR_PUBLIC_URL?.trim()
  if (configuredURL) {
    return configuredURL
  }
  if (
    import.meta.env.PROD &&
    window.location.protocol === 'https:' &&
    !isLocalhost(window.location.hostname)
  ) {
    return window.location.origin
  }
  return ''
}

function isLocalhost(hostname: string): boolean {
  return hostname === 'localhost' || hostname === '127.0.0.1' || hostname === '::1'
}

function errorMessage(error: unknown, fallback: string): string {
  return error instanceof Error ? error.message : fallback
}
