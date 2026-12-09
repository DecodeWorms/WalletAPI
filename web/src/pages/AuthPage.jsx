import React, { useState } from 'react'
import {
  Wallet,
  ShieldCheck,
  Database,
  Cpu,
  Lock,
  ArrowRight,
  Loader2,
  AlertCircle,
  Sparkles,
} from 'lucide-react'
import { useAuth } from '../context/AuthContext'

const HIGHLIGHTS = [
  {
    icon: Database,
    title: 'ACID Row-Level Locking & Deadlock Prevention',
    desc: 'Ordered PostgreSQL SELECT ... FOR UPDATE with immutable Double-Entry Ledger rows.',
  },
  {
    icon: Lock,
    title: 'Redis Distributed Idempotency & Rate Limiting',
    desc: 'Atomic SetNX locks stop duplicate replay attacks; JWT sessions revoke instantly via Redis blacklist.',
  },
  {
    icon: Cpu,
    title: '5-Goroutine Bounded Transactional Outbox Pool',
    desc: 'Zero dual-writes. Live settlement transitions from INITIATED → PROCESSING → DELIVERED.',
  },
]

export default function AuthPage() {
  const { login, register } = useAuth()
  const [mode, setMode] = useState('login') // 'login' | 'register'
  const [fullName, setFullName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setSubmitting(true)
    try {
      if (mode === 'register') {
        await register(fullName, email, password)
      } else {
        await login(email, password)
      }
    } catch (err) {
      setError(err.message || 'Authentication failed')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="min-h-screen grid grid-cols-1 lg:grid-cols-12">
      {/* Left Architectural Showcase */}
      <div className="hidden lg:flex lg:col-span-7 flex-col justify-between p-12 xl:p-16 relative overflow-hidden border-r border-slate-800/70">
        <div className="absolute inset-0 wallet-mesh opacity-60 pointer-events-none" />
        <div className="relative z-10">
          <div className="flex items-center gap-3">
            <div className="h-11 w-11 rounded-xl bg-gradient-to-br from-emerald-400 to-cyan-500 flex items-center justify-center shadow-lg shadow-emerald-500/25">
              <Wallet className="h-6 w-6 text-slate-950 stroke-[2.5]" />
            </div>
            <div>
              <div className="font-bold text-xl text-white tracking-tight">VaultFlow</div>
              <div className="text-xs font-mono text-emerald-400">
                DISTRIBUTED FINTECH SETTLEMENT ENGINE
              </div>
            </div>
          </div>

          <div className="mt-14 max-w-xl">
            <div className="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-emerald-500/10 border border-emerald-500/25 text-emerald-300 text-xs font-mono mb-6">
              <Sparkles className="h-3.5 w-3.5" />
              BUILT WITH GO · POSTGRESQL · REDIS · WORKER POOLS
            </div>
            <h1 className="text-4xl xl:text-5xl font-extrabold text-white tracking-tight leading-[1.12]">
              Zero-leak financial transfers with{' '}
              <span className="text-transparent bg-clip-text bg-gradient-to-r from-emerald-400 to-cyan-400">
                real-time settlement tracking.
              </span>
            </h1>
            <p className="text-slate-400 text-base mt-5 leading-relaxed">
              Create an account to receive an instant <strong className="text-slate-200">₦50,000.00</strong>{' '}
              sandbox wallet, send money by email, inspect Double-Entry ledger proofs, and run live
              10x Double-Spend Concurrency attacks against the Go engine.
            </p>
          </div>

          <div className="mt-10 space-y-5 max-w-xl">
            {HIGHLIGHTS.map(({ icon: Icon, title, desc }) => (
              <div key={title} className="flex items-start gap-4">
                <div className="h-10 w-10 rounded-xl bg-slate-900/90 border border-slate-700/80 flex items-center justify-center shrink-0">
                  <Icon className="h-5 w-5 text-emerald-400" />
                </div>
                <div>
                  <h3 className="text-sm font-semibold text-white">{title}</h3>
                  <p className="text-xs text-slate-400 mt-0.5 leading-relaxed">{desc}</p>
                </div>
              </div>
            ))}
          </div>
        </div>

        <div className="relative z-10 pt-8 border-t border-slate-800/70 flex items-center justify-between text-xs text-slate-400 font-mono">
          <span>Engineered by Musa Abdulhameed Lawal</span>
          <span className="flex items-center gap-1.5 text-emerald-400">
            <ShieldCheck className="h-4 w-4" /> KOBO-SAFE INT64 LEDGER
          </span>
        </div>
      </div>

      {/* Right Auth Form Panel */}
      <div className="lg:col-span-5 flex items-center justify-center p-6 sm:p-10">
        <div className="w-full max-w-md">
          {/* Mobile Logo */}
          <div className="flex lg:hidden items-center gap-2.5 mb-8 justify-center">
            <div className="h-10 w-10 rounded-xl bg-gradient-to-br from-emerald-400 to-cyan-500 flex items-center justify-center">
              <Wallet className="h-5 w-5 text-slate-950 stroke-[2.5]" />
            </div>
            <span className="font-bold text-xl text-white">VaultFlow</span>
          </div>

          <div className="glass-card rounded-2xl p-7 sm:p-8 shadow-2xl">
            {/* Mode Tabs */}
            <div className="grid grid-cols-2 p-1 rounded-xl bg-obsidian-950 border border-slate-800 mb-6">
              <button
                type="button"
                onClick={() => {
                  setMode('login')
                  setError('')
                }}
                className={`py-2 text-sm font-semibold rounded-lg transition ${
                  mode === 'login'
                    ? 'bg-emerald-500 text-slate-950 shadow'
                    : 'text-slate-400 hover:text-white'
                }`}
              >
                Sign In
              </button>
              <button
                type="button"
                onClick={() => {
                  setMode('register')
                  setError('')
                }}
                className={`py-2 text-sm font-semibold rounded-lg transition ${
                  mode === 'register'
                    ? 'bg-emerald-500 text-slate-950 shadow'
                    : 'text-slate-400 hover:text-white'
                }`}
              >
                Create Account
              </button>
            </div>

            <div className="mb-6">
              <h2 className="text-2xl font-bold text-white">
                {mode === 'login' ? 'Welcome back' : 'Open your sandbox wallet'}
              </h2>
              <p className="text-sm text-slate-400 mt-1">
                {mode === 'login'
                  ? 'Access your ledger, track live transfers, and test concurrency.'
                  : 'New accounts are automatically funded with ₦50,000.00 in demo NGN.'}
              </p>
            </div>

            {error && (
              <div className="mb-5 p-3.5 rounded-xl bg-rose-500/10 border border-rose-500/30 flex items-start gap-2.5 text-sm text-rose-300">
                <AlertCircle className="h-4 w-4 mt-0.5 shrink-0" />
                <span>{error}</span>
              </div>
            )}

            <form onSubmit={handleSubmit} className="space-y-4">
              {mode === 'register' && (
                <div>
                  <label className="block text-xs font-medium text-slate-300 mb-1.5">
                    Full Name
                  </label>
                  <input
                    type="text"
                    required
                    value={fullName}
                    onChange={(e) => setFullName(e.target.value)}
                    placeholder="e.g. Musa Lawal"
                    className="w-full px-3.5 py-2.5 rounded-xl bg-obsidian-950 border border-slate-700/80 text-white placeholder-slate-500 text-sm focus:outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 transition"
                  />
                </div>
              )}

              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1.5">
                  Email Address
                </label>
                <input
                  type="email"
                  required
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder="you@example.com"
                  className="w-full px-3.5 py-2.5 rounded-xl bg-obsidian-950 border border-slate-700/80 text-white placeholder-slate-500 text-sm focus:outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 transition"
                />
              </div>

              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1.5">
                  Password {mode === 'register' && <span className="text-slate-500">(min 6 chars)</span>}
                </label>
                <input
                  type="password"
                  required
                  minLength={6}
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder="••••••••"
                  className="w-full px-3.5 py-2.5 rounded-xl bg-obsidian-950 border border-slate-700/80 text-white placeholder-slate-500 text-sm focus:outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 transition"
                />
              </div>

              <button
                type="submit"
                disabled={submitting}
                className="w-full mt-2 py-3 px-4 rounded-xl bg-gradient-to-r from-emerald-500 to-teal-400 hover:from-emerald-400 hover:to-teal-300 text-slate-950 font-semibold text-sm flex items-center justify-center gap-2 shadow-lg shadow-emerald-500/20 disabled:opacity-60 transition"
              >
                {submitting ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <>
                    <span>{mode === 'login' ? 'Sign In to VaultFlow' : 'Create Free Wallet'}</span>
                    <ArrowRight className="h-4 w-4" />
                  </>
                )}
              </button>
            </form>

            {mode === 'register' && (
              <div className="mt-5 p-3 rounded-xl bg-emerald-500/10 border border-emerald-500/20 text-xs text-emerald-300 text-center">
                Tip: Register 2 accounts (e.g. yours + a friend's) to test instant peer-to-peer
                transfers!
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
