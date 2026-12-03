import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router'

interface MeResponse {
  user_id: number
}

export function MePage() {
  const navigate = useNavigate()
  const [userId, setUserId] = useState<number | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false

    fetch('/api/v1/me')
      .then(async (res) => {
        if (cancelled) return
        if (res.status === 401) {
          navigate('/login', { replace: true })
          return
        }
        if (!res.ok) {
          throw new Error(`Failed to fetch user (${res.status})`)
        }
        const data = (await res.json()) as MeResponse
        setUserId(data.user_id)
      })
      .catch((err: unknown) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : 'Failed to fetch user')
        }
      })

    return () => {
      cancelled = true
    }
  }, [navigate])

  if (error) {
    return (
      <main>
        <p>{error}</p>
      </main>
    )
  }

  if (userId === null) {
    return (
      <main>
        <p>Loading...</p>
      </main>
    )
  }

  return (
    <main>
      <h1>Authenticated</h1>
      <p>User ID: {userId}</p>
    </main>
  )
}
