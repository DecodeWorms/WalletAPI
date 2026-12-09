import React, { useEffect, useState, useCallback } from 'react'
import {
  Eye,
  EyeOff,
  Copy,
  Check,
  PlusCircle,
  Send,
  Search,
  ArrowUpRight,
  ArrowDownLeft,
  Loader2,
  RefreshCw,
  CheckCircle2,
  AlertCircle,
  Activity,
} from 'lucide-react'
import { useAuth } from '../context/AuthContext'
import { api } from '../api/client'
import { formatKobo, nairaToKobo, generateReference, formatDateTime, shortId } from '../utils/format'

export default function DashboardPage({ onTrackTransfer, onNavigate }) {
  const { user, wallet, refreshProfile, updateLocalBalance } = useAuth()
  const [hideBalance, setHideBalance] = useState(false)
  const [copied, setCopied] = useState(false)

  // Fund modal/drawer state
  const [showFund, setShowFund] = useState(false)
  const [fundNaira, setFundNaira] = useState('25000')
  const [funding, setFunding] = useState(false)
  const [fundMsg, setFundMsg] = useState('')

  // Transfer form state
  const [recipientEmail, setRecipientEmail] = useState('')
  const [recipientInfo, setRecipientInfo] = useState(null)
  const [lookupError, setLookupError] = useState('')
  const [lookingUp, setLookingUp] = useState(false)
  const [amountNaira, setAmountNaira] = useState('')
  const [reference, setReference] = useState(() => generateReference('TX'))
  const [sending, setSending] = useState(false)
  const [transferError, setTransferError] = useState('')
  const [lastTransfer, setLastTransfer] = useState(null)

  // Recent ledger preview
  const [recentTx, setRecentTx] = useState([])
  const [loadingTx, setLoadingTx] = useState(true)

  const loadRecent = useCallback(async () => {
    setLoadingTx(true)
    try {
      const { data } = await api.transactions()
      setRecentTx(Array.isArray(data) ? data.slice(0, 6) : [])
    } catch {
      setRecentTx([])
    } finally {
      setLoadingTx(false)
    }
  }, [])

  useEffect(() => {
    loadRecent()
  }, [loadRecent])

  const handleCopyWallet = () => {
    if (!wallet?.id) return
    navigator.clipboard.writeText(wallet.id)
    setCopied(true)
    setTimeout(() => setCopied(false), 1800)
  }

  const handleFund = async (e) => {
    e.preventDefault()
    const kobo = nairaToKobo(fundNaira)
    if (kobo <= 0) return
    setFunding(true)
    setFundMsg('')
    try {
      const { data } = await api.fundWallet(kobo)
      const newBal = data.Balance ?? data.balance
      if (typeof newBal === 'number') {
        updateLocalBalance(newBal)
      } else {
        await refreshProfile()
      }
      setFundMsg(`Funded ${formatKobo(kobo)} successfully!`)
      loadRecent()
      setTimeout(() => {
        setShowFund(false)
        setFundMsg('')
      }, 1200)
    } catch (err) {
      setFundMsg(err.message || 'Funding failed')
    } finally {
      setFunding(false)
    }
  }

  const handleLookup = async () => {
    if (!recipientEmail.trim()) return
    setLookingUp(true)
    setLookupError('')
    setRecipientInfo(null)
    try {
      const { data } = await api.lookupRecipient(recipientEmail.trim())
      setRecipientInfo(data)
    } catch {
      setLookupError('No registered VaultFlow account found for this email.')
    } finally {
      setLookingUp(false)
    }
  }

  const handleTransfer = async (e) => {
    e.preventDefault()
    setTransferError('')
    setLastTransfer(null)
    const kobo = nairaToKobo(amountNaira)
    if (kobo <= 0) {
      setTransferError('Enter a valid amount greater than ₦0')
      return
    }
    setSending(true)
    try {
      const refToUse = reference.trim() || generateReference('TX')
      const { data } = await api.transfer({
        recipientEmail: recipientEmail.trim(),
        amountKobo: kobo,
        reference: refToUse,
        idempotencyKey: refToUse,
      })
      setLastTransfer(data)
      setAmountNaira('')
      setReference(generateReference('TX'))
      await Promise.all([refreshProfile(), loadRecent()])
    } catch (err) {
      setTransferError(err.message || 'Transfer failed')
    } finally {
      setSending(false)
    }
  }

  return (
    <div className="space-y-6">
      {/* Page Header */}
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl sm:text-3xl font-bold text-white tracking-tight">
            Good day, {user?.full_name?.split(' ')[0]}
          </h1>
          <p className="text-sm text-slate-400 mt-1">
            Real-time ACID wallet balance, instant P2P transfers, and Double-Entry ledger overview.
          </p>
        </div>
        <button
          onClick={() => {
            refreshProfile()
            loadRecent()
          }}
          className="inline-flex items-center gap-2 px-3.5 py-2 rounded-xl bg-obsidian-900 border border-slate-800 text-xs font-medium text-slate-300 hover:text-white hover:border-slate-700 transition"
        >
          <RefreshCw className="h-3.5 w-3.5" />
          Sync Balance
        </button>
      </div>

      {/* Top Grid: Wallet Card + Send Money */}
      <div className="grid grid-cols-1 xl:grid-cols-12 gap-6">
        {/* Wallet Hero Card */}
        <div className="xl:col-span-5 flex flex-col gap-5">
          <div className="wallet-mesh rounded-2xl p-6 border border-emerald-500/25 shadow-2xl relative overflow-hidden">
            <div className="flex items-center justify-between">
              <span className="text-xs font-mono uppercase tracking-wider text-emerald-300/90 px-2.5 py-1 rounded-full bg-emerald-500/15 border border-emerald-500/25">
                {wallet?.currency || 'NGN'} Primary Vault
              </span>
              <button
                onClick={() => setHideBalance(!hideBalance)}
                className="p-2 rounded-lg text-slate-300 hover:bg-white/10 transition"
                title="Toggle balance privacy"
              >
                {hideBalance ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
              </button>
            </div>

            <div className="mt-6">
              <p className="text-xs text-slate-400">Available Ledger Balance</p>
              <div className="text-3xl sm:text-4xl font-extrabold text-white tracking-tight mt-1 font-mono">
                {hideBalance ? '₦ ••••••••' : formatKobo(wallet?.balance, wallet?.currency)}
              </div>
              <p className="text-[11px] font-mono text-emerald-400/80 mt-1.5">
                Stored safely as {wallet?.balance?.toLocaleString() || 0} kobo (int64)
              </p>
            </div>

            <div className="mt-6 pt-4 border-t border-white/10 flex items-center justify-between gap-2">
              <div className="min-w-0">
                <p className="text-[10px] uppercase tracking-wider text-slate-400">Wallet UUID</p>
                <p className="text-xs font-mono text-slate-200 truncate">{shortId(wallet?.id)}</p>
              </div>
              <div className="flex items-center gap-2">
                <button
                  onClick={handleCopyWallet}
                  className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-white/10 hover:bg-white/15 text-xs text-white font-medium transition"
                >
                  {copied ? <Check className="h-3.5 w-3.5 text-emerald-400" /> : <Copy className="h-3.5 w-3.5" />}
                  {copied ? 'Copied' : 'Copy ID'}
                </button>
                <button
                  onClick={() => setShowFund(!showFund)}
                  className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-emerald-500 hover:bg-emerald-400 text-xs text-slate-950 font-semibold transition"
                >
                  <PlusCircle className="h-3.5 w-3.5" />
                  Top Up
                </button>
              </div>
            </div>
          </div>

          {/* Instant Sandbox Top-Up Panel */}
          {showFund && (
            <form
              onSubmit={handleFund}
              className="glass-card rounded-2xl p-5 border border-emerald-500/30 space-y-3"
            >
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-semibold text-white">Instant Sandbox Top-Up</h3>
                <span className="text-[11px] font-mono text-emerald-400">ATOMIC CREDIT</span>
              </div>
              <div className="flex gap-2">
                {['10000', '25000', '100000'].map((preset) => (
                  <button
                    key={preset}
                    type="button"
                    onClick={() => setFundNaira(preset)}
                    className={`flex-1 py-1.5 text-xs font-mono rounded-lg border transition ${
                      fundNaira === preset
                        ? 'bg-emerald-500/20 border-emerald-500/40 text-emerald-300'
                        : 'bg-obsidian-950 border-slate-800 text-slate-400 hover:text-white'
                    }`}
                  >
                    +₦{Number(preset).toLocaleString()}
                  </button>
                ))}
              </div>
              <div className="flex gap-2">
                <input
                  type="number"
                  min="1"
                  step="any"
                  value={fundNaira}
                  onChange={(e) => setFundNaira(e.target.value)}
                  placeholder="Amount in Naira"
                  className="flex-1 px-3 py-2 rounded-xl bg-obsidian-950 border border-slate-700 text-sm text-white font-mono focus:outline-none focus:border-emerald-500"
                />
                <button
                  type="submit"
                  disabled={funding}
                  className="px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-semibold text-sm disabled:opacity-60 flex items-center gap-1.5"
                >
                  {funding && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
                  Fund
                </button>
              </div>
              {fundMsg && <p className="text-xs text-emerald-400">{fundMsg}</p>}
            </form>
          )}

          {/* Quick Architecture Telemetry Card */}
          <div className="glass-card rounded-2xl p-5 grid grid-cols-2 gap-3 text-xs">
            <div className="p-3 rounded-xl bg-obsidian-950/70 border border-slate-800/80">
              <p className="text-slate-400">Row Lock Strategy</p>
              <p className="font-mono text-emerald-400 font-semibold mt-1">Ordered FOR UPDATE</p>
            </div>
            <div className="p-3 rounded-xl bg-obsidian-950/70 border border-slate-800/80">
              <p className="text-slate-400">Outbox Workers</p>
              <p className="font-mono text-cyan-400 font-semibold mt-1">5 Goroutines</p>
            </div>
          </div>
        </div>

        {/* Instant P2P Transfer Console */}
        <div className="xl:col-span-7 glass-card rounded-2xl p-6">
          <div className="flex items-center justify-between mb-5">
            <div>
              <h2 className="text-lg font-bold text-white flex items-center gap-2">
                <Send className="h-4 w-4 text-emerald-400" />
                Send Money Instantly
              </h2>
              <p className="text-xs text-slate-400 mt-0.5">
                Protected by Redis Idempotency (`X-Idempotency-Key`), Rate Limiter &amp; ACID Ledger
              </p>
            </div>
          </div>

          <form onSubmit={handleTransfer} className="space-y-4">
            {/* Recipient Email + Lookup */}
            <div>
              <label className="block text-xs font-medium text-slate-300 mb-1.5">
                Recipient Email Address
              </label>
              <div className="flex gap-2">
                <input
                  type="email"
                  required
                  value={recipientEmail}
                  onChange={(e) => {
                    setRecipientEmail(e.target.value)
                    setRecipientInfo(null)
                    setLookupError('')
                  }}
                  placeholder="recipient@example.com"
                  className="flex-1 px-3.5 py-2.5 rounded-xl bg-obsidian-950 border border-slate-700/80 text-white placeholder-slate-500 text-sm focus:outline-none focus:border-emerald-500"
                />
                <button
                  type="button"
                  onClick={handleLookup}
                  disabled={lookingUp || !recipientEmail.trim()}
                  className="px-4 py-2.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-200 text-xs font-semibold flex items-center gap-1.5 disabled:opacity-50 transition"
                >
                  {lookingUp ? (
                    <Loader2 className="h-3.5 w-3.5 animate-spin" />
                  ) : (
                    <Search className="h-3.5 w-3.5" />
                  )}
                  Verify
                </button>
              </div>
              {recipientInfo?.user && (
                <div className="mt-2 inline-flex items-center gap-1.5 px-3 py-1 rounded-lg bg-emerald-500/10 border border-emerald-500/25 text-xs text-emerald-300">
                  <CheckCircle2 className="h-3.5 w-3.5" />
                  Verified Recipient: <strong>{recipientInfo.user.full_name}</strong>
                </div>
              )}
              {lookupError && <p className="mt-1.5 text-xs text-rose-400">{lookupError}</p>}
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1.5">
                  Amount (NGN ₦)
                </label>
                <input
                  type="number"
                  required
                  min="1"
                  step="any"
                  value={amountNaira}
                  onChange={(e) => setAmountNaira(e.target.value)}
                  placeholder="5000"
                  className="w-full px-3.5 py-2.5 rounded-xl bg-obsidian-950 border border-slate-700/80 text-white font-mono placeholder-slate-500 text-sm focus:outline-none focus:border-emerald-500"
                />
              </div>

              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1.5">
                  Idempotency Reference
                </label>
                <div className="flex gap-1.5">
                  <input
                    type="text"
                    required
                    value={reference}
                    onChange={(e) => setReference(e.target.value)}
                    className="w-full px-3 py-2.5 rounded-xl bg-obsidian-950 border border-slate-700/80 text-emerald-300 font-mono text-xs focus:outline-none focus:border-emerald-500"
                  />
                  <button
                    type="button"
                    onClick={() => setReference(generateReference('TX'))}
                    title="Generate new idempotency key"
                    className="px-2.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-300"
                  >
                    <RefreshCw className="h-3.5 w-3.5" />
                  </button>
                </div>
              </div>
            </div>

            {transferError && (
              <div className="p-3 rounded-xl bg-rose-500/10 border border-rose-500/30 flex items-start gap-2 text-xs text-rose-300">
                <AlertCircle className="h-4 w-4 shrink-0 mt-0.5" />
                <span>{transferError}</span>
              </div>
            )}

            {lastTransfer && (
              <div className="p-4 rounded-xl bg-emerald-500/10 border border-emerald-500/30 flex flex-wrap items-center justify-between gap-3">
                <div className="text-xs text-emerald-200">
                  <div className="font-semibold flex items-center gap-1.5">
                    <CheckCircle2 className="h-4 w-4 text-emerald-400" />
                    Transfer {lastTransfer.reference} committed ({lastTransfer.status})!
                  </div>
                  <p className="text-emerald-300/80 mt-0.5">
                    Outbox worker pool is settling funds to {lastTransfer.recipient_name}.
                  </p>
                </div>
                <button
                  type="button"
                  onClick={() => onTrackTransfer(lastTransfer.reference)}
                  className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-emerald-500 text-slate-950 text-xs font-bold hover:bg-emerald-400 transition"
                >
                  <Activity className="h-3.5 w-3.5" />
                  Track Live Movement
                </button>
              </div>
            )}

            <button
              type="submit"
              disabled={sending}
              className="w-full py-3 px-4 rounded-xl bg-gradient-to-r from-emerald-500 to-cyan-500 hover:from-emerald-400 hover:to-cyan-400 text-slate-950 font-bold text-sm flex items-center justify-center gap-2 shadow-lg shadow-emerald-500/20 disabled:opacity-60 transition"
            >
              {sending ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <>
                  <Send className="h-4 w-4" />
                  Execute ACID Transfer
                </>
              )}
            </button>
          </form>
        </div>
      </div>

      {/* Recent Ledger Entries */}
      <div className="glass-card rounded-2xl p-6">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-base font-bold text-white">Recent Double-Entry Ledger Activity</h2>
          <button
            onClick={() => onNavigate('history')}
            className="text-xs font-semibold text-emerald-400 hover:text-emerald-300"
          >
            View All History →
          </button>
        </div>

        {loadingTx ? (
          <div className="py-10 flex justify-center text-slate-500">
            <Loader2 className="h-5 w-5 animate-spin" />
          </div>
        ) : recentTx.length === 0 ? (
          <div className="py-10 text-center text-sm text-slate-400">
            No transactions yet. Top up your wallet or send a transfer to see immutable Double-Entry
            ledger rows!
          </div>
        ) : (
          <div className="divide-y divide-slate-800/80">
            {recentTx.map((tx) => {
              const isCredit = tx.type === 'CREDIT'
              return (
                <div
                  key={tx.id}
                  className="py-3.5 flex flex-wrap items-center justify-between gap-3"
                >
                  <div className="flex items-center gap-3">
                    <div
                      className={`h-9 w-9 rounded-xl flex items-center justify-center ${
                        isCredit
                          ? 'bg-emerald-500/15 text-emerald-400'
                          : 'bg-rose-500/15 text-rose-400'
                      }`}
                    >
                      {isCredit ? (
                        <ArrowDownLeft className="h-4 w-4" />
                      ) : (
                        <ArrowUpRight className="h-4 w-4" />
                      )}
                    </div>
                    <div>
                      <div className="text-sm font-semibold text-white flex items-center gap-2">
                        <span>{isCredit ? 'Wallet Credit' : 'Wallet Debit'}</span>
                        <span className="font-mono text-[11px] text-slate-400">{tx.reference}</span>
                      </div>
                      <div className="text-xs text-slate-500 mt-0.5">
                        {formatDateTime(tx.created_at)} · Balance: {formatKobo(tx.balance_before)} →{' '}
                        <span className="text-slate-300">{formatKobo(tx.balance_now)}</span>
                      </div>
                    </div>
                  </div>
                  <div
                    className={`font-mono text-sm font-bold ${
                      isCredit ? 'text-emerald-400' : 'text-rose-400'
                    }`}
                  >
                    {isCredit ? '+' : '-'}
                    {formatKobo(tx.amount)}
                  </div>
                </div>
              )
            })}
          </div>
        )}
      </div>
    </div>
  )
}
