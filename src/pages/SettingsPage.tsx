import React from 'react'

export default function SettingsPage() {
  return (
    <div style={{ padding: 20 }}>
      <h1>Settings</h1>
      <p>Configuration editor (stub). Edit logging, telemetry, and server settings here.</p>
      <pre>{JSON.stringify({ note: 'UI stub — connect to /api/config or use local file' }, null, 2)}</pre>
    </div>
  )
}
