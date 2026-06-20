import { useState, useCallback, useRef, useEffect } from 'react'
import api from '../api/client'
import PostCard from '../components/PostCard'
import ImageUpload from '../components/ImageUpload'
import { useInfiniteScroll } from '../hooks/useInfiniteScroll'

export default function Feed() {
  const [posts, setPosts] = useState([])
  const [nextCursor, setNextCursor] = useState(null)
  const [hasMore, setHasMore] = useState(true)
  const [loading, setLoading] = useState(false)
  const [initialLoaded, setInitialLoaded] = useState(false)

  // New post form
  const [content, setContent] = useState('')
  const [imageFile, setImageFile] = useState(null)
  const [posting, setPosting] = useState(false)
  const [postError, setPostError] = useState('')

  const loadingRef = useRef(false)

  const loadMore = useCallback(async () => {
    if (loadingRef.current || !hasMore) return
    loadingRef.current = true
    setLoading(true)
    try {
      const params = nextCursor ? `?cursor=${encodeURIComponent(nextCursor)}` : ''
      const { data } = await api.get(`/api/feed${params}`)
      setPosts(p => [...p, ...(data.posts || [])])
      setNextCursor(data.next_cursor || null)
      setHasMore(!!data.next_cursor)
    } catch {
      setHasMore(false)
    } finally {
      setLoading(false)
      loadingRef.current = false
      setInitialLoaded(true)
    }
  }, [nextCursor, hasMore])

  useEffect(() => { loadMore() }, [])

  const sentinelRef = useInfiniteScroll(loadMore, hasMore && initialLoaded)

  async function handlePost(e) {
    e.preventDefault()
    if (!content.trim()) return
    setPosting(true)
    setPostError('')
    try {
      const formData = new FormData()
      formData.append('content', content.trim())
      if (imageFile) formData.append('image', imageFile)
      const { data } = await api.post('/api/posts', formData)
      setPosts(p => [{ ...data, author: JSON.parse(localStorage.getItem('user')), like_count: 0, comment_count: 0, liked_by_me: false }, ...p])
      setContent('')
      setImageFile(null)
    } catch (err) {
      setPostError(err.response?.data?.error || 'Failed to post')
    } finally {
      setPosting(false)
    }
  }

  return (
    <div className="container" style={styles.page}>
      <div className="card" style={styles.composer}>
        <form onSubmit={handlePost}>
          <textarea
            className="input"
            placeholder="What are you building?"
            value={content}
            onChange={e => setContent(e.target.value)}
            maxLength={500}
            rows={3}
            style={{ resize: 'vertical', marginBottom: 8 }}
          />
          <ImageUpload onFile={setImageFile} />
          {postError && <p className="error-msg" style={{ marginTop: 8 }}>{postError}</p>}
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: 8 }}>
            <span className="muted text-sm">{content.length}/500</span>
            <button className="btn btn-primary btn-sm" type="submit" disabled={posting || !content.trim()}>
              {posting ? 'Posting…' : 'Post'}
            </button>
          </div>
        </form>
      </div>

      <div style={styles.feed}>
        {posts.map(post => <PostCard key={post.id} post={post} />)}
        {loading && <p className="muted text-sm" style={{ textAlign: 'center', padding: 16 }}>Loading…</p>}
        {!hasMore && posts.length > 0 && (
          <p className="muted text-sm" style={{ textAlign: 'center', padding: 16 }}>You're all caught up</p>
        )}
        {!loading && initialLoaded && posts.length === 0 && (
          <div className="card" style={{ padding: 32, textAlign: 'center' }}>
            <p className="muted">Follow people to see their posts here.</p>
          </div>
        )}
        <div ref={sentinelRef} style={{ height: 1 }} />
      </div>
    </div>
  )
}

const styles = {
  page: { paddingTop: 72, paddingBottom: 40 },
  composer: { padding: 16, marginBottom: 16 },
  feed: { display: 'flex', flexDirection: 'column', gap: 12 },
}
