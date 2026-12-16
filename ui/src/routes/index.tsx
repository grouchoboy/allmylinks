import { createFileRoute, redirect } from '@tanstack/react-router'

interface LinkItem {
  id: number,
  url: string,
  created_at: string,
}

interface LinksResponse {
  links: LinkItem[]
}

export const Route = createFileRoute('/')({
  loader: async ({ abortController }) => {
    const res = await fetch('/api/v1/links', { signal: abortController.signal })
    if (res.status === 401) {
      throw redirect({ to: '/login', replace: true })
    }
    if (!res.ok) {
      throw new Error(`Failed to fetch links (${res.status})`)
    }
    return (await res.json()) as LinksResponse
  },
  component: HomePage,
})

function HomePage() {
  const { links } = Route.useLoaderData()

  return (
    <main className="home-page">
      <header>
        <h1>Home</h1>
      </header>

      <div>
        <ul className="link-list">
          {links.map((link) => (
            <li key={link.id}>
              <a href={link.url}>{link.url}</a>
            </li>
          ))}
        </ul>
      </div>

    </main>
  )
}
