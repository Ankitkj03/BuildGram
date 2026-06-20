import { useState } from 'react'
import api from '../api/client'

export default function FollowButton({ userId, isFollowing: initial }) {
  const [following, setFollowing] = useState(initial)
  const [loading, setLoading] = useState(false)

  async function toggle() {
    setLoading(true)
    try {
      if (following) {
        await api.delete(`/api/users/${userId}/follow`)
      } else {
        await api.post(`/api/users/${userId}/follow`)
      }
      setFollowing(f => !f)
    } catch {
      // ignore
    } finally {
      setLoading(false)
    }
  }

  return (
    <button
      className={`btn btn-sm ${following ? 'btn-outline' : 'btn-primary'}`}
      onClick={toggle}
      disabled={loading}
    >
      {following ? 'Unfollow' : 'Follow'}
    </button>
  )
}
