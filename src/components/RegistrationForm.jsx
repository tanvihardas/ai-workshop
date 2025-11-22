import { useState, useEffect } from 'react'
import { motion } from 'framer-motion'
import axios from 'axios'

const DESIGNATIONS = [
  'Software Engineer',
  'Senior Software Engineer',
  'Tech Lead',
  'Engineering Manager',
  'Product Manager',
  'Data Scientist',
  'ML Engineer',
  'Student',
  'Other'
]

function RegistrationForm({ onSuccess }) {
  const [formData, setFormData] = useState({
    name: '',
    email: '',
    designation: ''
  })
  const [attendeeCount, setAttendeeCount] = useState(0)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    fetchAttendeeCount()
    const interval = setInterval(fetchAttendeeCount, 5000) // Update every 5 seconds
    return () => clearInterval(interval)
  }, [])

  const fetchAttendeeCount = async () => {
    try {
      const response = await axios.get('/api/attendees/count', {
        timeout: 5000
      })
      setAttendeeCount(response.data.count)
    } catch (error) {
      console.error('Error fetching attendee count:', error)
      // Don't show error for count, just log it
    }
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setLoading(true)

    try {
      const response = await axios.post('/api/attendees', formData, {
        timeout: 10000,
        headers: {
          'Content-Type': 'application/json'
        }
      })
      setFormData({ name: '', email: '', designation: '' })
      onSuccess()
      fetchAttendeeCount()
    } catch (error) {
      console.error('Registration error:', error)
      console.error('Error details:', {
        message: error.message,
        response: error.response?.data,
        status: error.response?.status,
        request: error.request
      })
      if (error.response) {
        const errorMsg = error.response.data?.error || error.response.data?.message || 'Registration failed. Please try again.'
        setError(errorMsg)
      } else if (error.request) {
        setError('Unable to connect to server. Please make sure the backend is running on http://localhost:8080')
      } else {
        setError('Registration failed: ' + (error.message || 'Unknown error'))
      }
    } finally {
      setLoading(false)
    }
  }

  return (
    <section id="register" className="py-20 bg-white">
      <div className="container mx-auto px-4">
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true }}
          transition={{ duration: 0.6 }}
          className="max-w-6xl mx-auto"
        >
          <div className="text-center mb-12">
            <h2 className="text-4xl md:text-5xl font-bold text-gray-900 mb-4">
              Register for the Workshop
            </h2>
            <p className="text-xl text-gray-600">
              Secure your spot at this exclusive AI workshop
            </p>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-3 gap-8 items-start">
            {/* Live Attendee Count */}
            <motion.div
              initial={{ opacity: 0, x: -30 }}
              whileInView={{ opacity: 1, x: 0 }}
              viewport={{ once: true }}
              transition={{ duration: 0.6 }}
              className="lg:col-span-1"
            >
              <div className="card bg-gradient-to-br from-blue-500 to-indigo-600 text-white text-center">
                <div className="text-5xl font-bold mb-2">{attendeeCount}</div>
                <div className="text-xl">Attendees Registered</div>
                <div className="mt-4 text-sm opacity-90">Join the community!</div>
              </div>
            </motion.div>

            {/* Registration Form */}
            <motion.div
              initial={{ opacity: 0, x: 30 }}
              whileInView={{ opacity: 1, x: 0 }}
              viewport={{ once: true }}
              transition={{ duration: 0.6 }}
              className="lg:col-span-2"
            >
              <form onSubmit={handleSubmit} className="card">
                {error && (
                  <div className="mb-4 p-4 bg-red-50 border border-red-200 text-red-700 rounded-lg">
                    {error}
                  </div>
                )}

                <div className="space-y-6">
                  <div>
                    <label htmlFor="name" className="block text-sm font-medium text-gray-700 mb-2">
                      Full Name *
                    </label>
                    <input
                      type="text"
                      id="name"
                      required
                      value={formData.name}
                      onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                      className="input-field"
                      placeholder="Enter your full name"
                    />
                  </div>

                  <div>
                    <label htmlFor="email" className="block text-sm font-medium text-gray-700 mb-2">
                      Email Address *
                    </label>
                    <input
                      type="email"
                      id="email"
                      required
                      value={formData.email}
                      onChange={(e) => setFormData({ ...formData, email: e.target.value })}
                      className="input-field"
                      placeholder="Enter your email"
                    />
                  </div>

                  <div>
                    <label htmlFor="designation" className="block text-sm font-medium text-gray-700 mb-2">
                      Designation *
                    </label>
                    <select
                      id="designation"
                      required
                      value={formData.designation}
                      onChange={(e) => setFormData({ ...formData, designation: e.target.value })}
                      className="input-field"
                    >
                      <option value="">Select your designation</option>
                      {DESIGNATIONS.map((des) => (
                        <option key={des} value={des}>
                          {des}
                        </option>
                      ))}
                    </select>
                  </div>

                  <motion.button
                    type="submit"
                    disabled={loading}
                    whileHover={{ scale: 1.02 }}
                    whileTap={{ scale: 0.98 }}
                    className="w-full btn-primary text-white text-lg py-4 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    {loading ? 'Registering...' : 'Register Now'}
                  </motion.button>
                </div>
              </form>
            </motion.div>
          </div>
        </motion.div>
      </div>
    </section>
  )
}

export default RegistrationForm

