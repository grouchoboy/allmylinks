import {
  createFileRoute,
  redirect,
  type ErrorComponentProps,
} from '@tanstack/react-router'

interface MeResponse {
  user_id: number
}

export const Route = createFileRoute('/me')({
  loader: async ({ abortController }) => {
    const res = await fetch('/api/v1/me', { signal: abortController.signal })
    if (res.status === 401) {
      throw redirect({ to: '/login', replace: true })
    }
    if (!res.ok) {
      throw new Error(`Failed to fetch user (${res.status})`)
    }
    return (await res.json()) as MeResponse
  },
  pendingComponent: MePending,
  errorComponent: MeError,
  component: MePage,
})

function MePending() {
  return (
    <main>
      <p>Loading...</p>
    </main>
  )
}

function MeError({ error }: ErrorComponentProps) {
  return (
    <main>
      <p>{error instanceof Error ? error.message : 'Failed to fetch user'}</p>
    </main>
  )
}

function MePage() {
  const { user_id } = Route.useLoaderData()

  return (
    <main>
      <h1>Authenticated</h1>
      <p>User ID: {user_id}</p>
    </main>
  )
}
