export function formatKobo(kobo, currency = 'NGN') {
  const naira = Number(kobo || 0) / 100
  const symbol = currency === 'USD' ? '$' : '₦'
  return `${symbol}${naira.toLocaleString('en-NG', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`
}

export function nairaToKobo(nairaStr) {
  const parsed = Number(nairaStr)
  if (!Number.isFinite(parsed) || parsed <= 0) return 0
  return Math.round(parsed * 100)
}

export function formatDateTime(ts) {
  if (!ts) return '—'
  const date = new Date(ts)
  if (Number.isNaN(date.getTime())) return '—'
  return date.toLocaleString('en-NG', {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  })
}

export function generateReference(prefix = 'TX') {
  const rand = Math.random().toString(36).substring(2, 8).toUpperCase()
  const stamp = Date.now().toString(36).slice(-4).toUpperCase()
  return `${prefix}-${stamp}-${rand}`
}

export function shortId(id) {
  if (!id) return ''
  return `${id.slice(0, 8)}...${id.slice(-4)}`
}
