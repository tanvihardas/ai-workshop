import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import AttendeeList from '../components/admin/AttendeeList'
import SpeakerManagement from '../components/admin/SpeakerManagement'
import SessionManagement from '../components/admin/SessionManagement'
import Dashboard from '../components/admin/Dashboard'

function Admin() {
  const [activeTab, setActiveTab] = useState('dashboard')
  const [isAuthenticated, setIsAuthenticated] = useState(false)
  const navigate = useNavigate()

  useEffect(() => {
    const token = localStorage.getItem('adminToken')
    if (!token) {
      navigate('/')
      return
    }
    verifyAuth()
  }, [navigate])

  const verifyAuth = async () => {
    const token = localStorage.getItem('adminToken')
    try {
      const response = await fetch('/api/admin/verify', {
        headers: { 'Authorization': `Bearer ${token}` },
      })
      if (response.ok) {
        setIsAuthenticated(true)
      } else {
        localStorage.removeItem('adminToken')
        navigate('/')
      }
    } catch (error) {
      localStorage.removeItem('adminToken')
      navigate('/')
    }
  }

  const handleLogout = () => {
    localStorage.removeItem('adminToken')
    navigate('/')
  }

  if (!isAuthenticated) {
    return <div className="min-h-screen flex items-center justify-center">Verifying...</div>
  }

  const tabs = [
    { id: 'dashboard', label: 'Dashboard' },
    { id: 'attendees', label: 'Attendees' },
    { id: 'speakers', label: 'Speakers' },
    { id: 'sessions', label: 'Sessions' },
  ]

  return (
    <div className="min-h-screen bg-gray-50">
      <nav className="bg-white shadow-lg">
        <div className="container mx-auto px-4">
          <div className="flex justify-between items-center py-4">
            <h1 className="text-2xl font-bold text-gray-900">Admin Dashboard</h1>
            <button
              onClick={handleLogout}
              className="btn-secondary"
            >
              Logout
            </button>
          </div>
          <div className="flex space-x-1 border-b">
            {tabs.map((tab) => (
              <button
                key={tab.id}
                onClick={() => setActiveTab(tab.id)}
                className={`px-6 py-3 font-medium transition-colors ${
                  activeTab === tab.id
                    ? 'text-blue-600 border-b-2 border-blue-600'
                    : 'text-gray-600 hover:text-gray-900'
                }`}
              >
                {tab.label}
              </button>
            ))}
          </div>
        </div>
      </nav>

      <main className="container mx-auto px-4 py-8">
        {activeTab === 'dashboard' && <Dashboard />}
        {activeTab === 'attendees' && <AttendeeList />}
        {activeTab === 'speakers' && <SpeakerManagement />}
        {activeTab === 'sessions' && <SessionManagement />}
      </main>
    </div>
  )
}

export default Admin

