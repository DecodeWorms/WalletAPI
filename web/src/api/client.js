const DEFAULT_BASE =
  typeof window !== 'undefined' && window.location.port === '5173'
    ? 'http://localhost:8080'
    : ''
const RAW_BASE = import.meta.env.VITE_API_URL ?? DEFAULT_BASE
export const API_BASE_URL = RAW_BASE.replace(/\/+$/, '')

const TOKEN_KEY = 'vaultflow_jwt_token'

export function getStoredToken() {
  return localStorage.getItem(TOKEN_KEY)
}

export function setStoredToken(token) {
  if (token) {
    localStorage.setItem(TOKEN_KEY, token)
  } else {
    localStorage.removeItem(TOKEN_KEY)
  }
}

async function request(path, options = {}) {
  const token = getStoredToken()
  const headers = {
    'Content-Type': 'application/json',
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
    ...(options.headers || {}),
  }

  const startedAt = performance.now()
  const response = await fetch(`${API_BASE_URL}${path}`, {
    ...options,
    headers,
  })
  const latencyMs = Math.round(performance.now() - startedAt)

  const text = await response.text()
  let data = null
  try {
    data = text ? JSON.parse(text) : null
  } catch {
    data = { message: text }
  }

  if (!response.ok) {
    const errMsg =
      (data && (data.error || data.message)) ||
      `Request failed with status ${response.status}`
    const error = new Error(errMsg)
    error.status = response.status
    error.latencyMs = latencyMs
    error.data = data
    throw error
  }

  return { data, status: response.status, latencyMs }
}

export const api = {
  health: () => request('/health'),

  register: (payload) =>
    request('/api/v1/auth/register', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  login: (payload) =>
    request('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  me: () => request('/api/v1/auth/me'),

  changePassword: (payload) =>
    request('/api/v1/auth/change-password', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  logout: () =>
    request('/api/v1/auth/logout', {
      method: 'POST',
    }),

  fundWallet: (amountKobo) =>
    request('/api/v1/wallet/fund', {
      method: 'POST',
      body: JSON.stringify({ amount: amountKobo }),
    }),

  lookupRecipient: (email) =>
    request(`/api/v1/wallets/lookup?email=${encodeURIComponent(email)}`),

  transfer: ({ recipientEmail, amountKobo, reference, idempotencyKey }) =>
    request('/api/v1/transfer', {
      method: 'POST',
      headers: {
        'X-Idempotency-Key': idempotencyKey || reference,
      },
      body: JSON.stringify({
        recipient_email: recipientEmail,
        amount: amountKobo,
        reference,
      }),
    }),

  transactions: () => request('/api/v1/transactions'),

  transfers: () => request('/api/v1/transfers'),

  trackTransfer: (ref) =>
    request(`/api/v1/transfers/${encodeURIComponent(ref)}?ref=${encodeURIComponent(ref)}`),
}
