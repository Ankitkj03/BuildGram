import { useEffect, useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { formatDistanceToNow } from 'date-fns'
import api from '../api/client'
import { useAuth } from '../context/AuthContext'
import EngagementBar from '../components/EngagementBar'
import CommentSection from '../components/CommentSection'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'

export default function PostDetail() {
  const { id } = useParams()
  const { user } = useAuth()
  const navigate = useNavigate()
  const [post, setPost] = useState(null)
  const [comments, setComments] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    api.get(`/api/posts/${id}`)
      .then(({ data }) => { setPost(data.post); setComments(data.comments || []) })
      .catch(() => setError('Post not found'))
      .finally(() => setLoading(false))
  }, [id])

  async function deletePost() {
    if (!confirm('Delete this post?')) return
    try {
      await api.delete(`/api/posts/${id}`)
      navigate('/feed')
    } catch {
      // ignore
    }
  }

  if (loading) return <div className="container" style={styles.page}><p className="muted">Loading…</p></div>
  if (error || !post) return <div className="container" style={styles.page}><p className="error-msg">{error}</p></div>

  return (
    <div className="container" style={styles.page}>
      <button className="btn btn-outline btn-sm" onClick={() => navigate(-1)} style={{ marginBottom: 16 }}>
        ← Back
      </button>
      <div className="card" style={styles.card}>
        <div style={styles.header}>
          <img
            src={post.author.avatar_url || `https://api.dicebear.com/8.x/initials/svg?seed=${post.author.username}`}
            alt={post.author.username}
            style={styles.avatar}
            onClick={() => navigate(`/users/${post.author.id}`)}
          />
          <div style={{ flex: 1 }}>
            <span style={styles.username} onClick={() => navigate(`/users/${post.author.id}`)}>
              {post.author.username}
            </span>
            <p className="muted text-sm">
              {formatDistanceToNow(new Date(post.created_at), { addSuffix: true })}
            </p>
          </div>
          {user?.id === post.user_id && (
            <button className="btn btn-danger btn-sm" onClick={deletePost}>Delete</button>
          )}
        </div>
        <p style={styles.content}>{post.content}</p>
        {post.image_url && (
          <img
            src={post.image_url.startsWith('/') ? API_URL + post.image_url : post.image_url}
            alt="post"
            style={styles.image}
          />
        )}
        <EngagementBar post={post} />
        <CommentSection postId={id} comments={comments} />
      </div>
    </div>
  )
}

const styles = {
  page: { paddingTop: 72, paddingBottom: 40 },
  card: { padding: 20 },
  header: { display: 'flex', alignItems: 'center', gap: 10, marginBottom: 12 },
  avatar: { width: 44, height: 44, borderRadius: '50%', objectFit: 'cover', cursor: 'pointer', background: 'var(--border)' },
  username: { fontWeight: 600, cursor: 'pointer', fontSize: 15 },
  content: { fontSize: 16, lineHeight: 1.6, whiteSpace: 'pre-wrap', wordBreak: 'break-word', marginBottom: 12 },
  image: { width: '100%', borderRadius: 8, marginTop: 8, maxHeight: 500, objectFit: 'cover' },
}
