import { useState, useEffect, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import api from '../api/client'
import PostCard from '../components/PostCard'

function UserCard({ user }) {
  const navigate = useNavigate()
  return (
    <div
      className="card"
      style={styles.userCard}
      onClick={() => navigate(`/users/${user.id}`)}
    >
      <img
        src={user.avatar_url || `https://api.dicebear.com/8.x/initials/svg?seed=${user.username}`}
        alt={user.username}
        style={styles.avatar}
      />
      <div>
        <p style={{ fontWeight: 600 }}>{user.username}</p>
        {user.bio && <p className="muted text-sm">{user.bio}</p>}
      </div>
    </div>
  )
}

export default function Search() {
  const [query, setQuery] = useState('')
  const [tab, setTab] = useState('users')
  const [results, setResults] = useState([])
  const [loading, setLoading] = useState(false)

  const doSearch = useCallback(async (q, t) => {
    if (!q.trim()) { setResults([]); return }
    setLoading(true)
    try {
      const { data } = await api.get(`/api/search?q=${encodeURIComponent(q)}&type=${t}`)
      setResults(data || [])
    } catch {
      setResults([])
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    const timer = setTimeout(() => doSearch(query, tab), 300)
    return () => clearTimeout(timer)
  }, [query, tab, doSearch])

  return (
    <div className="container" style={styles.page}>
      <input
        className="input"
        placeholder="Search people or posts…"
        value={query}
        onChange={e => setQuery(e.target.value)}
        autoFocus
        style={{ marginBottom: 12 }}
      />
      <div style={styles.tabs}>
        <button
          className={`btn btn-sm ${tab === 'users' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setTab('users')}
        >
          Users
        </button>
        <button
          className={`btn btn-sm ${tab === 'posts' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setTab('posts')}
        >
          Posts
        </button>
      </div>

      {loading && <p className="muted text-sm" style={{ marginTop: 16 }}>Searching…</p>}

      {!loading && results.length === 0 && query.trim() && (
        <p className="muted text-sm" style={{ marginTop: 16, textAlign: 'center' }}>No results found</p>
      )}

      <div style={styles.results}>
        {tab === 'users' && results.map(u => <UserCard key={u.id} user={u} />)}
        {tab === 'posts' && results.map(p => <PostCard key={p.id} post={p} />)}
      </div>
    </div>
  )
}

const styles = {
  page: { paddingTop: 72, paddingBottom: 40 },
  tabs: { display: 'flex', gap: 8, marginBottom: 16 },
  results: { display: 'flex', flexDirection: 'column', gap: 10 },
  userCard: { display: 'flex', alignItems: 'center', gap: 12, padding: 14, cursor: 'pointer' },
  avatar: { width: 44, height: 44, borderRadius: '50%', objectFit: 'cover', background: 'var(--border)', flexShrink: 0 },
}
