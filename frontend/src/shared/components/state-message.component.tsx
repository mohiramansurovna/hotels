import type { ReactNode } from 'react'
import type { LucideIcon } from 'lucide-react'
import { Card } from '@/shared/components/ui/card.component'

type StateMessageProps = {
  icon: LucideIcon
  title: string
  description?: string
  children?: ReactNode
}

export function StateMessage({ icon: Icon, title, description, children }: StateMessageProps) {
  return (
    <Card className="flex flex-col items-center border-dashed px-6 py-14 text-center shadow-none">
      <Icon className="mb-4 size-8 text-muted-foreground" aria-hidden />
      <h2 className="text-lg font-semibold">{title}</h2>
      {description && <p className="mt-1 max-w-md text-sm text-muted-foreground">{description}</p>}
      {children && <div className="mt-5">{children}</div>}
    </Card>
  )
}
