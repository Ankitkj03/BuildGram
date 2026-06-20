import { useRef, useState } from 'react'

export default function ImageUpload({ onFile }) {
  const inputRef = useRef()
  const [preview, setPreview] = useState(null)

  function handleChange(e) {
    const file = e.target.files[0]
    if (!file) return
    setPreview(URL.createObjectURL(file))
    onFile(file)
  }

  function clear(e) {
    e.preventDefault()
    setPreview(null)
    onFile(null)
    inputRef.current.value = ''
  }

  return (
    <div>
      {preview && (
        <div style={styles.preview}>
          <img src={preview} alt="preview" style={styles.img} />
          <button className="btn btn-sm btn-danger" onClick={clear} style={{ position: 'absolute', top: 8, right: 8 }}>✕</button>
        </div>
      )}
      <button
        type="button"
        className="btn btn-outline btn-sm"
        onClick={() => inputRef.current.click()}
      >
        📷 Add photo
      </button>
      <input
        ref={inputRef}
        type="file"
        accept="image/jpeg,image/png,image/webp"
        style={{ display: 'none' }}
        onChange={handleChange}
      />
    </div>
  )
}

const styles = {
  preview: { position: 'relative', marginBottom: 8 },
  img: { width: '100%', maxHeight: 240, objectFit: 'cover', borderRadius: 6 },
}
