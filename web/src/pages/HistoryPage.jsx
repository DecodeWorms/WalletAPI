import React, { useEffect, useState, useMemo } from 'react'
import { History, ArrowDownLeft, ArrowUpRight, Search, Loader2, RefreshCw } from 'lucide-react'
import { api } from '../api/client'
import { formatDateTime, formatKobo } from '../utils/format'

export default function HistoryPage() {
  const [transactions, setTransactions] = useState([])
  const [loading, setLoading] = useState(true)
  const [filter, setFilter] = useState('ALL') // ALL | CREDIT | DEBIT
  const [query, setQuery] = useState('')

  const load = async () => {
    setLoading(true)
    try {
      const { data } = await api.transactions()
      setTransactions(Array.isArray(data) ? data : [])
    } catch {
      setTransactions([])
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [])

  const filtered = useMemo(() => {
    return transactions.filter((tx) => {
      if (filter !== 'ALL' && tx.type !== filter) return false
      if (query.trim()) {
        const q = query.toLowerCase()
        return (
          tx.reference?.toLowerCase().includes(q) ||
          tx.status?.toLowerCase().includes(q) ||
          tx.type?.toLowerCase().includes(q)
        )
      }
      return true
    })
  }, [transactions, filter, query])

  const totals = useMemo(() => {
    let credits = 0
    let debits = 0
    transactions.forEach((tx) => {
      if (tx.type === 'CREDIT') credits += tx.amount
      if (tx.type === 'DEBIT') debits += tx.amount
    })
    return { credits, debits }
  }, [transactions])

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl sm:text-3xl font-bold text-white tracking-tight flex items-center gap-2.5">
            <History className="h-7 w-7 text-emerald-400" />
            Immutable Double-Entry Ledger
          </h1>
          <p className="text-sm text-slate-400 mt-1">
            Append-only audit trail recording every debit, credit, and exact balance transition.
          </p>
        </div>
        <button
          onClick={load}
          className="inline-flex items-center gap-2 px-3.5 py-2 rounded-xl bg-obsidian-900 border border-slate-800 text-xs font-medium text-slate-300 hover:text-white transition"
        >
          <RefreshCw className="h-3.5 w-3.5" />
          Reload Ledger
        </button>
      </div>

      {/* Summary Metrics */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <div className="glass-card rounded-2xl p-4">
          <p className="text-xs text-slate-400">Total Ledger Entries</p>
          <p className="text-2xl font-bold font-mono text-white mt-1">{transactions.length}</p>
        </div>
        <div className="glass-card rounded-2xl p-4">
          <p className="text-xs text-slate-400">Total Credits In</p>
          <p className="text-2xl font-bold font-mono text-emerald-400 mt-1">
            +{formatKobo(totals.credits)}
          </p>
        </div>
        <div className="glass-card rounded-2xl p-4">
          <p className="text-xs text-slate-400">Total Debits Out</p>
          <p className="text-2xl font-bold font-mono text-rose-400 mt-1">
            -{formatKobo(totals.debits)}
          </p>
        </div>
      </div>

      {/* Filters */}
      <div className="glass-card rounded-2xl p-4 flex flex-wrap items-center justify-between gap-3">
        <div className="flex gap-1.5">
          {['ALL', 'CREDIT', 'DEBIT'].map((type) => (
            <button
              key={type}
              onClick={() => setFilter(type)}
              className={`px-3.5 py-1.5 rounded-lg text-xs font-semibold transition ${
                filter === type
                  ? 'bg-emerald-500 text-slate-950'
                  : 'bg-obsidian-950 text-slate-400 hover:text-white border border-slate-800'
              }`}
            >
              {type}
            </button>
          ))}
        </div>

        <div className="relative min-w-[240px] flex-1 sm:flex-initial">
          <Search className="h-4 w-4 text-slate-500 absolute left-3 top-1/2 -translate-y-1/2" />
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Filter by reference..."
            className="w-full pl-9 pr-3 py-1.5 rounded-lg bg-obsidian-950 border border-slate-700/80 text-xs font-mono text-white placeholder-slate-500 focus:outline-none focus:border-emerald-500"
          />
        </div>
      </div>

      {/* Ledger Table */}
      <div className="glass-card rounded-2xl overflow-hidden">
        {loading ? (
          <div className="py-16 flex justify-center text-slate-400">
            <Loader2 className="h-6 w-6 animate-spin" />
          </div>
        ) : filtered.length === 0 ? (
          <div className="py-14 text-center text-sm text-slate-400">
            No matching ledger records found.
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left border-collapse">
              <thead>
                <tr className="border-b border-slate-800 bg-obsidian-950/60 text-[11px] font-mono uppercase tracking-wider text-slate-400">
                  <th className="py-3.5 px-5">Type</th>
                  <th className="py-3.5 px-5">Reference</th>
                  <th className="py-3.5 px-5">Amount</th>
                  <th className="py-3.5 px-5">Balance Before → Now</th>
                  <th className="py-3.5 px-5">Status</th>
                  <th className="py-3.5 px-5">Timestamp</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800/70 text-sm">
                {filtered.map((tx) => {
                  const isCredit = tx.type === 'CREDIT'
                  return (
                    <tr key={tx.id} className="hover:bg-slate-800/30 transition">
                      <td className="py-3.5 px-5">
                        <span
                          className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-semibold ${
                            isCredit
                              ? 'bg-emerald-500/15 text-emerald-300'
                              : 'bg-rose-500/15 text-rose-300'
                          }`}
                        >
                          {isCredit ? (
                            <ArrowDownLeft className="h-3.5 w-3.5" />
                          ) : (
                            <ArrowUpRight className="h-3.5 w-3.5" />
                          )}
                          {tx.type}
                        </span>
                      </td>
                      <td className="py-3.5 px-5 font-mono text-xs text-slate-200">
                        {tx.reference}
                      </td>
                      <td
                        className={`py-3.5 px-5 font-mono font-bold ${
                          isCredit ? 'text-emerald-400' : 'text-rose-400'
                        }`}
                      >
                        {isCredit ? '+' : '-'}
                        {formatKobo(tx.amount)}
                      </td>
                      <td className="py-3.5 px-5 font-mono text-xs text-slate-400">
                        {formatKobo(tx.balance_before)}{' '}
                        <span className="text-slate-600 mx-1">→</span>{' '}
                        <span className="text-slate-200 font-semibold">
                          {formatKobo(tx.balance_now)}
                        </span>
                      </td>
                      <td className="py-3.5 px-5">
                        <span className="text-[11px] font-mono px-2 py-0.5 rounded bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
                          {tx.status}
                        </span>
                      </td>
                      <td className="py-3.5 px-5 text-xs text-slate-400 font-mono">
                        {formatDateTime(tx.created_at)}
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  )
}
