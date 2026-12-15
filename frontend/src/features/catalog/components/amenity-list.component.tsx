import { Badge } from '@/shared/components/ui/badge.component'

type AmenityListProps = {
  amenities: string[]
  max?: number
}

// "air_conditioning" -> "Air conditioning"
function humanize(value: string): string {
  const text = value.replace(/[_-]+/g, ' ').trim()
  return text.charAt(0).toUpperCase() + text.slice(1)
}

export function AmenityList({ amenities, max }: AmenityListProps) {
  if (amenities.length === 0) return null

  const visible = max === undefined ? amenities : amenities.slice(0, max)
  const hidden = amenities.length - visible.length

  return (
    <ul className="flex flex-wrap gap-1.5">
      {visible.map((amenity) => (
        <li key={amenity}>
          <Badge>{humanize(amenity)}</Badge>
        </li>
      ))}
      {hidden > 0 && (
        <li>
          <Badge variant="outline">+{hidden} more</Badge>
        </li>
      )}
    </ul>
  )
}
