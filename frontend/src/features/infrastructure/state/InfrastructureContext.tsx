import { createContext, useContext, useEffect, useRef, useState } from 'react'
import { Outlet } from 'react-router-dom'
import {
  listManagedAgents,
  listOrganizationIds,
  type ManagedAgent,
  watchManagedAgentEvents,
} from '../../agents/api/agentsApi'
import { useAuth } from '../../auth/state/AuthContext'
import {
  detectInfrastructureActivity,
  type InfrastructureActivity,
} from '../activity'

interface InfrastructureContextValue {
  organizationIds: string[]
  selectedOrganizationId: string
  selectOrganization: (organizationId: string) => void
  agents: ManagedAgent[]
  isLoading: boolean
  error: string | null
  liveUpdatesConnected: boolean
  liveUpdateError: string | null
  activity: InfrastructureActivity[]
}

const InfrastructureContext = createContext<InfrastructureContextValue | null>(null)

export function InfrastructureProvider() {
  const { session } = useAuth()
  const [organizationIds, setOrganizationIds] = useState<string[]>([])
  const [selectedOrganizationId, setSelectedOrganizationId] = useState('')
  const [agents, setAgents] = useState<ManagedAgent[]>([])
  const [agentsOrganizationId, setAgentsOrganizationId] = useState('')
  const [loadingOrganizations, setLoadingOrganizations] = useState(true)
  const [agentsLoadFailed, setAgentsLoadFailed] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [liveUpdatesConnected, setLiveUpdatesConnected] = useState(false)
  const [liveUpdateError, setLiveUpdateError] = useState<string | null>(null)
  const [activity, setActivity] = useState<InfrastructureActivity[]>([])
  const previousAgentsRef = useRef<ManagedAgent[]>([])
  const hasBaselineRef = useRef(false)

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
    let loading = false
    const controller = new AbortController()
    previousAgentsRef.current = []
    hasBaselineRef.current = false
    setActivity([])
    setAgents([])
    setAgentsOrganizationId('')
    setAgentsLoadFailed(false)
    setLiveUpdatesConnected(false)

    const refreshAgents = async () => {
      if (loading) {
        return
      }
      loading = true
      try {
        const result = await listManagedAgents(session.access_token, selectedOrganizationId)
        if (active) {
          if (hasBaselineRef.current) {
            const changes = detectInfrastructureActivity(previousAgentsRef.current, result)
            if (changes.length > 0) {
              setActivity((current) => [...changes, ...current].slice(0, 100))
            }
          } else {
            hasBaselineRef.current = true
          }
          previousAgentsRef.current = result
          setAgents(result)
          setAgentsOrganizationId(selectedOrganizationId)
          setAgentsLoadFailed(false)
          setError(null)
        }
      } catch (loadError: unknown) {
        if (active) {
          setAgentsOrganizationId(selectedOrganizationId)
          setAgentsLoadFailed(true)
          setError(errorMessage(loadError, 'Could not load infrastructure data.'))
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

  const value: InfrastructureContextValue = {
    organizationIds,
    selectedOrganizationId,
    selectOrganization: setSelectedOrganizationId,
    agents,
    isLoading:
      loadingOrganizations ||
      Boolean(selectedOrganizationId && agentsOrganizationId !== selectedOrganizationId && !agentsLoadFailed),
    error,
    liveUpdatesConnected,
    liveUpdateError,
    activity,
  }

  return (
    <InfrastructureContext.Provider value={value}>
      <Outlet />
    </InfrastructureContext.Provider>
  )
}

export function useInfrastructure(): InfrastructureContextValue {
  const value = useContext(InfrastructureContext)
  if (!value) {
    throw new Error('useInfrastructure must be used within InfrastructureProvider.')
  }
  return value
}

function errorMessage(error: unknown, fallback: string): string {
  return error instanceof Error ? error.message : fallback
}
