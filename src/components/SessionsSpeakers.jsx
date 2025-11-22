import { useState, useEffect } from 'react'
import { motion } from 'framer-motion'
import axios from 'axios'

function SessionsSpeakers() {
  const [sessions, setSessions] = useState([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fetchSessions()
  }, [])

  const fetchSessions = async () => {
    try {
      const response = await axios.get('/api/sessions')
      setSessions(response.data)
    } catch (error) {
      console.error('Error fetching sessions:', error)
    } finally {
      setLoading(false)
    }
  }

  if (loading) {
    return (
      <section id="sessions" className="py-20 bg-white">
        <div className="container mx-auto px-4">
          <div className="text-center">Loading sessions...</div>
        </div>
      </section>
    )
  }

  return (
    <section id="sessions" className="py-20 bg-gradient-to-b from-white to-gray-50">
      <div className="container mx-auto px-4">
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true }}
          transition={{ duration: 0.6 }}
          className="text-center mb-16"
        >
          <h2 className="text-4xl md:text-5xl font-bold text-gray-900 mb-4">
            Sessions & Speakers
          </h2>
          <p className="text-xl text-gray-600 max-w-2xl mx-auto">
            Explore our curated lineup of AI experts and their insightful sessions
          </p>
        </motion.div>

        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-8">
          {sessions.map((session, index) => (
            <motion.div
              key={session.id}
              initial={{ opacity: 0, y: 30 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true }}
              transition={{ duration: 0.5, delay: index * 0.1 }}
              className="card group"
            >
              <div className="mb-4">
                <h3 className="text-2xl font-bold text-gray-900 mb-2 group-hover:text-blue-600 transition-colors">
                  {session.title}
                </h3>
                <p className="text-gray-600 mb-4">{session.description}</p>
              </div>
              
              {session.speaker && (
                <div className="border-t pt-4">
                  <div className="flex items-center gap-4">
                    {session.speaker.photo && (
                      <img
                        src={session.speaker.photo}
                        alt={session.speaker.name}
                        className="w-16 h-16 rounded-full object-cover"
                      />
                    )}
                    <div>
                      <h4 className="font-semibold text-gray-900">{session.speaker.name}</h4>
                      <p className="text-sm text-gray-600">{session.speaker.designation}</p>
                    </div>
                  </div>
                </div>
              )}
              
              {session.time && (
                <div className="mt-4 text-sm text-gray-500">
                  <span className="font-medium">Time:</span> {session.time}
                </div>
              )}
            </motion.div>
          ))}
        </div>

        {sessions.length === 0 && (
          <div className="text-center py-12 text-gray-500">
            No sessions available yet. Check back soon!
          </div>
        )}
      </div>
    </section>
  )
}

export default SessionsSpeakers

