import React from 'react'
import { useHistory } from 'react-router-dom'

export default function SettingsButton() {
  const history = useHistory()
  return (
    <button aria-label="Settings" title="Settings" onClick={() => history.push('/settings')}>
      ⚙️
    </button>
  )
}
