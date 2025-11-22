import { useState, useEffect } from 'react'
import axios from 'axios'

function SessionManagement() {
  const [sessions, setSessions] = useState([])
  const [speakers, setSpeakers] = useState([])
  const [loading, setLoading] = useState(true)
  const [showForm, setShowForm] = useState(false)
  const [editingSession, setEditingSession] = useState(null)
  const [formData, setFormData] = useState({
    title: '',
    description: '',
    time: '',
    speakerId: ''
  })

  useEffect(() => {
    fetchSessions()
    fetchSpeakers()
  }, [])

  const fetchSessions = async () => {
    try {
      const token = localStorage.getItem('adminToken')
      const response = await axios.get('/api/admin/sessions', {
        headers: { 'Authorization': `Bearer ${token}` },
      })
      setSessions(response.data)
    } catch (error) {
      console.error('Error fetching sessions:', error)
    } finally {
      setLoading(false)
    }
  }

  const fetchSpeakers = async () => {
    try {
      const token = localStorage.getItem('adminToken')
      const response = await axios.get('/api/admin/speakers', {
        headers: { 'Authorization': `Bearer ${token}` },
      })
      setSpeakers(response.data)
    } catch (error) {
      console.error('Error fetching speakers:', error)
    }
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    try {
      const token = localStorage.getItem('adminToken')
      if (editingSession) {
        await axios.put(`/api/admin/sessions/${editingSession.id}`, formData, {
          headers: { 'Authorization': `Bearer ${token}` },
        })
      } else {
        await axios.post('/api/admin/sessions', formData, {
          headers: { 'Authorization': `Bearer ${token}` },
        })
      }
      resetForm()
      fetchSessions()
    } catch (error) {
      alert('Error saving session')
    }
  }

  const handleEdit = (session) => {
    setEditingSession(session)
    setFormData({
      title: session.title,
      description: session.description,
      time: session.time || '',
      speakerId: session.speakerId || ''
    })
    setShowForm(true)
  }

  const handleDelete = async (id) => {
    if (!window.confirm('Are you sure you want to delete this session?')) return

    try {
      const token = localStorage.getItem('adminToken')
      await axios.delete(`/api/admin/sessions/${id}`, {
        headers: { 'Authorization': `Bearer ${token}` },
      })
      fetchSessions()
    } catch (error) {
      alert('Error deleting session')
    }
  }

  const resetForm = () => {
    setFormData({ title: '', description: '', time: '', speakerId: '' })
    setEditingSession(null)
    setShowForm(false)
  }

  if (loading) {
    return <div className="text-center py-12">Loading sessions...</div>
  }

  return (
    <div>
      <div className="flex justify-between items-center mb-6">
        <h2 className="text-3xl font-bold text-gray-900">Session Management</h2>
        <button
          onClick={() => setShowForm(true)}
          className="btn-primary"
        >
          Add Session
        </button>
      </div>

      {showForm && (
        <div className="card mb-6">
          <h3 className="text-xl font-bold mb-4">
            {editingSession ? 'Edit Session' : 'Add New Session'}
          </h3>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">Title *</label>
              <input
                type="text"
                required
                value={formData.title}
                onChange={(e) => setFormData({ ...formData, title: e.target.value })}
                className="input-field"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">Description *</label>
              <textarea
                required
                value={formData.description}
                onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                className="input-field"
                rows="4"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">Time</label>
              <input
                type="text"
                value={formData.time}
                onChange={(e) => setFormData({ ...formData, time: e.target.value })}
                className="input-field"
                placeholder="e.g., 10:00 AM - 11:00 AM"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">Speaker</label>
              <select
                value={formData.speakerId}
                onChange={(e) => setFormData({ ...formData, speakerId: e.target.value })}
                className="input-field"
              >
                <option value="">Select a speaker</option>
                {speakers.map((speaker) => (
                  <option key={speaker.id} value={speaker.id}>
                    {speaker.name}
                  </option>
                ))}
              </select>
            </div>
            <div className="flex gap-4">
              <button type="submit" className="btn-primary">
                {editingSession ? 'Update' : 'Add'} Session
              </button>
              <button type="button" onClick={resetForm} className="btn-secondary">
                Cancel
              </button>
            </div>
          </form>
        </div>
      )}

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        {sessions.map((session) => {
          const speaker = speakers.find((s) => s.id === session.speakerId)
          return (
            <div key={session.id} className="card">
              <h3 className="text-xl font-bold mb-2">{session.title}</h3>
              <p className="text-gray-600 mb-4">{session.description}</p>
              {session.time && (
                <p className="text-sm text-gray-500 mb-2">
                  <span className="font-medium">Time:</span> {session.time}
                </p>
              )}
              {speaker && (
                <p className="text-sm text-gray-500 mb-4">
                  <span className="font-medium">Speaker:</span> {speaker.name}
                </p>
              )}
              <div className="flex gap-2">
                <button
                  onClick={() => handleEdit(session)}
                  className="btn-secondary flex-1"
                >
                  Edit
                </button>
                <button
                  onClick={() => handleDelete(session.id)}
                  className="bg-red-600 hover:bg-red-700 text-white font-semibold py-2 px-4 rounded-lg transition-colors flex-1"
                >
                  Delete
                </button>
              </div>
            </div>
          )
        })}
      </div>

      {sessions.length === 0 && (
        <div className="text-center py-12 text-gray-500">No sessions added yet</div>
      )}
    </div>
  )
}

export default SessionManagement

