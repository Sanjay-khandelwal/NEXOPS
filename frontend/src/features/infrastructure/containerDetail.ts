import type { ManagedAgent, ManagedContainer } from '../agents/api/agentsApi'

export interface ContainerDetailContext {
  agent: ManagedAgent
  container: ManagedContainer
}
