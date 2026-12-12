import { useState, type SubmitEvent } from 'react'
import { createFileRoute, useNavigate } from '@tanstack/react-router'

export const Route = createFileRoute('/login')({
  component: LoginPage,
})

interface ErrorResponse {
  error?: string | Record<string, string>
}

function formatError(data: ErrorResponse, fallback: string): string {
  if (typeof data.error === 'string') {
    return data.error
  }
  if (data.error && typeof data.error === 'object') {
    return Object.entries(data.error)
      .map(([field, msg]) => `${field}: ${msg}`)
      .join(', ')
  }
  return fallback
}

function LoginPage() {
  const navigate = useNavigate()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    setError(null)
    setSubmitting(true)

    try {
      const res = await fetch('/api/v1/sessions', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password }),
      })

      if (!res.ok) {
        const data = (await res.json().catch(() => ({}))) as ErrorResponse
        setError(formatError(data, `Login failed (${res.status})`))
        return
      }

      navigate({ to: '/me' })
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Network error')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="login-page">
      <main className="login-card">
        <h1 className="login-heading">Login to AllMyLinks</h1>
        <form className="login-form" onSubmit={handleSubmit}>
          <div className="field">
            <label className="field-label" htmlFor="email">
              Email
            </label>
            <input
              id="email"
              className="input"
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
              placeholder="you@example.com"
              autoComplete="email"
            />
          </div>

          <div className="field">
            <label className="field-label" htmlFor="password">
              Password
            </label>
            <input
              id="password"
              className="input"
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              placeholder="your secret password"
              autoComplete="current-password"
            />
          </div>

          {error && <p role="alert" className="form-error">{error}</p>}

          <button className="btn btn-primary" type="submit" disabled={submitting}>
            {submitting ? 'Logging in...' : 'Login'}
          </button>
        </form>
      </main>
    </div>
  )
}
