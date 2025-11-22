import { useState, useEffect } from 'react'
import axios from 'axios'

function SpeakerManagement() {
  const [speakers, setSpeakers] = useState([])
  const [loading, setLoading] = useState(true)
  const [showForm, setShowForm] = useState(false)
  const [editingSpeaker, setEditingSpeaker] = useState(null)
  const [formData, setFormData] = useState({
    name: '',
    designation: '',
    bio: '',
    photo: ''
  })

  useEffect(() => {
    fetchSpeakers()
  }, [])

  const fetchSpeakers = async () => {
    try {
      const token = localStorage.getItem('adminToken')
      const response = await axios.get('/api/admin/speakers', {
        headers: { 'Authorization': `Bearer ${token}` },
      })
      setSpeakers(response.data)
    } catch (error) {
      console.error('Error fetching speakers:', error)
    } finally {
      setLoading(false)
    }
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    try {
      const token = localStorage.getItem('adminToken')
      if (editingSpeaker) {
        await axios.put(`/api/admin/speakers/${editingSpeaker.id}`, formData, {
          headers: { 'Authorization': `Bearer ${token}` },
        })
      } else {
        await axios.post('/api/admin/speakers', formData, {
          headers: { 'Authorization': `Bearer ${token}` },
        })
      }
      resetForm()
      fetchSpeakers()
    } catch (error) {
      alert('Error saving speaker')
    }
  }

  const handleEdit = (speaker) => {
    setEditingSpeaker(speaker)
    setFormData({
      name: speaker.name,
      designation: speaker.designation,
      bio: speaker.bio || '',
      photo: speaker.photo || ''
    })
    setShowForm(true)
  }

  const handleDelete = async (id) => {
    if (!window.confirm('Are you sure you want to delete this speaker?')) return

    try {
      const token = localStorage.getItem('adminToken')
      await axios.delete(`/api/admin/speakers/${id}`, {
        headers: { 'Authorization': `Bearer ${token}` },
      })
      fetchSpeakers()
    } catch (error) {
      alert('Error deleting speaker')
    }
  }

  const resetForm = () => {
    setFormData({ name: '', designation: '', bio: '', photo: '' })
    setEditingSpeaker(null)
    setShowForm(false)
  }

  if (loading) {
    return <div className="text-center py-12">Loading speakers...</div>
  }

  return (
    <div>
      <div className="flex justify-between items-center mb-6">
        <h2 className="text-3xl font-bold text-gray-900">Speaker Management</h2>
        <button
          onClick={() => setShowForm(true)}
          className="btn-primary"
        >
          Add Speaker
        </button>
      </div>

      {showForm && (
        <div className="card mb-6">
          <h3 className="text-xl font-bold mb-4">
            {editingSpeaker ? 'Edit Speaker' : 'Add New Speaker'}
          </h3>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">Name *</label>
              <input
                type="text"
                required
                value={formData.name}
                onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                className="input-field"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">Designation *</label>
              <input
                type="text"
                required
                value={formData.designation}
                onChange={(e) => setFormData({ ...formData, designation: e.target.value })}
                className="input-field"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">Bio</label>
              <textarea
                value={formData.bio}
                onChange={(e) => setFormData({ ...formData, bio: e.target.value })}
                className="input-field"
                rows="3"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">Photo URL</label>
              <input
                type="url"
                value={formData.photo}
                onChange={(e) => setFormData({ ...formData, photo: e.target.value })}
                className="input-field"
              />
            </div>
            <div className="flex gap-4">
              <button type="submit" className="btn-primary">
                {editingSpeaker ? 'Update' : 'Add'} Speaker
              </button>
              <button type="button" onClick={resetForm} className="btn-secondary">
                Cancel
              </button>
            </div>
          </form>
        </div>
      )}

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {speakers.map((speaker) => (
          <div key={speaker.id} className="card">
            {speaker.photo && (
              <img
                src={speaker.photo}
                alt={speaker.name}
                className="w-full h-48 object-cover rounded-lg mb-4"
              />
            )}
            <h3 className="text-xl font-bold mb-2">{speaker.name}</h3>
            <p className="text-gray-600 mb-2">{speaker.designation}</p>
            {speaker.bio && <p className="text-sm text-gray-500 mb-4">{speaker.bio}</p>}
            <div className="flex gap-2">
              <button
                onClick={() => handleEdit(speaker)}
                className="btn-secondary flex-1"
              >
                Edit
              </button>
              <button
                onClick={() => handleDelete(speaker.id)}
                className="bg-red-600 hover:bg-red-700 text-white font-semibold py-2 px-4 rounded-lg transition-colors flex-1"
              >
                Delete
              </button>
            </div>
          </div>
        ))}
      </div>

      {speakers.length === 0 && (
        <div className="text-center py-12 text-gray-500">No speakers added yet</div>
      )}
    </div>
  )
}

export default SpeakerManagement

