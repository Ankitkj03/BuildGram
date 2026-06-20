import { useState } from 'react'
import api from '../api/client'

export default function EngagementBar({ post, onCommentClick }) {
  const [liked, setLiked] = useState(post.liked_by_me)
  const [likeCount, setLikeCount] = useState(post.like_count)

  async function toggleLike(e) {
    e.stopPropagation()
    const nextLiked = !liked
    setLiked(nextLiked)
    setLikeCount(c => nextLiked ? c + 1 : c - 1)
    try {
      if (nextLiked) {
        await api.post(`/api/posts/${post.id}/like`)
      } else {
        await api.delete(`/api/posts/${post.id}/like`)
      }
    } catch {
      setLiked(!nextLiked)
      setLikeCount(c => nextLiked ? c - 1 : c + 1)
    }
  }

  return (
    <div style={styles.bar}>
      <button
        onClick={toggleLike}
        style={{ ...styles.btn, color: liked ? '#ef4444' : 'var(--muted)' }}
      >
        <span>{liked ? '♥' : '♡'}</span>
        <span className="text-sm">{likeCount}</span>
      </button>
      <button
        onClick={e => { e.stopPropagation(); onCommentClick?.() }}
        style={{ ...styles.btn, color: 'var(--muted)' }}
      >
        <span>💬</span>
        <span className="text-sm">{post.comment_count}</span>
      </button>
    </div>
  )
}

const styles = {
  bar: { display: 'flex', gap: 16, marginTop: 10 },
  btn: { display: 'flex', align: 'center', gap: 6, background: 'none', border: 'none', padding: '4px 0', fontSize: 15, cursor: 'pointer', alignItems: 'center' },
}
