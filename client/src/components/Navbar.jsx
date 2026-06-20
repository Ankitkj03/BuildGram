import { useNavigate, Link } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import NotificationBell from './NotificationBell'

export default function Navbar() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()

  function handleLogout() {
    logout()
    navigate('/login')
  }

  return (
    <nav style={styles.nav}>
      <div className="container" style={styles.inner}>
        <Link to="/feed" style={styles.logo}>BuildGram</Link>
        <div style={styles.right}>
          <button
            style={styles.iconBtn}
            onClick={() => navigate('/search')}
            aria-label="Search"
          >
            🔍
          </button>
          <NotificationBell />
          <img
            src={user?.avatar_url || `https://api.dicebear.com/8.x/initials/svg?seed=${user?.username}`}
            alt={user?.username}
            style={styles.avatar}
            onClick={() => navigate(`/users/${user?.id}`)}
            title={user?.username}
          />
          <button className="btn btn-outline btn-sm" onClick={handleLogout}>
            Logout
          </button>
        </div>
      </div>
    </nav>
  )
}

const styles = {
  nav: {
    position: 'fixed', top: 0, left: 0, right: 0, zIndex: 50,
    background: 'rgba(15,15,15,0.9)', backdropFilter: 'blur(8px)',
    borderBottom: '1px solid var(--border)', height: 56,
  },
  inner: { display: 'flex', alignItems: 'center', justifyContent: 'space-between', height: '100%' },
  logo: { fontSize: 20, fontWeight: 800, color: 'var(--accent)' },
  right: { display: 'flex', alignItems: 'center', gap: 8 },
  iconBtn: { background: 'none', border: 'none', fontSize: 18, cursor: 'pointer', padding: '4px 6px' },
  avatar: { width: 32, height: 32, borderRadius: '50%', objectFit: 'cover', cursor: 'pointer', background: 'var(--border)' },
}
