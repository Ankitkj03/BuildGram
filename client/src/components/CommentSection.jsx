import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { formatDistanceToNow } from 'date-fns'
import api from '../api/client'

export default function CommentSection({ postId, comments: initial }) {
  const navigate = useNavigate()
  const [comments, setComments] = useState(initial || [])
  const [text, setText] = useState('')
  const [loading, setLoading] = useState(false)

  async function submit(e) {
    e.preventDefault()
    if (!text.trim()) return
    setLoading(true)
    try {
      const { data } = await api.post(`/api/posts/${postId}/comment`, { content: text.trim() })
      setComments(c => [...c, data])
      setText('')
    } catch {
      // ignore
    } finally {
      setLoading(false)
    }
  }

  return (
    <div style={styles.section}>
      <h3 style={styles.heading}>Comments</h3>
      <form onSubmit={submit} style={styles.form}>
        <input
          className="input"
          placeholder="Write a comment…"
          value={text}
          onChange={e => setText(e.target.value)}
          maxLength={300}
        />
        <button className="btn btn-primary btn-sm" type="submit" disabled={loading || !text.trim()}>
          Post
        </button>
      </form>
      <div style={styles.list}>
        {comments.map(c => (
          <div key={c.id} style={styles.comment}>
            <img
              src={c.author.avatar_url || `https://api.dicebear.com/8.x/initials/svg?seed=${c.author.username}`}
              alt={c.author.username}
              style={styles.avatar}
              onClick={() => navigate(`/users/${c.author.id}`)}
            />
            <div style={styles.body}>
              <span
                style={styles.username}
                onClick={() => navigate(`/users/${c.author.id}`)}
              >
                {c.author.username}
              </span>
              <span className="text-sm muted" style={{ marginLeft: 8 }}>
                {formatDistanceToNow(new Date(c.created_at), { addSuffix: true })}
              </span>
              <p style={{ marginTop: 2 }}>{c.content}</p>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}

const styles = {
  section: { marginTop: 24 },
  heading: { fontSize: 15, fontWeight: 600, marginBottom: 12 },
  form: { display: 'flex', gap: 8, marginBottom: 16 },
  list: { display: 'flex', flexDirection: 'column', gap: 12 },
  comment: { display: 'flex', gap: 10 },
  avatar: { width: 32, height: 32, borderRadius: '50%', objectFit: 'cover', cursor: 'pointer', flexShrink: 0, background: 'var(--border)' },
  body: { flex: 1 },
  username: { fontWeight: 600, fontSize: 13, cursor: 'pointer' },
}
