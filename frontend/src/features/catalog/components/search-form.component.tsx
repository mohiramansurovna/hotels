import { useState } from 'react'
import { Search } from 'lucide-react'
import { Alert, AlertDescription } from '@/shared/components/ui/alert.component'
import { Button } from '@/shared/components/ui/button.component'
import { Input } from '@/shared/components/ui/input.component'
import { Label } from '@/shared/components/ui/label.component'
import { todayIso } from '@/shared/lib/date.util'
import type { SearchFilters } from '../catalog.types'

export type SearchFormValues = Pick<
  SearchFilters,
  'city' | 'checkIn' | 'checkOut' | 'adults' | 'children'
>

type SearchFormProps = {
  initial: SearchFormValues
  onSubmit: (values: SearchFormValues) => void
}

function toCount(value: string): number {
  const parsed = Number.parseInt(value, 10)
  return Number.isFinite(parsed) && parsed > 0 ? parsed : 0
}

export function SearchForm({ initial, onSubmit }: SearchFormProps) {
  const [city, setCity] = useState(initial.city)
  const [checkIn, setCheckIn] = useState(initial.checkIn)
  const [checkOut, setCheckOut] = useState(initial.checkOut)
  const [adults, setAdults] = useState(initial.adults > 0 ? String(initial.adults) : '')
  const [children, setChildren] = useState(initial.children > 0 ? String(initial.children) : '')
  const [error, setError] = useState('')

  function handleSubmit(event: React.SyntheticEvent<HTMLFormElement>) {
    event.preventDefault()

    // the backend rejects one date without the other, so catch it here with a clearer message
    if ((checkIn === '') !== (checkOut === '')) {
      setError('Choose both a check-in and a check-out date.')
      return
    }
    if (checkIn !== '' && checkOut <= checkIn) {
      setError('Check-out must be after check-in.')
      return
    }

    setError('')
    onSubmit({
      city: city.trim(),
      checkIn,
      checkOut,
      adults: toCount(adults),
      children: toCount(children),
    })
  }

  return (
    <form onSubmit={handleSubmit} noValidate className="space-y-3">
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-[1.5fr_1fr_1fr_0.6fr_0.6fr_auto] lg:items-end">
        <div className="space-y-1.5 sm:col-span-2 lg:col-span-1">
          <Label htmlFor="city">City</Label>
          <Input
            id="city"
            placeholder="Where are you going?"
            value={city}
            onChange={(event) => setCity(event.target.value)}
          />
        </div>

        <div className="space-y-1.5">
          <Label htmlFor="check-in">Check-in</Label>
          <Input
            id="check-in"
            type="date"
            min={todayIso()}
            value={checkIn}
            onChange={(event) => setCheckIn(event.target.value)}
          />
        </div>

        <div className="space-y-1.5">
          <Label htmlFor="check-out">Check-out</Label>
          <Input
            id="check-out"
            type="date"
            min={checkIn || todayIso()}
            value={checkOut}
            onChange={(event) => setCheckOut(event.target.value)}
          />
        </div>

        <div className="space-y-1.5">
          <Label htmlFor="adults">Adults</Label>
          <Input
            id="adults"
            type="number"
            inputMode="numeric"
            min={0}
            placeholder="Any"
            value={adults}
            onChange={(event) => setAdults(event.target.value)}
          />
        </div>

        <div className="space-y-1.5">
          <Label htmlFor="children">Children</Label>
          <Input
            id="children"
            type="number"
            inputMode="numeric"
            min={0}
            placeholder="Any"
            value={children}
            onChange={(event) => setChildren(event.target.value)}
          />
        </div>

        <Button type="submit" size="lg" className="sm:col-span-2 lg:col-span-1">
          <Search />
          Search
        </Button>
      </div>

      {error && (
        <Alert variant="destructive" className="px-3 py-2">
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}
    </form>
  )
}
