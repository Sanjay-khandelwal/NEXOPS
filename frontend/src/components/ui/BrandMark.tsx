export function BrandMark() {
  return (
    <div className="inline-flex items-center gap-3">
      <span className="grid size-10 place-items-center rounded-xl bg-cyan-300 text-slate-950 shadow-lg shadow-cyan-950/20">
        <svg
          aria-hidden="true"
          className="size-6"
          fill="none"
          viewBox="0 0 24 24"
        >
          <path
            d="M5 18.5V5.5h3.2l7.6 9.1V5.5H19v13h-3.1L8.2 9.3v9.2H5Z"
            fill="currentColor"
          />
        </svg>
      </span>
      <span className="text-xl font-semibold tracking-tight">NexOps</span>
    </div>
  )
}
