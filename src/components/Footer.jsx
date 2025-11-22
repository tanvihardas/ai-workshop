import { useState } from 'react'
import { motion } from 'framer-motion'
import { useNavigate } from 'react-router-dom'

function Footer() {
  const [showLogin, setShowLogin] = useState(false)
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const navigate = useNavigate()

  const handleLogin = async (e) => {
    e.preventDefault()
    setError('')

    try {
      const response = await fetch('/api/admin/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ password }),
      })

      if (response.ok) {
        const data = await response.json()
        localStorage.setItem('adminToken', data.token)
        navigate('/admin')
      } else {
        const errorData = await response.json().catch(() => ({}))
        console.error('Login failed:', {
          status: response.status,
          statusText: response.statusText,
          error: errorData
        })
        setError(errorData.error || `Login failed (Status: ${response.status})`)
      }
    } catch (error) {
      console.error('Login error:', error)
      setError('Unable to connect to server. Please make sure the backend is running on http://localhost:8080')
    }
  }

  return (
    <footer className="bg-gray-900 text-white py-12">
      <div className="container mx-auto px-4">
        <div className="text-center mb-8">
          <h3 className="text-2xl font-bold mb-4">AppDirect India AI Workshop</h3>
          <p className="text-gray-400">© 2024 All rights reserved</p>
        </div>

        <div className="text-center">
          <button
            onClick={() => setShowLogin(!showLogin)}
            className="text-sm text-gray-400 hover:text-white transition-colors underline"
          >
            Admin Login
          </button>

          {showLogin && (
            <motion.div
              initial={{ opacity: 0, y: 10 }}
              animate={{ opacity: 1, y: 0 }}
              className="mt-4 max-w-md mx-auto"
            >
              <form onSubmit={handleLogin} className="bg-gray-800 p-6 rounded-lg">
                <input
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder="Enter admin password"
                  className="w-full px-4 py-2 bg-white text-gray-900 border border-gray-300 rounded-lg mb-4 focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                  required
                />
                {error && (
                  <p className="text-red-400 text-sm mb-4">{error}</p>
                )}
                <button
                  type="submit"
                  className="btn-primary w-full"
                >
                  Login
                </button>
              </form>
            </motion.div>
          )}
        </div>
      </div>
    </footer>
  )
}

export default Footer

