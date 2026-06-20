import { useEffect, useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import api from '../api/client'
import { useAuth } from '../context/AuthContext'
import PostCard from '../components/PostCard'
import FollowButton from '../components/FollowButton'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'

export default function Profile() {
  const { id } = useParams()
  const { user: me, updateUser } = useAuth()
  const navigate = useNavigate()
  const [profile, setProfile] = useState(null)
  const [loading, setLoading] = useState(true)
  const [editing, setEditing] = useState(false)
  const [editForm, setEditForm] = useState({ bio: '', avatar_url: '' })
  const [saving, setSaving] = useState(false)

  const resolvedId = id === 'me' ? me?.id : id
  const isMe = resolvedId === me?.id

  useEffect(() => {
    if (!resolvedId) return
    setLoading(true)
    api.get(`/api/users/${resolvedId}`)
      .then(({ data }) => { setProfile(data); setEditForm({ bio: data.bio || '', avatar_url: data.avatar_url || '' }) })
      .catch(() => navigate('/feed'))
      .finally(() => setLoading(false))
  }, [resolvedId])

  async function saveProfile(e) {
    e.preventDefault()
    setSaving(true)
    try {
      const { data } = await api.patch('/api/users/me', editForm)
      setProfile(p => ({ ...p, ...data }))
      updateUser(data)
      setEditing(false)
    } catch {
      // ignore
    } finally {
      setSaving(false)
    }
  }

  if (loading) return <div className="container" style={styles.page}><p className="muted">Loading…</p></div>
  if (!profile) return null

  return (
    <div className="container" style={styles.page}>
      <div className="card" style={styles.profileCard}>
        <div style={styles.profileTop}>
          <img
            src={profile.avatar_url || `https://api.dicebear.com/8.x/initials/svg?seed=${profile.username}`}
            alt={profile.username}
            style={styles.avatar}
          />
          <div style={{ flex: 1 }}>
            <h2 style={styles.username}>{profile.username}</h2>
            <div style={styles.stats}>
              <span><strong>{profile.follower_count}</strong> <span className="muted text-sm">followers</span></span>
              <span><strong>{profile.following_count}</strong> <span className="muted text-sm">following</span></span>
            </div>
          </div>
          {isMe ? (
            <button className="btn btn-outline btn-sm" onClick={() => setEditing(e => !e)}>
              {editing ? 'Cancel' : 'Edit profile'}
            </button>
          ) : (
            <FollowButton userId={profile.id} isFollowing={profile.is_following} />
          )}
        </div>

        {editing ? (
          <form onSubmit={saveProfile} style={styles.editForm}>
            <input
              className="input"
              placeholder="Avatar URL"
              value={editForm.avatar_url}
              onChange={e => setEditForm(f => ({ ...f, avatar_url: e.target.value }))}
            />
            <textarea
              className="input"
              placeholder="Bio"
              rows={3}
              maxLength={160}
              value={editForm.bio}
              onChange={e => setEditForm(f => ({ ...f, bio: e.target.value }))}
              style={{ resize: 'vertical' }}
            />
            <button className="btn btn-primary btn-sm" type="submit" disabled={saving}>
              {saving ? 'Saving…' : 'Save'}
            </button>
          </form>
        ) : (
          profile.bio && <p style={styles.bio}>{profile.bio}</p>
        )}
      </div>

      <div style={styles.posts}>
        {profile.posts?.map(post => <PostCard key={post.id} post={post} />)}
        {(!profile.posts || profile.posts.length === 0) && (
          <p className="muted text-sm" style={{ textAlign: 'center', padding: 32 }}>No posts yet</p>
        )}
      </div>
    </div>
  )
}

const styles = {
  page: { paddingTop: 72, paddingBottom: 40 },
  profileCard: { padding: 20, marginBottom: 16 },
  profileTop: { display: 'flex', alignItems: 'center', gap: 16, marginBottom: 12 },
  avatar: { width: 72, height: 72, borderRadius: '50%', objectFit: 'cover', background: 'var(--border)' },
  username: { fontSize: 20, fontWeight: 700, marginBottom: 6 },
  stats: { display: 'flex', gap: 20 },
  bio: { color: 'var(--muted)', fontSize: 14, marginTop: 4 },
  editForm: { display: 'flex', flexDirection: 'column', gap: 10, marginTop: 12 },
  posts: { display: 'flex', flexDirection: 'column', gap: 12 },
}
