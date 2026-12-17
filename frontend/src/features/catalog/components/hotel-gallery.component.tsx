import { useState } from 'react'
import { ImageOff } from 'lucide-react'
import { Button } from '@/shared/components/ui/button.component'
import { cn } from '@/shared/lib/cn.util'

type HotelGalleryProps = {
  photos: string[]
  name: string
}

export function HotelGallery({ photos, name }: HotelGalleryProps) {
  const [selected, setSelected] = useState(0)

  if (photos.length === 0) {
    return (
      <div className="flex aspect-[16/9] items-center justify-center rounded-lg bg-muted text-muted-foreground">
        <ImageOff className="size-8" aria-label="No photos available" />
      </div>
    )
  }

  const current = photos[selected] ?? photos[0]

  return (
    <div className="space-y-2">
      <img
        src={current}
        alt={`${name}, photo ${selected + 1} of ${photos.length}`}
        className="aspect-[16/9] w-full rounded-lg bg-muted object-cover"
      />
      {photos.length > 1 && (
        <div className="flex gap-2 overflow-x-auto pb-1">
          {photos.map((photo, index) => (
            <Button
              key={photo}
              type="button"
              variant="ghost"
              size="icon"
              onClick={() => setSelected(index)}
              aria-label={`Show photo ${index + 1}`}
              aria-current={index === selected}
            className={cn(
              'h-16 w-24 shrink-0 overflow-hidden rounded-md border-2 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
              index === selected ? 'border-primary' : 'border-transparent opacity-70 hover:opacity-100',
            )}
            >
              <img src={photo} alt="" className="size-full object-cover" loading="lazy" />
            </Button>
          ))}
        </div>
      )}
    </div>
  )
}
