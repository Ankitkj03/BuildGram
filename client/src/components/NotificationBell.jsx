import { useState, useEffect, useRef } from 'react'
import { useNavigate } from 'react-router-dom'
import { formatDistanceToNow } from 'date-fns'
import api from '../api/client'

function notifText(n) {
  switch (n.type) {
    case 'like': return `${n.actor.username} liked your post`
    case 'comment': return `${n.actor.username} commented on your post`
    case 'follow': return `${n.actor.username} followed you`
    default: return ''
  }
}

export default function NotificationBell() {
  const navigate = useNavigate()
  const [notifications, setNotifications] = useState([])
  const [open, setOpen] = useState(false)
  const dropRef = useRef(null)

  async function load() {
    try {
      const { data } = await api.get('/api/notifications')
      setNotifications(data || [])
    } catch {}
  }

  useEffect(() => {
    load()
    const interval = setInterval(load, 30000)
    return () => clearInterval(interval)
  }, [])

  useEffect(() => {
    function handleClick(e) {
      if (dropRef.current && !dropRef.current.contains(e.target)) setOpen(false)
    }
    document.addEventListener('mousedown', handleClick)
    return () => document.removeEventListener('mousedown', handleClick)
  }, [])

  async function handleOpen() {
    setOpen(o => !o)
    if (!open) {
      try { await api.post('/api/notifications/read') } catch {}
      setNotifications(ns => ns.map(n => ({ ...n, read: true })))
    }
  }

  const unread = notifications.filter(n => !n.read).length

  return (
    <div style={styles.wrap} ref={dropRef}>
      <button style={styles.bell} onClick={handleOpen} aria-label="Notifications">
        🔔
        {unread > 0 && <span style={styles.badge}>{unread > 9 ? '9+' : unread}</span>}
      </button>
      {open && (
        <div className="card" style={styles.dropdown}>
          <p style={styles.title}>Notifications</p>
          {notifications.length === 0 && (
            <p className="muted text-sm" style={{ padding: '12px 16px' }}>No notifications</p>
          )}
          {notifications.slice(0, 10).map(n => (
            <div
              key={n.id}
              style={{ ...styles.item, background: n.read ? 'transparent' : 'rgba(99,102,241,0.08)' }}
              onClick={() => {
                setOpen(false)
                if (n.post_id) navigate(`/posts/${n.post_id}`)
                else navigate(`/users/${n.actor_id}`)
              }}
            >
              <img
                src={n.actor.avatar_url || `https://api.dicebear.com/8.x/initials/svg?seed=${n.actor.username}`}
                alt={n.actor.username}
                style={styles.avatar}
              />
              <div>
                <p className="text-sm">{notifText(n)}</p>
                <p className="text-sm muted">{formatDistanceToNow(new Date(n.created_at), { addSuffix: true })}</p>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

const styles = {
  wrap: { position: 'relative' },
  bell: { background: 'none', border: 'none', fontSize: 20, cursor: 'pointer', padding: '4px 6px', position: 'relative' },
  badge: {
    position: 'absolute', top: 0, right: 0,
    background: '#ef4444', color: '#fff', fontSize: 10, fontWeight: 700,
    borderRadius: 10, padding: '1px 4px', minWidth: 16, textAlign: 'center', lineHeight: '14px',
  },
  dropdown: {
    position: 'absolute', right: 0, top: 40, width: 300, maxHeight: 400,
    overflowY: 'auto', zIndex: 100, boxShadow: '0 8px 32px rgba(0,0,0,0.4)',
  },
  title: { padding: '12px 16px 8px', fontWeight: 600, borderBottom: '1px solid var(--border)' },
  item: { display: 'flex', gap: 10, padding: '10px 16px', cursor: 'pointer', alignItems: 'flex-start' },
  avatar: { width: 32, height: 32, borderRadius: '50%', objectFit: 'cover', flexShrink: 0, background: 'var(--border)' },
}
