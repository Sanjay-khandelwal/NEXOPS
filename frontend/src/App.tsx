import { lazy, Suspense } from 'react'
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { ProtectedRoute } from './features/auth/components/ProtectedRoute'
import { AuthProvider } from './features/auth/state/AuthProvider'
import { useAuth } from './features/auth/state/AuthContext'
import { LoginPage } from './pages/LoginPage'
import { NotFoundPage } from './pages/NotFoundPage'
import { RegistrationPage } from './pages/RegistrationPage'
import { VerifyEmailPage } from './pages/VerifyEmailPage'
import { AgentInstallPage } from './pages/AgentInstallPage'
import { WorkspacePage } from './pages/workspace/OverviewPage'
import { WorkspaceHostsPage } from './pages/workspace/HostsPage'
import { WorkspaceHostDetailPage } from './pages/workspace/HostDetailPage'
import { WorkspaceContainersPage } from './pages/workspace/ContainersPage'
import { WorkspaceActivityPage } from './pages/workspace/ActivityPage'
import { HostOverviewPage } from './pages/workspace/hosts/HostOverviewPage'
import { HostContainersPage } from './pages/workspace/hosts/HostContainersPage'
import { HostActivityPage } from './pages/workspace/hosts/HostActivityPage'
import { HostSettingsPage } from './pages/workspace/hosts/HostSettingsPage'
import { WorkspaceContainerDetailPage } from './pages/workspace/ContainerDetailPage'
import { ContainerMetricsPage } from './pages/workspace/containers/ContainerMetricsPage'
import { ContainerLogsPage } from './pages/workspace/containers/ContainerLogsPage'
import { ContainerControlsPage } from './pages/workspace/containers/ContainerControlsPage'
import { InfrastructureProvider } from './features/infrastructure/state/InfrastructureProvider'

const NetworkMonitorPage = lazy(() =>
  import('./pages/workspace/NetworkMonitorPage').then((module) => ({
    default: module.NetworkMonitorPage,
  })),
)
const ContainerOverviewPage = lazy(() =>
  import('./pages/workspace/containers/ContainerOverviewPage').then((module) => ({
    default: module.ContainerOverviewPage,
  })),
)

export default function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <Routes>
          <Route path="/" element={<HomeRedirect />} />
          <Route path="/login" element={<LoginPage />} />
          <Route path="/register" element={<RegistrationPage />} />
          <Route path="/verify-email" element={<VerifyEmailPage />} />
          <Route element={<ProtectedRoute />}>
            <Route element={<InfrastructureProvider />}>
              <Route path="/workspace" element={<WorkspacePage />} />
              <Route path="/workspace/hosts" element={<WorkspaceHostsPage />} />
              <Route path="/workspace/hosts/:agentId" element={<WorkspaceHostDetailPage />}>
                <Route index element={<HostOverviewPage />} />
                <Route path="containers" element={<HostContainersPage />} />
                <Route path="activity" element={<HostActivityPage />} />
                <Route path="settings" element={<HostSettingsPage />} />
              </Route>
              <Route path="/workspace/containers" element={<WorkspaceContainersPage />} />
              <Route
                path="/workspace/network"
                element={
                  <Suspense fallback={<main className="p-8 text-sm text-slate-500">Loading network monitor…</main>}>
                    <NetworkMonitorPage />
                  </Suspense>
                }
              />
              <Route path="/workspace/containers/:agentId/:containerId" element={<WorkspaceContainerDetailPage />}>
                <Route
                  index
                  element={
                    <Suspense fallback={<main className="p-8 text-sm text-slate-500">Loading container overview…</main>}>
                      <ContainerOverviewPage />
                    </Suspense>
                  }
                />
                <Route path="metrics" element={<ContainerMetricsPage />} />
                <Route path="logs" element={<ContainerLogsPage />} />
                <Route path="controls" element={<ContainerControlsPage />} />
              </Route>
              <Route path="/workspace/activity" element={<WorkspaceActivityPage />} />
            </Route>
            <Route path="/workspace/agents/install" element={<AgentInstallPage />} />
          </Route>
          <Route path="*" element={<NotFoundPage />} />
        </Routes>
      </AuthProvider>
    </BrowserRouter>
  )
}

function HomeRedirect() {
  const { isReady, session } = useAuth()
  if (!isReady) {
    return (
      <main
        aria-live="polite"
        className="flex min-h-screen items-center justify-center text-sm text-slate-600"
        role="status"
      >
        Restoring your session…
      </main>
    )
  }
  return <Navigate replace to={session ? '/workspace' : '/login'} />
}
