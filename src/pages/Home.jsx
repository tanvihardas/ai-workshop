import { useState, useEffect } from 'react'
import Hero from '../components/Hero'
import SessionsSpeakers from '../components/SessionsSpeakers'
import RegistrationForm from '../components/RegistrationForm'
import Location from '../components/Location'
import Footer from '../components/Footer'
import SuccessPopup from '../components/SuccessPopup'
import { motion } from 'framer-motion'

function Home() {
  const [showSuccess, setShowSuccess] = useState(false)

  return (
    <div className="min-h-screen">
      <Hero />
      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        transition={{ duration: 0.5 }}
      >
        <SessionsSpeakers />
        <RegistrationForm onSuccess={() => setShowSuccess(true)} />
        <Location />
      </motion.div>
      <Footer />
      {showSuccess && <SuccessPopup onClose={() => setShowSuccess(false)} />}
    </div>
  )
}

export default Home

