import type { ReactNode } from 'react'
import type { LucideIcon } from 'lucide-react'

type StateMessageProps = {
  icon: LucideIcon
  title: string
  description?: string
  children?: ReactNode
}

export function StateMessage({ icon: Icon, title, description, children }: StateMessageProps) {
  return (
    <div className="flex flex-col items-center rounded-lg border border-dashed bg-card px-6 py-14 text-center">
      <Icon className="mb-4 size-8 text-muted-foreground" aria-hidden />
      <h2 className="text-lg font-semibold">{title}</h2>
      {description && <p className="mt-1 max-w-md text-sm text-muted-foreground">{description}</p>}
      {children && <div className="mt-5">{children}</div>}
    </div>
  )
}
