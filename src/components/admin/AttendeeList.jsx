import { useState, useEffect } from 'react'
import axios from 'axios'

function AttendeeList() {
  const [attendees, setAttendees] = useState([])
  const [loading, setLoading] = useState(true)
  const [selectedAttendee, setSelectedAttendee] = useState(null)

  useEffect(() => {
    fetchAttendees()
  }, [])

  const fetchAttendees = async () => {
    try {
      const token = localStorage.getItem('adminToken')
      const response = await axios.get('/api/admin/attendees', {
        headers: { 'Authorization': `Bearer ${token}` },
      })
      setAttendees(response.data)
    } catch (error) {
      console.error('Error fetching attendees:', error)
    } finally {
      setLoading(false)
    }
  }

  const handleDelete = async (id) => {
    if (!window.confirm('Are you sure you want to delete this attendee?')) return

    try {
      const token = localStorage.getItem('adminToken')
      await axios.delete(`/api/admin/attendees/${id}`, {
        headers: { 'Authorization': `Bearer ${token}` },
      })
      fetchAttendees()
    } catch (error) {
      alert('Error deleting attendee')
    }
  }

  if (loading) {
    return <div className="text-center py-12">Loading attendees...</div>
  }

  return (
    <div>
      <div className="flex justify-between items-center mb-6">
        <h2 className="text-3xl font-bold text-gray-900">Attendees</h2>
        <div className="text-gray-600">Total: {attendees.length}</div>
      </div>

      <div className="card overflow-hidden p-0">
        <div className="overflow-x-auto">
          <table className="w-full">
            <thead className="bg-gray-50 border-b">
              <tr>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Name
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Email
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Designation
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Registered At
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Actions
                </th>
              </tr>
            </thead>
            <tbody className="bg-white divide-y divide-gray-200">
              {attendees.map((attendee) => (
                <tr key={attendee.id} className="hover:bg-gray-50">
                  <td className="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                    {attendee.name}
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    {attendee.email}
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    {attendee.designation}
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    {new Date(attendee.createdAt).toLocaleString()}
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm font-medium">
                    <button
                      onClick={() => setSelectedAttendee(attendee)}
                      className="text-blue-600 hover:text-blue-900 mr-4"
                    >
                      View
                    </button>
                    <button
                      onClick={() => handleDelete(attendee.id)}
                      className="text-red-600 hover:text-red-900"
                    >
                      Delete
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        {attendees.length === 0 && (
          <div className="text-center py-12 text-gray-500">No attendees registered yet</div>
        )}
      </div>

      {selectedAttendee && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4">
          <div className="bg-white rounded-lg p-6 max-w-md w-full">
            <h3 className="text-2xl font-bold mb-4">Attendee Details</h3>
            <div className="space-y-3">
              <div>
                <span className="font-semibold">Name:</span> {selectedAttendee.name}
              </div>
              <div>
                <span className="font-semibold">Email:</span> {selectedAttendee.email}
              </div>
              <div>
                <span className="font-semibold">Designation:</span> {selectedAttendee.designation}
              </div>
              <div>
                <span className="font-semibold">Registered At:</span>{' '}
                {new Date(selectedAttendee.createdAt).toLocaleString()}
              </div>
            </div>
            <button
              onClick={() => setSelectedAttendee(null)}
              className="mt-6 btn-primary w-full"
            >
              Close
            </button>
          </div>
        </div>
      )}
    </div>
  )
}

export default AttendeeList

