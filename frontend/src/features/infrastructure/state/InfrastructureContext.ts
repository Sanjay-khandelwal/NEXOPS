import { createContext, useContext } from 'react'
import type { ManagedAgent } from '../../agents/api/agentsApi'
import type { InfrastructureActivity } from '../activity'
import type { NetworkHistoryByAgent } from '../networkHistory'

export interface InfrastructureContextValue {
  organizationIds: string[]
  selectedOrganizationId: string
  selectOrganization: (organizationId: string) => void
  selectedAgentId: string
  selectAgent: (agentId: string) => void
  agents: ManagedAgent[]
  networkHistory: NetworkHistoryByAgent
  setContainerControlEnabled: (agentId: string, enabled: boolean) => Promise<void>
  isLoading: boolean
  error: string | null
  liveUpdatesConnected: boolean
  liveUpdateError: string | null
  activity: InfrastructureActivity[]
}

export const InfrastructureContext = createContext<InfrastructureContextValue | null>(null)

export function useInfrastructure(): InfrastructureContextValue {
  const value = useContext(InfrastructureContext)
  if (!value) {
    throw new Error('useInfrastructure must be used within InfrastructureProvider.')
  }
  return value
}
