import { Card } from '@/shared/components/ui/card.component'
import { Skeleton } from '@/shared/components/ui/skeleton.component'

export function HotelCardSkeleton() {
  return (
    <Card className="flex flex-col overflow-hidden md:flex-row" aria-hidden>
      <Skeleton className="h-48 rounded-none md:h-44 md:w-64" />
      <div className="flex-1 space-y-3 p-5">
        <Skeleton className="h-6 w-1/2" />
        <Skeleton className="h-4 w-1/3" />
        <Skeleton className="h-4 w-full" />
        <Skeleton className="h-4 w-2/3" />
      </div>
    </Card>
  )
}
