import { env } from '@/shared/config/env.config'

const formatter = new Intl.NumberFormat(undefined, {
  style: 'currency',
  currency: env.currency,
  maximumFractionDigits: 0,
})

export function formatPrice(value: number): string {
  return formatter.format(value)
}
