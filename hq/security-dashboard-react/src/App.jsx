import { useState, useEffect } from 'react'
import './App.css'

const API_BASE = 'http://localhost:7070'

function RiskGauge({ risk }) {
  if (!risk) return <div className="panel"><p className="muted">Loading risk score...</p></div>
  const levelClass = risk.risk_level.toLowerCase()
  return (
    <div className="panel">
      <h2 className="panel-title">Current Risk Level</h2>
      <div className={`risk-score ${levelClass}`}>{risk.risk_score}</div>
      <div className={`risk-badge ${levelClass}`}>{risk.risk_level}</div>
      <p className="muted">{risk.alert_count} alert(s) in the last {risk.window_minutes} minutes</p>
    </div>
  )
}

function MitreBreakdown({ risk }) {
  if (!risk) return null
  const entries = Object.entries(risk.breakdown || {})
  return (
    <div className="panel">
      <h2 className="panel-title">MITRE ATT&CK Breakdown</h2>
      {entries.length === 0 ? (
        <p className="muted">No tagged techniques in this window</p>
      ) : (
        <ul className="breakdown-list">
          {entries.map(([name, count]) => (
            <li key={name}>
              <span>{name}</span>
              <span className="count-pill">{count}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

function IncidentTable({ incidents }) {
  return (
    <div className="panel wide">
      <h2 className="panel-title">Recent Incidents</h2>
      {incidents.length === 0 ? (
        <p className="muted">No incidents in the last hour</p>
      ) : (
        <table>
          <thead>
            <tr>
              <th>Time</th>
              <th>Signature</th>
              <th>Source</th>
              <th>Destination</th>
              <th>Technique</th>
              <th>Tactic</th>
            </tr>
          </thead>
          <tbody>
            {incidents.map((inc, i) => (
              <tr key={i}>
                <td>{new Date(inc.timestamp).toLocaleTimeString()}</td>
                <td>{inc.signature}</td>
                <td>{inc.src_ip}</td>
                <td>{inc.dest_ip}</td>
                <td><span className="tech-pill">{inc.mitre_technique_id}</span></td>
                <td>{inc.mitre_tactic}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  )
}

function ContainmentPanel({ containments }) {
  const active = containments.filter(c => c.active)
  return (
    <div className="panel wide">
      <h2 className="panel-title">Automated Containment</h2>
      {containments.length === 0 ? (
        <p className="muted">No containment actions taken</p>
      ) : (
        <ul className="breakdown-list">
          {containments.map((c) => (
            <li key={c.container_id}>
              <span>
                <span className={c.active ? "status-dot-red" : "status-dot-gray"}>●</span>{' '}
                {c.container_name} ({c.source_ip}) — {c.reason}
              </span>
              <span className="count-pill">{c.active ? 'ISOLATED' : 'released'}</span>
            </li>
          ))}
        </ul>
      )}
      {active.length > 0 && <p className="muted">{active.length} host(s) currently isolated from the network</p>}
    </div>
  )
}

function App() {
  const [risk, setRisk] = useState(null)
  const [incidents, setIncidents] = useState([])
  const [lastUpdated, setLastUpdated] = useState(null)
  const [error, setError] = useState(null)
  const [containments, setContainments] = useState([])

  async function fetchData() {
    try {
      const [riskRes, incRes, contRes] = await Promise.all([
        fetch(`${API_BASE}/risk`),
        fetch(`${API_BASE}/incidents`),
        fetch(`${API_BASE}/containment`)
      ])
      if (!riskRes.ok || !incRes.ok || !contRes.ok) throw new Error('API returned an error')
      const riskData = await riskRes.json()
      const incData = await incRes.json()
      const contData = await contRes.json()
      setRisk(riskData)
      setIncidents(incData.incidents || [])
      setContainments(contData.containments || [])
      setLastUpdated(new Date())
      setError(null)
    } catch (e) {
      setError(e.message)
    }
  }

  useEffect(() => {
    fetchData()
    const interval = setInterval(fetchData, 10000)
    return () => clearInterval(interval)
  }, [])

  return (
    <div className="app">
      <header>
        <div>
          <h1>Railway Digital Twin</h1>
          <p className="subtitle">Security Operations Center</p>
        </div>
        <div className="status">
          {error ? (
            <span className="error-dot">● risk-api unreachable</span>
          ) : (
            <span className="live-dot">● Live {lastUpdated ? `· updated ${lastUpdated.toLocaleTimeString()}` : ''}</span>
          )}
        </div>
      </header>

      <main>
        <div className="row">
          <RiskGauge risk={risk} />
          <MitreBreakdown risk={risk} />
        </div>
        <IncidentTable incidents={incidents} />
        <ContainmentPanel containments={containments} />
      </main>
    </div>
  )
}

export default App
