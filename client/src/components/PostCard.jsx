import { useNavigate } from 'react-router-dom'
import { formatDistanceToNow } from 'date-fns'
import EngagementBar from './EngagementBar'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'

export default function PostCard({ post }) {
  const navigate = useNavigate()

  function handleClick() {
    navigate(`/posts/${post.id}`)
  }

  return (
    <div className="card" style={styles.card} onClick={handleClick}>
      <div style={styles.header}>
        <img
          src={post.author.avatar_url || `https://api.dicebear.com/8.x/initials/svg?seed=${post.author.username}`}
          alt={post.author.username}
          style={styles.avatar}
          onClick={e => { e.stopPropagation(); navigate(`/users/${post.author.id}`) }}
        />
        <div>
          <span
            style={styles.username}
            onClick={e => { e.stopPropagation(); navigate(`/users/${post.author.id}`) }}
          >
            {post.author.username}
          </span>
          <p className="muted text-sm">
            {formatDistanceToNow(new Date(post.created_at), { addSuffix: true })}
          </p>
        </div>
      </div>
      <p style={styles.content}>{post.content}</p>
      {post.image_url && (
        <img
          src={post.image_url.startsWith('/') ? API_URL + post.image_url : post.image_url}
          alt="post"
          style={styles.image}
          onClick={e => e.stopPropagation()}
        />
      )}
      <EngagementBar post={post} onCommentClick={handleClick} />
    </div>
  )
}

const styles = {
  card: { padding: 16, cursor: 'pointer', transition: 'border-color 0.15s' },
  header: { display: 'flex', alignItems: 'center', gap: 10, marginBottom: 10 },
  avatar: { width: 40, height: 40, borderRadius: '50%', objectFit: 'cover', cursor: 'pointer', background: 'var(--border)' },
  username: { fontWeight: 600, fontSize: 14, cursor: 'pointer' },
  username_hover: { textDecoration: 'underline' },
  content: { marginBottom: 8, whiteSpace: 'pre-wrap', wordBreak: 'break-word' },
  image: { width: '100%', borderRadius: 6, marginTop: 8, maxHeight: 400, objectFit: 'cover' },
}
