import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { BrandMark } from '../ui/BrandMark'

interface WorkspaceLayoutProps {
  activeSection: 'overview' | 'hosts' | 'containers' | 'network' | 'activity' | 'agents'
  children: ReactNode
  headerActions?: ReactNode
  contentWidth?: 'default' | 'wide'
}

export function WorkspaceLayout({
  activeSection,
  children,
  headerActions,
  contentWidth = 'default',
}: WorkspaceLayoutProps) {
  return (
    <div className="min-h-screen bg-slate-50 text-slate-900">
      <header className="flex min-h-16 items-center justify-between border-b border-slate-200 bg-white px-5 sm:px-8">
        <BrandMark />
        <div className="flex items-center gap-4">{headerActions}</div>
      </header>

      <div className="mx-auto grid min-h-[calc(100vh-4rem)] max-w-[1600px] md:grid-cols-[232px_minmax(0,1fr)]">
        <aside className="border-b border-slate-200 bg-white p-3 md:border-b-0 md:border-r md:p-5">
          <p className="px-3 pb-2 pt-1 text-[11px] font-semibold uppercase tracking-[0.14em] text-slate-400">
            Workspace
          </p>
          <nav aria-label="Workspace navigation" className="flex gap-2 md:flex-col">
            <NavLink active={activeSection === 'overview'} to="/workspace">
              Overview
            </NavLink>
            <NavLink active={activeSection === 'hosts'} to="/workspace/hosts">
              Hosts
            </NavLink>
            <NavLink active={activeSection === 'containers'} to="/workspace/containers">
              Containers
            </NavLink>
            <NavLink active={activeSection === 'network'} to="/workspace/network">
              Network
            </NavLink>
            <NavLink active={activeSection === 'activity'} to="/workspace/activity">
              Activity
            </NavLink>
            <NavLink active={activeSection === 'agents'} to="/workspace/agents/install">
              Connectors
            </NavLink>
          </nav>
          <div className="mt-6 hidden rounded-xl border border-slate-200 bg-slate-50 p-3 md:block">
            <p className="text-xs font-semibold text-slate-800">Agent status</p>
            <p className="mt-1 text-xs leading-5 text-slate-500">
              Connect a runtime to begin monitoring.
            </p>
          </div>
        </aside>

        <main className="min-w-0 px-4 py-6 sm:px-8 sm:py-9 lg:px-12">
          <div className={`mx-auto w-full ${contentWidth === 'wide' ? 'max-w-7xl' : 'max-w-5xl'}`}>
            {children}
          </div>
        </main>
      </div>
    </div>
  )
}

interface NavLinkProps {
  active: boolean
  children: ReactNode
  to: string
}

function NavLink({ active, children, to }: NavLinkProps) {
  return (
    <Link
      aria-current={active ? 'page' : undefined}
      className={`flex min-h-10 items-center rounded-lg px-3 text-sm font-medium transition ${
        active
          ? 'bg-slate-900 text-white'
          : 'text-slate-600 hover:bg-slate-100 hover:text-slate-950'
      }`}
      to={to}
    >
      {children}
    </Link>
  )
}
