import { useCallback, useEffect, useRef, useState } from 'react'
import { Outlet } from 'react-router-dom'
import {
  listManagedAgents,
  listOrganizationIds,
  setAgentContainerControlEnabled,
  type ManagedAgent,
  type ManagedContainerEvent,
  watchManagedAgentEvents,
} from '../../agents/api/agentsApi'
import { useAuth } from '../../auth/state/AuthContext'
import {
  createContainerEventActivity,
  detectInfrastructureActivity,
  type InfrastructureActivity,
} from '../activity'
import { getHostNetworkSnapshot, recordHostNetworkSnapshot, type NetworkHistoryByAgent } from '../networkHistory'
import {
  InfrastructureContext,
  type InfrastructureContextValue,
} from './InfrastructureContext'

export function InfrastructureProvider() {
  const { session } = useAuth()
  const [organizationIds, setOrganizationIds] = useState<string[]>([])
  const [selectedOrganizationId, setSelectedOrganizationId] = useState('')
  const [selectedAgentId, setSelectedAgentId] = useState('')
  const [agents, setAgents] = useState<ManagedAgent[]>([])
  const [networkHistory, setNetworkHistory] = useState<NetworkHistoryByAgent>({})
  const [agentsOrganizationId, setAgentsOrganizationId] = useState('')
  const [loadingOrganizations, setLoadingOrganizations] = useState(true)
  const [agentsLoadFailed, setAgentsLoadFailed] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [liveUpdatesConnected, setLiveUpdatesConnected] = useState(false)
  const [liveUpdateError, setLiveUpdateError] = useState<string | null>(null)
  const [activity, setActivity] = useState<InfrastructureActivity[]>([])
  const previousAgentsRef = useRef<ManagedAgent[]>([])
  const hasBaselineRef = useRef(false)
  const liveUpdatesConnectedRef = useRef(false)

  const selectOrganization = useCallback((organizationId: string) => {
    previousAgentsRef.current = []
    hasBaselineRef.current = false
    setActivity([])
    setAgents([])
    setAgentsOrganizationId('')
    setNetworkHistory({})
    setSelectedAgentId('')
    setAgentsLoadFailed(false)
    setLiveUpdatesConnected(false)
    liveUpdatesConnectedRef.current = false
    setError(null)
    setSelectedOrganizationId(organizationId)
  }, [])

  const selectAgent = useCallback((agentId: string) => {
    setSelectedAgentId(agentId)
  }, [])

  const updateContainerControl = useCallback(
    async (agentId: string, enabled: boolean) => {
      if (!session || !selectedOrganizationId) {
        throw new Error('Select an organization before changing agent permissions.')
      }
      await setAgentContainerControlEnabled(
        session.access_token,
        selectedOrganizationId,
        agentId,
        enabled,
      )
      setAgents((current) =>
        current.map((agent) =>
          agent.id === agentId
            ? { ...agent, container_control_enabled: enabled }
            : agent,
        ),
      )
    },
    [selectedOrganizationId, session],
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
        selectOrganization(preferred && ids.includes(preferred) ? preferred : (ids[0] ?? ''))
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
  }, [selectOrganization, session])

  useEffect(() => {
    if (!session || !selectedOrganizationId) {
      return
    }
    let active = true
    let loading = false
    const controller = new AbortController()

    const refreshAgents = async () => {
      if (loading) {
        return
      }
      loading = true
      try {
        const result = await listManagedAgents(session.access_token, selectedOrganizationId)
        if (active) {
          if (hasBaselineRef.current) {
            const changes = detectInfrastructureActivity(
              previousAgentsRef.current,
              result,
              !liveUpdatesConnectedRef.current,
            )
            if (changes.length > 0) {
              setActivity((current) => [...changes, ...current].slice(0, 100))
            }
          } else {
            hasBaselineRef.current = true
          }
          previousAgentsRef.current = result
          setAgents(result)
          setNetworkHistory((current) =>
            result.reduce((history, agent) => {
              const snapshot = getHostNetworkSnapshot(agent)
              return snapshot
                ? recordHostNetworkSnapshot(history, agent.id, snapshot)
                : history
            }, current),
          )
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
                liveUpdatesConnectedRef.current = true
                setLiveUpdatesConnected(true)
                setLiveUpdateError(null)
              }
            },
            () => void refreshAgents(),
            (event: ManagedContainerEvent) => {
              if (!active) {
                return
              }
              const agentName =
                previousAgentsRef.current.find((agent) => agent.id === event.agent_id)?.name ??
                event.agent_id
              const activity = createContainerEventActivity(event, agentName)
              setActivity((current) => [activity, ...current].slice(0, 100))
            },
          )
          if (active) {
            throw new Error('Live update stream closed.')
          }
        } catch (watchError: unknown) {
          if (!active) {
            return
          }
          setLiveUpdatesConnected(false)
          liveUpdatesConnectedRef.current = false
          setLiveUpdateError(errorMessage(watchError, 'Live updates disconnected.'))
          await waitBeforeReconnect()
        }
      }
    }
    void connectToLiveUpdates()
    return () => {
      active = false
      liveUpdatesConnectedRef.current = false
      controller.abort()
    }
  }, [selectedOrganizationId, session])

  const value: InfrastructureContextValue = {
    organizationIds,
    selectedOrganizationId,
    selectOrganization,
    selectedAgentId: agents.some((agent) => agent.id === selectedAgentId) ? selectedAgentId : '',
    selectAgent,
    agents,
    networkHistory,
    setContainerControlEnabled: updateContainerControl,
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

function errorMessage(error: unknown, fallback: string): string {
  return error instanceof Error ? error.message : fallback
}
