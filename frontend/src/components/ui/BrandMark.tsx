import nexOpsLogo from '../../assets/image.png'

export function BrandMark() {
  return (
    <div className="inline-flex items-center gap-3">
      <span
        aria-hidden="true"
        className="relative h-10 w-14 overflow-hidden"
      >
        <img
          alt=""
          className="absolute left-[-18px] top-[-11px] h-auto w-[93px] max-w-none mix-blend-screen"
          src={nexOpsLogo}
        />
      </span>
      <span className="text-xl font-semibold tracking-tight">NexOps</span>
    </div>
  )
}
