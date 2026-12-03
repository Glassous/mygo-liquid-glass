export function SectionHeader({
  eyebrow,
  title,
  body,
  centered = false,
}: {
  eyebrow: string
  title: string
  body: string
  centered?: boolean
}) {
  return (
    <div className={centered ? 'mx-auto max-w-3xl text-center' : 'grid gap-6 lg:grid-cols-[1.1fr_.9fr] lg:items-end'}>
      <div>
        <p className="eyebrow">{eyebrow}</p>
        <h2 className="display mt-4 text-[clamp(2rem,3.6vw,3.4rem)] font-semibold leading-[1.04] tracking-[-0.035em]">
          {title}
        </h2>
      </div>
      <p className={`text-[15px] leading-7 text-muted ${centered ? 'mx-auto mt-5 max-w-2xl' : 'lg:pb-1.5'}`}>{body}</p>
    </div>
  )
}
