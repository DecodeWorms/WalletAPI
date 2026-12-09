import React, { useEffect, useState } from 'react'
import {
  LayoutDashboard,
  Activity,
  History,
  ShieldCheck,
  Zap,
  LogOut,
  Wallet,
  Menu,
  X,
} from 'lucide-react'
import { useAuth } from '../context/AuthContext'
import { api } from '../api/client'

const NAV_ITEMS = [
  { id: 'dashboard', label: 'Overview', icon: LayoutDashboard },
  { id: 'tracker', label: 'Money Movement', icon: Activity },
  { id: 'history', label: 'Ledger History', icon: History },
  { id: 'lab', label: 'Concurrency Lab', icon: Zap },
  { id: 'security', label: 'Security', icon: ShieldCheck },
]

export default function Layout({ activeTab, setActiveTab, children }) {
  const { user, logout } = useAuth()
  const [health, setHealth] = useState('checking')
  const [mobileOpen, setMobileOpen] = useState(false)
  const [loggingOut, setLoggingOut] = useState(false)

  useEffect(() => {
    let mounted = true
    const check = async () => {
      try {
        await api.health()
        if (mounted) setHealth('online')
      } catch {
        if (mounted) setHealth('offline')
      }
    }
    check()
    const timer = setInterval(check, 20000)
    return () => {
      mounted = false
      clearInterval(timer)
    }
  }, [])

  const handleLogout = async () => {
    setLoggingOut(true)
    await logout()
    setLoggingOut(false)
  }

  const initials = (user?.full_name || 'U')
    .split(' ')
    .map((p) => p[0])
    .join('')
    .toUpperCase()
    .slice(0, 2)

  return (
    <div className="min-h-screen flex flex-col lg:flex-row">
      {/* Desktop Sidebar */}
      <aside className="hidden lg:flex lg:flex-col lg:w-64 bg-obsidian-900/90 border-r border-slate-800/80 px-4 py-6 sticky top-0 h-screen">
        <div className="flex items-center gap-3 px-2 mb-8">
          <div className="h-10 w-10 rounded-xl bg-gradient-to-br from-emerald-400 to-cyan-500 flex items-center justify-center shadow-lg shadow-emerald-500/20">
            <Wallet className="h-5 w-5 text-slate-950 stroke-[2.5]" />
          </div>
          <div>
            <div className="font-bold text-lg tracking-tight text-white leading-none">VaultFlow</div>
            <div className="text-[11px] font-mono text-emerald-400 mt-1">GO LEDGER ENGINE</div>
          </div>
        </div>

        <nav className="space-y-1.5 flex-1">
          {NAV_ITEMS.map(({ id, label, icon: Icon }) => {
            const active = activeTab === id
            return (
              <button
                key={id}
                onClick={() => setActiveTab(id)}
                className={`w-full flex items-center gap-3 px-3.5 py-2.5 rounded-xl text-sm font-medium transition-all ${
                  active
                    ? 'bg-emerald-500/15 text-emerald-300 border border-emerald-500/30 shadow-sm'
                    : 'text-slate-400 hover:text-slate-100 hover:bg-slate-800/60 border border-transparent'
                }`}
              >
                <Icon className={`h-4 w-4 ${active ? 'text-emerald-400' : 'text-slate-500'}`} />
                <span>{label}</span>
                {id === 'lab' && (
                  <span className="ml-auto text-[10px] font-mono uppercase px-1.5 py-0.5 rounded bg-amber-500/15 text-amber-300 border border-amber-500/25">
                    Demo
                  </span>
                )}
              </button>
            )
          })}
        </nav>

        {/* System Health Pill */}
        <div className="mb-4 px-3 py-2.5 rounded-xl bg-obsidian-950/70 border border-slate-800/80 flex items-center justify-between text-xs">
          <span className="text-slate-400">Go API Engine</span>
          <span className="flex items-center gap-1.5 font-mono">
            <span
              className={`h-2 w-2 rounded-full ${
                health === 'online'
                  ? 'bg-emerald-400 shadow-[0_0_8px_rgba(52,211,153,0.8)]'
                  : health === 'checking'
                    ? 'bg-amber-400 animate-pulse'
                    : 'bg-rose-500'
              }`}
            />
            <span className={health === 'online' ? 'text-emerald-400' : 'text-slate-400'}>
              {health === 'online' ? 'LIVE' : health === 'checking' ? 'SYNC' : 'OFFLINE'}
            </span>
          </span>
        </div>

        {/* User Footer */}
        <div className="pt-4 border-t border-slate-800/80 flex items-center gap-3 px-1">
          <div className="h-9 w-9 rounded-full bg-slate-800 border border-slate-700 flex items-center justify-center text-xs font-bold text-emerald-300">
            {initials}
          </div>
          <div className="min-w-0 flex-1">
            <p className="text-sm font-semibold text-white truncate">{user?.full_name}</p>
            <p className="text-xs text-slate-400 truncate">{user?.email}</p>
          </div>
          <button
            onClick={handleLogout}
            disabled={loggingOut}
            title="Logout & Revoke JWT in Redis"
            className="p-2 rounded-lg text-slate-400 hover:text-rose-400 hover:bg-rose-500/10 transition"
          >
            <LogOut className="h-4 w-4" />
          </button>
        </div>
      </aside>

      {/* Mobile Header */}
      <header className="lg:hidden flex items-center justify-between px-4 py-3.5 bg-obsidian-900/95 border-b border-slate-800/80 sticky top-0 z-30 backdrop-blur">
        <div className="flex items-center gap-2.5">
          <div className="h-8 w-8 rounded-lg bg-gradient-to-br from-emerald-400 to-cyan-500 flex items-center justify-center">
            <Wallet className="h-4 w-4 text-slate-950 stroke-[2.5]" />
          </div>
          <span className="font-bold text-base text-white">VaultFlow</span>
        </div>
        <button
          onClick={() => setMobileOpen(!mobileOpen)}
          className="p-2 rounded-lg text-slate-300 hover:bg-slate-800"
        >
          {mobileOpen ? <X className="h-5 w-5" /> : <Menu className="h-5 w-5" />}
        </button>
      </header>

      {mobileOpen && (
        <div className="lg:hidden bg-obsidian-900 border-b border-slate-800 px-4 py-3 space-y-1 z-20">
          {NAV_ITEMS.map(({ id, label, icon: Icon }) => (
            <button
              key={id}
              onClick={() => {
                setActiveTab(id)
                setMobileOpen(false)
              }}
              className={`w-full flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm font-medium ${
                activeTab === id
                  ? 'bg-emerald-500/15 text-emerald-300'
                  : 'text-slate-400 hover:text-white'
              }`}
            >
              <Icon className="h-4 w-4" />
              {label}
            </button>
          ))}
          <button
            onClick={handleLogout}
            className="w-full flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm font-medium text-rose-400 hover:bg-rose-500/10"
          >
            <LogOut className="h-4 w-4" />
            Logout (Revoke Session)
          </button>
        </div>
      )}

      {/* Main Content Area */}
      <main className="flex-1 min-w-0 px-4 sm:px-6 lg:px-10 py-6 lg:py-8 max-w-6xl w-full mx-auto">
        {children}
      </main>
    </div>
  )
}
