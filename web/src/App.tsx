import { Routes, Route, NavLink } from 'react-router-dom'
import ReportList from './components/ReportList'
import ReportDetail from './components/ReportDetail'
import LiveMonitor from './components/LiveMonitor'

function App() {
  return (
    <>
      <header className="header">
        <div className="container header-inner">
          <h1>🌩️ Storm Dashboard</h1>
          <nav>
            <NavLink to="/" end className={({ isActive }) => isActive ? 'active' : ''}>
              Reports
            </NavLink>
            <NavLink to="/live" className={({ isActive }) => isActive ? 'active' : ''}>
              Live Monitor
            </NavLink>
            <a href="https://github.com/mcenny/storm" target="_blank" rel="noopener noreferrer">
              GitHub
            </a>
          </nav>
        </div>
      </header>

      <main className="container" style={{ paddingTop: '2rem', paddingBottom: '2rem' }}>
        <Routes>
          <Route path="/" element={<ReportList />} />
          <Route path="/report/:name" element={<ReportDetail />} />
          <Route path="/live" element={<LiveMonitor />} />
        </Routes>
      </main>

      <footer className="footer">
        <p>Storm Load Tester v0.1.0</p>
      </footer>
    </>
  )
}

export default App
