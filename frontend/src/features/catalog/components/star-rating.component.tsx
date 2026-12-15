import { Star } from 'lucide-react'

export function StarRating({ stars }: { stars: number }) {
  const count = Math.max(0, Math.min(5, Math.round(stars)))
  if (count === 0) return null

  return (
    <span className="inline-flex items-center gap-0.5" role="img" aria-label={`${count} star hotel`}>
      {Array.from({ length: count }, (_, index) => (
        <Star key={index} className="size-3.5 fill-star text-star" aria-hidden />
      ))}
    </span>
  )
}
