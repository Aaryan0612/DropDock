import { useEffect, useState, type FormEvent } from 'react'

type Tab = 'drive' | 'activity' | 'settings'

interface HealthState {
  status: string
  auth_configured: boolean
  mode: string
  storage_status: string
}

interface SessionState {
  authenticated: boolean
  csrf_token?: string
  expires_at?: string
}

interface ActivityEvent {
  sequence: number
  timestamp_utc: string
  event_name: string
  outcome: string
  detail: string
}

function formatUTC(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toISOString().replace('T', ' ').slice(0, 19) + ' UTC'
}

export default function App() {
  const [health, setHealth] = useState<HealthState | null>(null)
  const [session, setSession] = useState<SessionState | null>(null)
  const [tab, setTab] = useState<Tab>('drive')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [activity, setActivity] = useState<ActivityEvent[]>([])

  async function refreshStatus() {
    try {
      const [hRes, sRes] = await Promise.all([
        fetch('/api/v1/health'),
        fetch('/api/v1/auth/session'),
      ])
      if (hRes.ok) {
        setHealth(await hRes.json())
      }
      if (sRes.ok) {
        const sData: SessionState = await sRes.json()
        setSession(sData)
        if (sData.authenticated) {
          void loadActivity()
        }
      }
    } catch {
      setError('Unable to reach DropDock service on loopback.')
    }
  }

  async function loadActivity() {
    try {
      const res = await fetch('/api/v1/activity')
      if (res.ok) {
        const data = await res.json()
        setActivity(data.events ?? [])
      }
    } catch {
      // Keep UI truthful; ignore transient fetch failure here
    }
  }

  useEffect(() => {
    void refreshStatus()
  }, [])

  async function handleLogin(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setBusy(true)
    try {
      const res = await fetch('/api/v1/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ password }),
      })
      const body = await res.json().catch(() => ({}))
      if (!res.ok) {
        setError(body.error ?? `Sign-in failed (${res.status})`)
        return
      }
      setPassword('')
      setSession({
        authenticated: true,
        csrf_token: body.csrf_token,
        expires_at: body.expires_at,
      })
      await loadActivity()
    } catch {
      setError('Network error while signing in.')
    } finally {
      setBusy(false)
    }
  }

  async function handleLogout() {
    if (!session?.csrf_token) return
    setBusy(true)
    try {
      await fetch('/api/v1/auth/logout', {
        method: 'POST',
        headers: { 'X-CSRF-Token': session.csrf_token },
      })
      setSession({ authenticated: false })
      setActivity([])
    } finally {
      setBusy(false)
    }
  }

  if (session === null) {
    return (
      <main className="dd-login-wrap">
        <div className="dd-card dd-login-card" role="status" aria-live="polite">
          <h1 className="dd-title">DropDock</h1>
          <p className="dd-subtitle">Checking local service status…</p>
        </div>
      </main>
    )
  }

  if (!session.authenticated) {
    return (
      <main className="dd-login-wrap">
        <section className="dd-card dd-login-card" aria-labelledby="login-heading">
          <h1 id="login-heading" className="dd-title">Sign in to DropDock</h1>
          <p className="dd-subtitle">
            Private storage service ({health?.mode ?? 'loopback'}).
          </p>

          {health && !health.auth_configured && (
            <div className="dd-alert dd-alert-warn" role="alert">
              Owner credentials are not initialized yet. Run{' '}
              <code className="dd-mono">dropdock init-auth</code> on the host first.
            </div>
          )}

          {error && (
            <div className="dd-alert dd-alert-danger" role="alert">
              {error}
            </div>
          )}

          <form onSubmit={handleLogin}>
            <div className="dd-field">
              <label htmlFor="owner-password" className="dd-label">
                Owner password
              </label>
              <input
                id="owner-password"
                type="password"
                className="dd-input"
                autoComplete="current-password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
                disabled={busy || (health !== null && !health.auth_configured)}
              />
            </div>
            <button
              type="submit"
              className="dd-btn dd-btn-primary"
              disabled={busy || !password || (health !== null && !health.auth_configured)}
            >
              {busy ? 'Signing in…' : 'Sign in'}
            </button>
          </form>
        </section>
      </main>
    )
  }

  return (
    <div className="dd-shell">
      <aside className="dd-sidebar" aria-label="Primary navigation">
        <div>
          <div className="dd-brand">DropDock</div>
          <nav className="dd-nav">
            <button
              type="button"
              className="dd-nav-item"
              aria-current={tab === 'drive' ? 'page' : undefined}
              onClick={() => setTab('drive')}
            >
              Drive
            </button>
            <button
              type="button"
              className="dd-nav-item"
              aria-current={tab === 'activity' ? 'page' : undefined}
              onClick={() => {
                setTab('activity')
                void loadActivity()
              }}
            >
              Activity
            </button>
            <button
              type="button"
              className="dd-nav-item"
              aria-current={tab === 'settings' ? 'page' : undefined}
              onClick={() => setTab('settings')}
            >
              Settings
            </button>
          </nav>
        </div>

        <button
          type="button"
          className="dd-btn dd-btn-secondary"
          onClick={handleLogout}
          disabled={busy}
        >
          Sign out
        </button>
      </aside>

      <main className="dd-main">
        <header className="dd-header">
          <div>
            <h1 className="dd-title">
              {tab === 'drive' && 'Storage Overview'}
              {tab === 'activity' && 'Activity Log'}
              {tab === 'settings' && 'Session & Connection'}
            </h1>
            <p className="dd-subtitle dd-subtitle-tight">
              Auth foundation active (DD-024)
            </p>
          </div>
          <div className="dd-badge" aria-live="polite">
            <span className="dd-dot" aria-hidden="true" />
            <span>Connected · {health?.mode ?? 'loopback'}</span>
          </div>
        </header>

        {tab === 'drive' && (
          <section className="dd-card" aria-label="Storage status">
            <h2 className="dd-card-title">Storage Guard Pending (DD-025 / DD-026)</h2>
            <p className="dd-muted-copy">
              Directory browsing, folder creation, uploads, and downloads are intentionally disabled in DD-024 until mount-identity verification (DD-025) and the storage workflow (DD-026) are implemented.
            </p>
          </section>
        )}

        {tab === 'activity' && (
          <section className="dd-card" aria-label="Activity log">
            {activity.length === 0 ? (
              <p className="dd-muted-copy">No activity events recorded yet.</p>
            ) : (
              <div className="dd-table-wrap">
                <table className="dd-table">
                  <thead>
                    <tr>
                      <th>Seq</th>
                      <th>Time (UTC)</th>
                      <th>Event</th>
                      <th>Outcome</th>
                      <th>Detail</th>
                    </tr>
                  </thead>
                  <tbody>
                    {activity.map((ev) => (
                      <tr key={ev.sequence}>
                        <td className="dd-mono">{ev.sequence}</td>
                        <td className="dd-mono dd-nowrap" title={ev.timestamp_utc}>
                          {formatUTC(ev.timestamp_utc)}
                        </td>
                        <td className="dd-mono dd-nowrap">{ev.event_name}</td>
                        <td>{ev.outcome}</td>
                        <td>{ev.detail}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>
        )}

        {tab === 'settings' && (
          <section className="dd-card" aria-label="Connection details">
            <dl className="dd-dl">
              <div>
                <dt className="dd-label">Transport Mode</dt>
                <dd className="dd-mono dd-dd">{health?.mode ?? 'unknown'}</dd>
              </div>
              <div>
                <dt className="dd-label">Storage Status</dt>
                <dd className="dd-mono dd-dd">{health?.storage_status ?? 'not_configured_in_dd024'}</dd>
              </div>
              <div>
                <dt className="dd-label">Session Expires (UTC)</dt>
                <dd className="dd-mono dd-dd">
                  {session.expires_at ? formatUTC(session.expires_at) : 'in-memory'}
                </dd>
              </div>
            </dl>
          </section>
        )}
      </main>
    </div>
  )
}
