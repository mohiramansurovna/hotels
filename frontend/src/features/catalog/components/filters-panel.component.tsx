import { useState } from 'react'
import { Button } from '@/shared/components/ui/button.component'
import { Card } from '@/shared/components/ui/card.component'
import { Checkbox } from '@/shared/components/ui/checkbox.component'
import { Input } from '@/shared/components/ui/input.component'
import { Label } from '@/shared/components/ui/label.component'
import type { SearchFilters } from '../catalog.types'
import {
  hotelAmenityOptions,
  roomAmenityOptions,
  type AmenityOption,
} from '../lib/amenity-options.config'

type FiltersPanelProps = {
  filters: SearchFilters
  onChange: (patch: Partial<SearchFilters>) => void
  onClear: () => void
}

type AmenityGroupProps = {
  title: string
  idPrefix: string
  options: AmenityOption[]
  selected: string[]
  onChange: (next: string[]) => void
}

function AmenityGroup({ title, idPrefix, options, selected, onChange }: AmenityGroupProps) {
  function toggle(value: string, checked: boolean) {
    onChange(checked ? [...selected, value] : selected.filter((item) => item !== value))
  }

  return (
    <fieldset className="space-y-3">
      <legend className="mb-3 text-sm font-semibold">{title}</legend>
      {options.map((option) => {
        const id = `${idPrefix}-${option.value}`
        return (
          <div key={option.value} className="flex items-center gap-2">
            <Checkbox
              id={id}
              checked={selected.includes(option.value)}
              onCheckedChange={(checked) => toggle(option.value, checked === true)}
            />
            <Label htmlFor={id} className="cursor-pointer font-normal">
              {option.label}
            </Label>
          </div>
        )
      })}
    </fieldset>
  )
}

export function FiltersPanel({ filters, onChange, onClear }: FiltersPanelProps) {
  const [price, setPrice] = useState(filters.maxPrice > 0 ? String(filters.maxPrice) : '')

  const hasActiveFilters =
    filters.maxPrice > 0 || filters.hotelAmenities.length > 0 || filters.roomAmenities.length > 0

  function applyPrice() {
    const parsed = Number.parseInt(price, 10)
    const next = Number.isFinite(parsed) && parsed > 0 ? parsed : 0
    if (next !== filters.maxPrice) onChange({ maxPrice: next })
  }

  return (
    <Card className="space-y-6 p-5 shadow-none">
      <div className="flex items-center justify-between">
        <h2 className="text-base font-semibold">Filters</h2>
        {hasActiveFilters && (
          <Button
            variant="link"
            size="sm"
            className="h-auto p-0"
            onClick={() => {
              setPrice('')
              onClear()
            }}
          >
            Clear filters
          </Button>
        )}
      </div>

      <div className="space-y-2">
        <Label htmlFor="max-price" className="text-sm font-semibold">
          Max price per night
        </Label>
        <Input
          id="max-price"
          type="number"
          inputMode="numeric"
          min={0}
          placeholder="No limit"
          value={price}
          onChange={(event) => setPrice(event.target.value)}
          onBlur={applyPrice}
          onKeyDown={(event) => {
            if (event.key === 'Enter') applyPrice()
          }}
        />
      </div>

      <AmenityGroup
        title="Hotel amenities"
        idPrefix="hotel-amenity"
        options={hotelAmenityOptions}
        selected={filters.hotelAmenities}
        onChange={(next) => onChange({ hotelAmenities: next })}
      />

      <AmenityGroup
        title="Room amenities"
        idPrefix="room-amenity"
        options={roomAmenityOptions}
        selected={filters.roomAmenities}
        onChange={(next) => onChange({ roomAmenities: next })}
      />
    </Card>
  )
}
