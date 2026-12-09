import React from 'react'
import { CheckCircle2, Clock, Loader2, ShieldCheck, Send, Server } from 'lucide-react'
import { formatDateTime, formatKobo } from '../utils/format'

export default function TransferStepper({ transfer }) {
  if (!transfer) return null

  const status = (transfer.status || 'INITIATED').toUpperCase()
  const isProcessingOrDone = status === 'PROCESSING' || status === 'DELIVERED'
  const isDelivered = status === 'DELIVERED'

  const steps = [
    {
      key: 'INITIATED',
      title: 'Initiated',
      subtitle: 'API Validated & Redis SetNX Idempotency Locked',
      time: transfer.initiated_at,
      completed: true,
      active: status === 'INITIATED',
      icon: Send,
    },
    {
      key: 'PROCESSING',
      title: 'Processing',
      subtitle: 'PostgreSQL ACID SELECT FOR UPDATE + Double-Entry Commit',
      time: transfer.processing_at,
      completed: isProcessingOrDone,
      active: status === 'PROCESSING',
      icon: Server,
    },
    {
      key: 'DELIVERED',
      title: 'Delivered',
      subtitle: '5-Goroutine Outbox Worker Pool Dispatched & Settled',
      time: transfer.delivered_at,
      completed: isDelivered,
      active: false,
      icon: ShieldCheck,
    },
  ]

  const progressWidth = isDelivered ? '100%' : status === 'PROCESSING' ? '55%' : '15%'

  return (
    <div className="glass-card rounded-2xl p-6 border border-slate-800/90">
      {/* Header */}
      <div className="flex flex-wrap items-start justify-between gap-4 pb-6 border-b border-slate-800/80">
        <div>
          <div className="flex items-center gap-2.5">
            <span className="font-mono text-xs px-2.5 py-1 rounded-lg bg-slate-800/90 text-slate-300 border border-slate-700/80">
              {transfer.reference}
            </span>
            <span
              className={`inline-flex items-center gap-1.5 text-xs font-semibold px-2.5 py-1 rounded-full border ${
                isDelivered
                  ? 'bg-emerald-500/15 text-emerald-300 border-emerald-500/30'
                  : 'bg-amber-500/15 text-amber-300 border-amber-500/30'
              }`}
            >
              {isDelivered ? (
                <CheckCircle2 className="h-3.5 w-3.5" />
              ) : (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              )}
              {status}
            </span>
          </div>
          <h3 className="text-xl font-bold text-white mt-3">
            {formatKobo(transfer.amount, transfer.currency)}
          </h3>
          <p className="text-sm text-slate-400 mt-0.5">
            To <span className="text-slate-200 font-medium">{transfer.recipient_name}</span>{' '}
            <span className="text-slate-500">({transfer.recipient_email})</span>
          </p>
        </div>

        <div className="text-right text-xs text-slate-400 font-mono space-y-1">
          <div>
            <span className="text-slate-500">FROM:</span> {transfer.from_wallet_id?.slice(0, 12)}...
          </div>
          <div>
            <span className="text-slate-500">TO:</span> {transfer.to_wallet_id?.slice(0, 12)}...
          </div>
        </div>
      </div>

      {/* Animated Progress Track */}
      <div className="mt-6">
        <div className="h-2 w-full rounded-full bg-slate-800/90 overflow-hidden mb-6">
          <div
            className={`h-full rounded-full transition-all duration-700 ease-out ${
              isDelivered
                ? 'bg-gradient-to-r from-emerald-500 via-teal-400 to-cyan-400'
                : 'bg-gradient-to-r from-emerald-500 to-amber-400 animate-pulse'
            }`}
            style={{ width: progressWidth }}
          />
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          {steps.map((step, index) => {
            const StepIcon = step.icon
            return (
              <div
                key={step.key}
                className={`rounded-xl p-4 border transition-all ${
                  step.completed && !step.active
                    ? 'bg-emerald-500/[0.06] border-emerald-500/30'
                    : step.active
                      ? 'bg-amber-500/[0.08] border-amber-500/40 shadow-lg shadow-amber-500/5'
                      : 'bg-obsidian-950/60 border-slate-800/80 opacity-60'
                }`}
              >
                <div className="flex items-center justify-between mb-2.5">
                  <div className="flex items-center gap-2">
                    <div
                      className={`h-7 w-7 rounded-lg flex items-center justify-center ${
                        step.completed && !step.active
                          ? 'bg-emerald-500/20 text-emerald-400'
                          : step.active
                            ? 'bg-amber-500/20 text-amber-300'
                            : 'bg-slate-800 text-slate-500'
                      }`}
                    >
                      {step.active ? (
                        <Loader2 className="h-4 w-4 animate-spin" />
                      ) : step.completed ? (
                        <CheckCircle2 className="h-4 w-4" />
                      ) : (
                        <StepIcon className="h-4 w-4" />
                      )}
                    </div>
                    <span className="font-semibold text-sm text-white">
                      {index + 1}. {step.title}
                    </span>
                  </div>
                </div>
                <p className="text-xs text-slate-400 leading-relaxed min-h-[32px]">
                  {step.subtitle}
                </p>
                <div className="mt-3 pt-2.5 border-t border-slate-800/70 flex items-center gap-1.5 text-[11px] font-mono text-slate-400">
                  <Clock className="h-3 w-3 text-slate-500" />
                  <span>{step.time ? formatDateTime(step.time) : 'Awaiting outbox worker...'}</span>
                </div>
              </div>
            )
          })}
        </div>
      </div>
    </div>
  )
}
