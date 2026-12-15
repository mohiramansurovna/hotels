import { Compass } from 'lucide-react'
import { Link } from 'react-router-dom'
import { Button } from '@/shared/components/ui/button.component'
import { StateMessage } from '@/shared/components/state-message.component'

export function NotFoundPage() {
  return (
    <div className="mx-auto max-w-6xl px-4 py-16 sm:px-6">
      <StateMessage
        icon={Compass}
        title="Page not found"
        description="The page you're looking for doesn't exist or has moved."
      >
        <Button asChild>
          <Link to="/">Search hotels</Link>
        </Button>
      </StateMessage>
    </div>
  )
}
