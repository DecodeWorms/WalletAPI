import React, { useState } from 'react'
import { Loader2, Wallet } from 'lucide-react'
import { useAuth } from './context/AuthContext'
import Layout from './components/Layout'
import AuthPage from './pages/AuthPage'
import DashboardPage from './pages/DashboardPage'
import TrackerPage from './pages/TrackerPage'
import HistoryPage from './pages/HistoryPage'
import ConcurrencyLabPage from './pages/ConcurrencyLabPage'
import SecurityPage from './pages/SecurityPage'

export default function App() {
  const { user, loading } = useAuth()
  const [activeTab, setActiveTab] = useState('dashboard')
  const [trackedRef, setTrackedRef] = useState('')

  if (loading) {
    return (
      <div className="min-h-screen flex flex-col items-center justify-center gap-4 text-slate-400">
        <div className="h-12 w-12 rounded-2xl bg-gradient-to-br from-emerald-400 to-cyan-500 flex items-center justify-center shadow-lg shadow-emerald-500/25">
          <Wallet className="h-6 w-6 text-slate-950 stroke-[2.5]" />
        </div>
        <div className="flex items-center gap-2 text-sm font-mono">
          <Loader2 className="h-4 w-4 animate-spin text-emerald-400" />
          Connecting to VaultFlow Engine...
        </div>
      </div>
    )
  }

  if (!user) {
    return <AuthPage />
  }

  const handleTrackTransfer = (ref) => {
    setTrackedRef(ref)
    setActiveTab('tracker')
  }

  return (
    <Layout activeTab={activeTab} setActiveTab={setActiveTab}>
      {activeTab === 'dashboard' && (
        <DashboardPage onTrackTransfer={handleTrackTransfer} onNavigate={setActiveTab} />
      )}
      {activeTab === 'tracker' && <TrackerPage initialRef={trackedRef} />}
      {activeTab === 'history' && <HistoryPage />}
      {activeTab === 'lab' && <ConcurrencyLabPage />}
      {activeTab === 'security' && <SecurityPage />}
    </Layout>
  )
}
