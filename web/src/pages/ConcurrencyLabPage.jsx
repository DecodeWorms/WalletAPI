import React, { useState } from 'react'
import { Zap, ShieldAlert, CheckCircle2, Ban, Loader2, Play, Flame } from 'lucide-react'
import { api } from '../api/client'
import { useAuth } from '../context/AuthContext'
import { generateReference, nairaToKobo, formatKobo } from '../utils/format'

export default function ConcurrencyLabPage() {
  const { refreshProfile } = useAuth()
  const [recipientEmail, setRecipientEmail] = useState('')
  const [amountNaira, setAmountNaira] = useState('500')
  const [mode, setMode] = useState('double_spend') // 'double_spend' | 'rate_limit'
  const [running, setRunning] = useState(false)
  const [results, setResults] = useState([])

  const runSimulation = async (e) => {
    e.preventDefault()
    if (!recipientEmail.trim()) return
    const kobo = nairaToKobo(amountNaira)
    if (kobo <= 0) return

    setRunning(true)
    setResults([])

    const count = mode === 'double_spend' ? 10 : 8
    const sharedKey = generateReference('ATTACK')

    const promises = Array.from({ length: count }, (_, idx) => {
      const reqKey = mode === 'double_spend' ? sharedKey : generateReference(`BURST${idx + 1}`)
      return api
        .transfer({
          recipientEmail: recipientEmail.trim(),
          amountKobo: kobo,
          reference: reqKey,
          idempotencyKey: reqKey,
        })
        .then((res) => ({
          id: idx + 1,
          key: reqKey,
          status: res.status,
          latencyMs: res.latencyMs,
          outcome: 'SETTLED',
          message: `Settled (${res.data?.status || 'PROCESSING'})`,
        }))
        .catch((err) => ({
          id: idx + 1,
          key: reqKey,
          status: err.status || 500,
          latencyMs: err.latencyMs || 0,
          outcome:
            err.status === 409
              ? 'IDEMPOTENCY_BLOCKED'
              : err.status === 429
                ? 'RATE_LIMITED'
                : 'REJECTED',
          message: err.message,
        }))
    })

    const settled = await Promise.all(promises)
    setResults(settled)
    await refreshProfile()
    setRunning(false)
  }

  const stats = {
    succeeded: results.filter((r) => r.status >= 200 && r.status < 300).length,
    conflict: results.filter((r) => r.status === 409).length,
    rateLimited: results.filter((r) => r.status === 429).length,
    other: results.filter((r) => r.status >= 400 && r.status !== 409 && r.status !== 429).length,
  }

  return (
    <div className="space-y-6">
      <div>
        <div className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-amber-500/15 border border-amber-500/30 text-amber-300 text-xs font-mono mb-2">
          <Flame className="h-3.5 w-3.5" />
          LIVE DISTRIBUTED SYSTEMS BENCHMARK
        </div>
        <h1 className="text-2xl sm:text-3xl font-bold text-white tracking-tight flex items-center gap-2.5">
          <Zap className="h-7 w-7 text-amber-400" />
          Double-Spend &amp; Rate-Limit Simulator
        </h1>
        <p className="text-sm text-slate-400 mt-1 max-w-2xl">
          Fire simultaneous parallel HTTP requests at the Go backend to prove in real time that{' '}
          <strong className="text-slate-200">Redis SetNX Idempotency</strong>,{' '}
          <strong className="text-slate-200">Fixed-Window Rate Limiting</strong>, and{' '}
          <strong className="text-slate-200">PostgreSQL SELECT FOR UPDATE</strong> prevent double
          spending.
        </p>
      </div>

      {/* Control Panel */}
      <form onSubmit={runSimulation} className="glass-card rounded-2xl p-6 space-y-5">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
          <button
            type="button"
            onClick={() => setMode('double_spend')}
            className={`p-4 rounded-xl border text-left transition ${
              mode === 'double_spend'
                ? 'bg-emerald-500/10 border-emerald-500/40'
                : 'bg-obsidian-950/70 border-slate-800 hover:border-slate-700'
            }`}
          >
            <div className="font-semibold text-sm text-white">
              Mode 1: Double-Spend Replay Attack (10x Parallel)
            </div>
            <p className="text-xs text-slate-400 mt-1">
              Fires 10 concurrent transfers using the <strong>exact same</strong>{' '}
              <code className="text-emerald-300">X-Idempotency-Key</code>. Expect 1 settled + 9
              blocked (<code className="text-amber-300">409 / 429</code>).
            </p>
          </button>

          <button
            type="button"
            onClick={() => setMode('rate_limit')}
            className={`p-4 rounded-xl border text-left transition ${
              mode === 'rate_limit'
                ? 'bg-cyan-500/10 border-cyan-500/40'
                : 'bg-obsidian-950/70 border-slate-800 hover:border-slate-700'
            }`}
          >
            <div className="font-semibold text-sm text-white">
              Mode 2: Burst Rate-Limit Test (8x Distinct Keys)
            </div>
            <p className="text-xs text-slate-400 mt-1">
              Fires 8 unique transfers simultaneously to breach the{' '}
              <strong>5 req / 30s Redis Fixed-Window</strong> limit and trigger{' '}
              <code className="text-rose-300">429 Too Many Requests</code>.
            </p>
          </button>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <div className="sm:col-span-2">
            <label className="block text-xs font-medium text-slate-300 mb-1.5">
              Target Recipient Email (must be another registered user)
            </label>
            <input
              type="email"
              required
              value={recipientEmail}
              onChange={(e) => setRecipientEmail(e.target.value)}
              placeholder="recipient@example.com"
              className="w-full px-3.5 py-2.5 rounded-xl bg-obsidian-950 border border-slate-700/80 text-white text-sm focus:outline-none focus:border-amber-400"
            />
          </div>
          <div>
            <label className="block text-xs font-medium text-slate-300 mb-1.5">
              Amount Per Request (₦)
            </label>
            <input
              type="number"
              required
              min="1"
              value={amountNaira}
              onChange={(e) => setAmountNaira(e.target.value)}
              className="w-full px-3.5 py-2.5 rounded-xl bg-obsidian-950 border border-slate-700/80 text-white font-mono text-sm focus:outline-none focus:border-amber-400"
            />
          </div>
        </div>

        <button
          type="submit"
          disabled={running}
          className="px-6 py-3 rounded-xl bg-gradient-to-r from-amber-400 to-orange-500 hover:from-amber-300 hover:to-orange-400 text-slate-950 font-bold text-sm inline-flex items-center gap-2 shadow-lg shadow-amber-500/20 disabled:opacity-60 transition"
        >
          {running ? <Loader2 className="h-4 w-4 animate-spin" /> : <Play className="h-4 w-4" />}
          {running
            ? 'Firing Concurrent Goroutines...'
            : `Launch ${mode === 'double_spend' ? '10x Double-Spend' : '8x Burst'} Attack (${formatKobo(nairaToKobo(amountNaira))})`}
        </button>
      </form>

      {/* Live Telemetry Matrix */}
      {results.length > 0 && (
        <div className="space-y-4">
          <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
            <div className="glass-card rounded-xl p-4 border-emerald-500/30">
              <p className="text-xs text-slate-400">200 OK (Settled)</p>
              <p className="text-2xl font-mono font-bold text-emerald-400 mt-1">
                {stats.succeeded}
              </p>
            </div>
            <div className="glass-card rounded-xl p-4 border-amber-500/30">
              <p className="text-xs text-slate-400">409 Conflict (Idempotency)</p>
              <p className="text-2xl font-mono font-bold text-amber-400 mt-1">{stats.conflict}</p>
            </div>
            <div className="glass-card rounded-xl p-4 border-rose-500/30">
              <p className="text-xs text-slate-400">429 Rate Limited</p>
              <p className="text-2xl font-mono font-bold text-rose-400 mt-1">{stats.rateLimited}</p>
            </div>
            <div className="glass-card rounded-xl p-4">
              <p className="text-xs text-slate-400">Other Errors</p>
              <p className="text-2xl font-mono font-bold text-slate-300 mt-1">{stats.other}</p>
            </div>
          </div>

          <div className="glass-card rounded-2xl p-5">
            <h3 className="text-sm font-bold text-white mb-3">Concurrent Request Telemetry</h3>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-2.5">
              {results.map((r) => {
                const ok = r.status >= 200 && r.status < 300
                const conflict = r.status === 409
                return (
                  <div
                    key={r.id}
                    className={`p-3 rounded-xl border flex items-center justify-between gap-2 text-xs font-mono ${
                      ok
                        ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-200'
                        : conflict
                          ? 'bg-amber-500/10 border-amber-500/30 text-amber-200'
                          : 'bg-rose-500/10 border-rose-500/30 text-rose-200'
                    }`}
                  >
                    <div className="flex items-center gap-2 min-w-0">
                      {ok ? (
                        <CheckCircle2 className="h-4 w-4 text-emerald-400 shrink-0" />
                      ) : conflict ? (
                        <ShieldAlert className="h-4 w-4 text-amber-400 shrink-0" />
                      ) : (
                        <Ban className="h-4 w-4 text-rose-400 shrink-0" />
                      )}
                      <span className="font-bold">#{r.id}</span>
                      <span className="truncate">{r.message}</span>
                    </div>
                    <div className="shrink-0 flex items-center gap-2">
                      <span className="px-1.5 py-0.5 rounded bg-black/30">{r.status}</span>
                      <span className="text-slate-400">{r.latencyMs}ms</span>
                    </div>
                  </div>
                )
              })}
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
