import type { ReactNode } from 'react'
import { BrandMark } from '../ui/BrandMark'

interface AuthLayoutProps {
  children: ReactNode
}

const serviceAreas = ['Cloud infrastructure', 'Identity', 'Access control']
const currentYear = new Date().getFullYear()

export function AuthLayout({ children }: AuthLayoutProps) {
  return (
    <main className="grid min-h-screen bg-white lg:grid-cols-[1fr_1fr]">
      <aside className="flex min-h-[260px] flex-col bg-slate-950 px-6 py-7 text-white sm:px-10 lg:min-h-screen lg:px-14 lg:py-10 xl:px-20">
        <BrandMark />

        <div className="mx-auto mt-12 w-full max-w-xl lg:my-auto lg:py-8">
          <p className="mb-5 text-xs font-semibold uppercase tracking-[0.18em] text-cyan-300">
            Multi-cloud operations
          </p>
          <h2 className="max-w-lg text-3xl font-semibold leading-tight tracking-tight sm:text-4xl xl:text-5xl">
            A clearer view of your cloud operations.
          </h2>
          <p className="mt-5 max-w-md text-sm leading-6 text-slate-300 sm:text-base sm:leading-7">
            Manage infrastructure, teams, and access from one secure
            workspace.
          </p>

          <ul className="mt-9 divide-y divide-white/10 border-y border-white/10 sm:flex sm:divide-x sm:divide-y-0">
            {serviceAreas.map((area) => (
              <li
                className="py-3 text-sm text-slate-300 sm:flex-1 sm:px-4 sm:first:pl-0 sm:last:pr-0"
                key={area}
              >
                {area}
              </li>
            ))}
          </ul>
        </div>

        <p className="mt-8 hidden text-xs text-slate-500 sm:block lg:mt-0">
          © {currentYear} NexOps
        </p>
      </aside>

      <section className="flex min-h-screen flex-col justify-center px-5 py-8 sm:px-10 lg:px-12 lg:py-6 xl:px-20">
        <div className="mx-auto w-full max-w-md">
          {children}
          <p className="mt-8 text-center text-xs leading-5 text-slate-500">
            By continuing, you agree to keep your account information accurate
            and secure.
          </p>
        </div>
      </section>
    </main>
  )
}
