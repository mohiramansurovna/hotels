import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Navigate, useNavigate } from 'react-router-dom'
import { useAuth } from '@/features/auth/auth.context'
import { parseUserProfile, type UserProfile } from '@/features/auth/api/auth.api'
import { HttpError, httpGet, httpPut } from '@/shared/api/http.client'
import { Alert, AlertDescription } from '@/shared/components/ui/alert.component'
import { Button } from '@/shared/components/ui/button.component'
import { Card, CardContent, CardHeader } from '@/shared/components/ui/card.component'
import { Input } from '@/shared/components/ui/input.component'
import { Label } from '@/shared/components/ui/label.component'

type ProfileForm = Pick<UserProfile, 'firstName' | 'lastName' | 'phoneNumber'>

export function AccountPage() {
  const { accessToken, signOut } = useAuth()

  const profileQuery = useQuery({
    queryKey: ['account', accessToken],
    queryFn: async () => {
      try {
        return parseUserProfile(await httpGet('/me', { token: accessToken! }))
      } catch (error) {
        if (error instanceof HttpError && error.status === 401) signOut()
        throw error
      }
    },
    enabled: Boolean(accessToken),
    retry: false,
  })

  if (!accessToken) return <Navigate to="/sign-in" replace />

  const profileMissing = profileQuery.error instanceof HttpError && profileQuery.error.status === 404

  return (
    <section className="mx-auto max-w-xl px-4 py-12 sm:px-6">
      <Card>
        <CardHeader>
          <h1 className="text-3xl font-semibold">Your account</h1>
        </CardHeader>
        <CardContent className="space-y-4">
          {profileQuery.isPending ? (
            <p className="text-sm text-muted-foreground">Loading your profile…</p>
          ) : profileQuery.isError && !profileMissing ? (
            <Alert variant="destructive">
              <AlertDescription>
                {profileQuery.error instanceof Error
                  ? profileQuery.error.message
                  : 'Could not load your profile.'}
              </AlertDescription>
            </Alert>
          ) : (
            <>
              <p className="text-sm text-muted-foreground">
                {profileMissing ? 'Complete your profile to get started.' : profileQuery.data?.email}
              </p>
              <ProfileEditor
                key={profileQuery.data?.id ?? 'new'}
                token={accessToken}
                profile={profileQuery.data ?? null}
              />
            </>
          )}
        </CardContent>
      </Card>
    </section>
  )
}

function ProfileEditor({ token, profile }: { token: string; profile: UserProfile | null }) {
  const { signOut } = useAuth()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [form, setForm] = useState<ProfileForm>({
    firstName: profile?.firstName ?? '',
    lastName: profile?.lastName ?? '',
    phoneNumber: profile?.phoneNumber ?? '',
  })

  const saveProfile = useMutation({
    mutationFn: async (updated: ProfileForm) => {
      try {
        return parseUserProfile(await httpPut('/me', updated, token))
      } catch (error) {
        if (error instanceof HttpError && error.status === 401) signOut()
        throw error
      }
    },
    onSuccess: (saved) => {
      queryClient.setQueryData(['account', token], saved)
      if (!profile) navigate('/', { replace: true })
    },
  })

  function submitProfile(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    saveProfile.mutate(form)
  }

  return (
    <form className="space-y-4" onSubmit={submitProfile}>
      <div className="space-y-2">
        <Label htmlFor="firstName">First name</Label>
        <Input
          id="firstName"
          autoComplete="given-name"
          value={form.firstName}
          onChange={(event) => setForm({ ...form, firstName: event.target.value })}
          required
        />
      </div>
      <div className="space-y-2">
        <Label htmlFor="lastName">Last name</Label>
        <Input
          id="lastName"
          autoComplete="family-name"
          value={form.lastName}
          onChange={(event) => setForm({ ...form, lastName: event.target.value })}
          required
        />
      </div>
      <div className="space-y-2">
        <Label htmlFor="phoneNumber">Phone number</Label>
        <Input
          id="phoneNumber"
          type="tel"
          autoComplete="tel"
          value={form.phoneNumber}
          onChange={(event) => setForm({ ...form, phoneNumber: event.target.value })}
          required
        />
      </div>
      {saveProfile.isError && (
        <Alert variant="destructive">
          <AlertDescription>
            {saveProfile.error instanceof Error
              ? saveProfile.error.message
              : 'Could not save your profile.'}
          </AlertDescription>
        </Alert>
      )}
      {saveProfile.isSuccess && (
        <p className="text-sm text-primary" role="status">
          Profile saved.
        </p>
      )}
      <Button type="submit" disabled={saveProfile.isPending}>
        {saveProfile.isPending ? 'Saving…' : 'Save profile'}
      </Button>
    </form>
  )
}
