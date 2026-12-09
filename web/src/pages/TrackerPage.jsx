import React, { useEffect, useState, useCallback } from 'react'
import { Activity, Search, RefreshCw, Loader2, CheckCircle2, Clock } from 'lucide-react'
import { api } from '../api/client'
import TransferStepper from '../components/TransferStepper'
import { formatDateTime, formatKobo } from '../utils/format'

export default function TrackerPage({ initialRef }) {
  const [transfers, setTransfers] = useState([])
  const [selected, setSelected] = useState(null)
  const [searchRef, setSearchRef] = useState(initialRef || '')
  const [loading, setLoading] = useState(true)
  const [searching, setSearching] = useState(false)
  const [searchError, setSearchError] = useState('')

  const fetchTransfers = useCallback(
    async (silent = false) => {
      if (!silent) setLoading(true)
      try {
        const { data } = await api.transfers()
        const list = Array.isArray(data) ? data : []
        setTransfers(list)

        setSelected((prev) => {
          if (initialRef) {
            const match = list.find((t) => t.reference === initialRef)
            if (match) return match
          }
          if (prev) {
            const updated = list.find((t) => t.reference === prev.reference)
            return updated || prev
          }
          return list[0] || null
        })
      } catch {
        // Keep existing state on transient poll hiccup
      } finally {
        if (!silent) setLoading(false)
      }
    },
    [initialRef]
  )

  useEffect(() => {
    fetchTransfers(false)
  }, [fetchTransfers])

  // Auto-poll every 1.5s while any transfer is still in INITIATED or PROCESSING
  useEffect(() => {
    const hasPending =
      transfers.some((t) => t.status !== 'DELIVERED') ||
      (selected && selected.status !== 'DELIVERED')
    if (!hasPending) return
    const timer = setInterval(() => {
      fetchTransfers(true)
    }, 1500)
    return () => clearInterval(timer)
  }, [transfers, selected, fetchTransfers])

  const handleLookupRef = async (e) => {
    e.preventDefault()
    if (!searchRef.trim()) return
    setSearching(true)
    setSearchError('')
    try {
      const { data } = await api.trackTransfer(searchRef.trim())
      setSelected(data)
    } catch {
      setSearchError(`No transfer found with reference "${searchRef.trim()}".`)
    } finally {
      setSearching(false)
    }
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl sm:text-3xl font-bold text-white tracking-tight flex items-center gap-2.5">
            <Activity className="h-7 w-7 text-emerald-400" />
            Live Money Movement Tracker
          </h1>
          <p className="text-sm text-slate-400 mt-1">
            Watch funds move in real time: <span className="text-slate-200">Initiated</span> →{' '}
            <span className="text-amber-300">Processing (ACID Commit)</span> →{' '}
            <span className="text-emerald-400">Delivered (5-Worker Outbox Pool)</span>
          </p>
        </div>
        <button
          onClick={() => fetchTransfers(false)}
          className="inline-flex items-center gap-2 px-3.5 py-2 rounded-xl bg-obsidian-900 border border-slate-800 text-xs font-medium text-slate-300 hover:text-white transition"
        >
          <RefreshCw className="h-3.5 w-3.5" />
          Refresh Status
        </button>
      </div>

      {/* Reference Search Bar */}
      <form onSubmit={handleLookupRef} className="glass-card rounded-2xl p-4 flex flex-wrap gap-3">
        <div className="relative flex-1 min-w-[220px]">
          <Search className="h-4 w-4 text-slate-500 absolute left-3.5 top-1/2 -translate-y-1/2" />
          <input
            type="text"
            value={searchRef}
            onChange={(e) => {
              setSearchRef(e.target.value)
              setSearchError('')
            }}
            placeholder="Track any transfer by reference (e.g. TX-XXXX-YYYY)"
            className="w-full pl-10 pr-4 py-2.5 rounded-xl bg-obsidian-950 border border-slate-700/80 text-sm font-mono text-white placeholder-slate-500 focus:outline-none focus:border-emerald-500"
          />
        </div>
        <button
          type="submit"
          disabled={searching}
          className="px-5 py-2.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-semibold text-sm flex items-center gap-2 disabled:opacity-60 transition"
        >
          {searching ? <Loader2 className="h-4 w-4 animate-spin" /> : <Activity className="h-4 w-4" />}
          Track Reference
        </button>
        {searchError && <p className="w-full text-xs text-rose-400">{searchError}</p>}
      </form>

      {/* Active Transfer Stepper */}
      {loading ? (
        <div className="glass-card rounded-2xl py-16 flex justify-center text-slate-400">
          <Loader2 className="h-6 w-6 animate-spin" />
        </div>
      ) : selected ? (
        <TransferStepper transfer={selected} />
      ) : (
        <div className="glass-card rounded-2xl p-10 text-center">
          <Activity className="h-10 w-10 text-slate-600 mx-auto mb-3" />
          <h3 className="text-base font-semibold text-white">No transfers tracked yet</h3>
          <p className="text-sm text-slate-400 mt-1">
            Send a transfer from the Overview page to watch it animate live through Initiated →
            Processing → Delivered!
          </p>
        </div>
      )}

      {/* All Recent Transfers List */}
      {transfers.length > 0 && (
        <div className="glass-card rounded-2xl p-6">
          <h2 className="text-sm font-bold text-white uppercase tracking-wider mb-4">
            Recent Settlement Pipelines ({transfers.length})
          </h2>
          <div className="space-y-2.5">
            {transfers.map((tr) => {
              const isSelected = selected?.reference === tr.reference
              const delivered = tr.status === 'DELIVERED'
              return (
                <button
                  key={tr.id}
                  onClick={() => {
                    setSelected(tr)
                    setSearchRef(tr.reference)
                  }}
                  className={`w-full text-left p-4 rounded-xl border transition flex flex-wrap items-center justify-between gap-3 ${
                    isSelected
                      ? 'bg-emerald-500/10 border-emerald-500/40'
                      : 'bg-obsidian-950/60 border-slate-800/80 hover:border-slate-700'
                  }`}
                >
                  <div>
                    <div className="flex items-center gap-2">
                      <span className="font-mono text-xs text-slate-200 font-semibold">
                        {tr.reference}
                      </span>
                      <span
                        className={`inline-flex items-center gap-1 text-[11px] font-mono px-2 py-0.5 rounded-full ${
                          delivered
                            ? 'bg-emerald-500/15 text-emerald-300'
                            : 'bg-amber-500/15 text-amber-300'
                        }`}
                      >
                        {delivered ? (
                          <CheckCircle2 className="h-3 w-3" />
                        ) : (
                          <Clock className="h-3 w-3 animate-spin" />
                        )}
                        {tr.status}
                      </span>
                    </div>
                    <p className="text-xs text-slate-400 mt-1">
                      Recipient: <span className="text-slate-200">{tr.recipient_name}</span> ·{' '}
                      {formatDateTime(tr.initiated_at)}
                    </p>
                  </div>
                  <div className="font-mono text-sm font-bold text-white">
                    {formatKobo(tr.amount, tr.currency)}
                  </div>
                </button>
              )
            })}
          </div>
        </div>
      )}
    </div>
  )
}
