import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { confirmRegistration, registerWithPassword } from '@/features/auth/api/auth.api'
import { Alert, AlertDescription } from '@/shared/components/ui/alert.component'
import { Button } from '@/shared/components/ui/button.component'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
} from '@/shared/components/ui/card.component'
import { Input } from '@/shared/components/ui/input.component'
import { Label } from '@/shared/components/ui/label.component'

export function RegisterPage() {
  const navigate = useNavigate()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [confirmationCode, setConfirmationCode] = useState('')
  const [awaitingConfirmation, setAwaitingConfirmation] = useState(false)
  const [error, setError] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)

  async function handleRegister(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setError('')
    setIsSubmitting(true)
    try {
      const confirmed = await registerWithPassword(email, password)
      if (confirmed) navigate('/sign-in', { replace: true })
      else setAwaitingConfirmation(true)
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'Could not create your account.')
    } finally {
      setIsSubmitting(false)
    }
  }

  async function handleConfirmation(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setError('')
    setIsSubmitting(true)
    try {
      await confirmRegistration(email, confirmationCode)
      navigate('/sign-in', { replace: true })
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'Could not confirm your account.')
    } finally {
      setIsSubmitting(false)
    }
  }

  return (
    <section className="mx-auto max-w-md px-4 py-12 sm:px-6">
      <Card>
        <CardHeader>
          <h1 className="text-3xl font-semibold">
            {awaitingConfirmation ? 'Verify your email' : 'Create an account'}
          </h1>
          <CardDescription>
            {awaitingConfirmation
              ? `Enter the confirmation code sent to ${email}.`
              : 'Register with your email and a password.'}
          </CardDescription>
        </CardHeader>
        <CardContent>
          {awaitingConfirmation ? (
            <form className="space-y-4" onSubmit={handleConfirmation}>
              <div className="space-y-2">
                <Label htmlFor="confirmationCode">Confirmation code</Label>
                <Input
                  id="confirmationCode"
                  autoComplete="one-time-code"
                  value={confirmationCode}
                  onChange={(event) => setConfirmationCode(event.target.value)}
                  required
                />
              </div>
              {error && (
                <Alert variant="destructive">
                  <AlertDescription>{error}</AlertDescription>
                </Alert>
              )}
              <Button className="w-full" type="submit" disabled={isSubmitting}>
                {isSubmitting ? 'Verifying…' : 'Verify email'}
              </Button>
            </form>
          ) : (
            <form className="space-y-4" onSubmit={handleRegister}>
              <div className="space-y-2">
                <Label htmlFor="email">Email</Label>
                <Input
                  id="email"
                  type="email"
                  autoComplete="email"
                  value={email}
                  onChange={(event) => setEmail(event.target.value)}
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="password">Password</Label>
                <Input
                  id="password"
                  type="password"
                  autoComplete="new-password"
                  value={password}
                  onChange={(event) => setPassword(event.target.value)}
                  minLength={8}
                  pattern="(?=.*[a-z])(?=.*[A-Z])(?=.*[0-9])(?=.*[^A-Za-z0-9]).{8,}"
                  title="Use at least 8 characters with uppercase, lowercase, a number, and a symbol."
                  required
                />
                <p className="text-xs text-muted-foreground">
                  At least 8 characters with uppercase, lowercase, a number, and a symbol.
                </p>
              </div>
              {error && (
                <Alert variant="destructive">
                  <AlertDescription>{error}</AlertDescription>
                </Alert>
              )}
              <Button className="w-full" type="submit" disabled={isSubmitting}>
                {isSubmitting ? 'Creating account…' : 'Register'}
              </Button>
            </form>
          )}
          <p className="mt-5 text-center text-sm text-muted-foreground">
            Already registered?{' '}
            <Link className="text-primary underline-offset-4 hover:underline" to="/sign-in">
              Sign in
            </Link>
          </p>
        </CardContent>
      </Card>
    </section>
  )
}
