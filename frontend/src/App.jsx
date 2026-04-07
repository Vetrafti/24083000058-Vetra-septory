import { useEffect, useState } from 'react'

function App() {
  const [data, setData] = useState(null)
  const [users, setUsers] = useState([])
  const [error, setError] = useState(null)

  const [newName, setNewName] = useState('')
  const [newEmail, setNewEmail] = useState('')

  const fetchUsers = () => {
    fetch('/api/users')
      .then(res => res.json())
      .then(data => setUsers(data || []))
      .catch(err => console.error("Error fetching users:", err))
  }

  useEffect(() => {
    // Simulasi delay sedikit untuk memamerkan animasi loading
    setTimeout(() => {
      fetch('/api/health')
        .then(res => res.json())
        .then(data => setData(data))
        .catch(err => setError(err.toString()))

      fetchUsers()
    }, 800)
  }, [])

  const handleAddUser = (e) => {
    e.preventDefault()
    if (!newName || !newEmail) return
    
    fetch('/api/users', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name: newName, email: newEmail })
    }).then(() => {
      setNewName('')
      setNewEmail('')
      fetchUsers()
    }).catch(console.error)
  }

  const handleDeleteUser = (id) => {
    fetch(`/api/users/${id}`, { method: 'DELETE' })
      .then(() => fetchUsers())
      .catch(console.error)
  }

  return (
    <div className="container">
      <div className="header-title">
        <h1>Nexus Engine</h1>
        <p>Go 1.21 • React Vite • PostgreSQL</p>
      </div>
      
      <div className="grid">
        <div className="card">
          <h2>System Intelligence</h2>
          {error ? (
            <div className="error">⚠️ Communication broken: {error}</div>
          ) : data ? (
            <div>
              <div className="status-row">
                <span className="status-label">Network Status</span>
                <span className={`status-value ${data.status === 'UP' ? 'up' : ''}`}>{data.status}</span>
              </div>
              <div className="status-row">
                <span className="status-label">PostgreSQL Link</span>
                <span className={`status-value ${data.database === 'CONNECTED' ? 'up' : ''}`}>{data.database}</span>
              </div>
              <div className="status-row">
                <span className="status-label">Signal</span>
                <span className="status-value">{data.message}</span>
              </div>
            </div>
          ) : (
            <div className="loading"><div className="spinner"></div> Syncing nodes...</div>
          )}
        </div>

        <div className="card">
          <h2>Active Agents</h2>
          {users.length > 0 ? (
            <ul className="user-list">
              {users.map(u => (
                <li key={u.id} className="user-item">
                  <div className="avatar">
                    {u.name.charAt(0)}
                  </div>
                  <div className="user-info">
                    <strong>{u.name}</strong>
                    <small>{u.email}</small>
                  </div>
                  <button className="btn-delete" onClick={() => handleDeleteUser(u.id)}>Del</button>
                </li>
              ))}
            </ul>
          ) : data ? (
            <div className="error">No agents found in sector.</div>
          ) : (
            <div className="loading"><div className="spinner"></div> Decrypting records...</div>
          )}

          {data && (
            <form className="add-form" onSubmit={handleAddUser}>
              <input type="text" placeholder="Agent Name" value={newName} onChange={e => setNewName(e.target.value)} required />
              <input type="email" placeholder="Agent Email" value={newEmail} onChange={e => setNewEmail(e.target.value)} required />
              <button type="submit" className="btn-add">Add</button>
            </form>
          )}
        </div>
      </div>
    </div>
  )
}

export default App
