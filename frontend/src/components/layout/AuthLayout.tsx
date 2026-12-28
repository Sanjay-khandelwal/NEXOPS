import type { ReactNode } from 'react'
import { BrandMark } from '../ui/BrandMark'

interface AuthLayoutProps {
  children: ReactNode
}

const highlights = [
  'One secure identity for your organization',
  'Keep teams and access in one place',
  'Built to grow with your workflow',
]
const currentYear = new Date().getFullYear()

export function AuthLayout({ children }: AuthLayoutProps) {
  return (
    <main className="mx-auto grid min-h-screen max-w-[1440px] bg-white lg:grid-cols-2">
      <aside className="relative hidden overflow-hidden bg-slate-950 px-12 py-10 text-white lg:flex lg:flex-col lg:justify-between xl:px-20">
        <div
          aria-hidden="true"
          className="pointer-events-none absolute -right-36 -top-32 size-[34rem] rounded-full border border-white/10"
        />
        <div
          aria-hidden="true"
          className="pointer-events-none absolute -right-12 -top-8 size-[26rem] rounded-full border border-white/10"
        />
        <div className="relative z-10">
          <BrandMark />
        </div>

        <div className="relative z-10 max-w-xl pb-16">
          <p className="mb-5 text-xs font-semibold uppercase tracking-[0.24em] text-cyan-300">
            Identity, organized
          </p>
          <h2 className="max-w-lg text-4xl font-semibold leading-tight tracking-tight xl:text-5xl">
            A better foundation for the way your team works.
          </h2>
          <p className="mt-6 max-w-md text-base leading-7 text-slate-300">
            Bring your people and organization together with a clear, secure
            identity experience.
          </p>
          <ul className="mt-10 space-y-4">
            {highlights.map((highlight) => (
              <li
                className="flex items-center gap-3 text-sm text-slate-200"
                key={highlight}
              >
                <span className="grid size-6 shrink-0 place-items-center rounded-full bg-cyan-300/15 text-cyan-300">
                  <svg
                    aria-hidden="true"
                    className="size-4"
                    fill="none"
                    viewBox="0 0 20 20"
                  >
                    <path
                      d="m5 10 3.2 3.2L15.5 6"
                      stroke="currentColor"
                      strokeLinecap="round"
                      strokeLinejoin="round"
                      strokeWidth="2"
                    />
                  </svg>
                </span>
                {highlight}
              </li>
            ))}
          </ul>
        </div>

        <p className="relative z-10 text-xs text-slate-500">
          © {currentYear} NexOps
        </p>
      </aside>

      <section className="flex min-h-screen flex-col px-5 py-8 sm:px-10 lg:px-12 lg:py-12 xl:px-20">
        <div className="mb-10 lg:hidden">
          <BrandMark />
        </div>
        <div className="my-auto w-full max-w-md self-center">{children}</div>
        <p className="mt-12 text-center text-xs leading-5 text-slate-500">
          By continuing, you agree to keep your account information accurate and
          secure.
        </p>
      </section>
    </main>
  )
}
