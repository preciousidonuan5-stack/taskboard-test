import { useState, useEffect } from 'preact/hooks';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

export function App() {
  const [message, setMessage] = useState('Loading...');

  useEffect(() => {
    fetch(API_URL + '/api/hello')
      .then(r => r.json())
      .then(data => setMessage(data.message))
      .catch(() => setMessage('Could not connect to API'));
  }, []);

  return (
    <div style={{ maxWidth: '600px', margin: '40px auto', fontFamily: 'system-ui, sans-serif', padding: '0 20px' }}>
      <h1 style={{ fontSize: '24px', marginBottom: '8px' }}>taskboard-mongo</h1>
      <p style={{ color: '#666' }}>{message}</p>
      <p style={{ marginTop: '32px', fontSize: '13px', color: '#999' }}>
        Built with quikdb-frame
      </p>
    </div>
  );
}
