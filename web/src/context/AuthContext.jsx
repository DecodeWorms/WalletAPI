import React, { createContext, useContext, useEffect, useState, useCallback } from 'react'
import { api, getStoredToken, setStoredToken } from '../api/client'

const AuthContext = createContext(null)

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null)
  const [wallet, setWallet] = useState(null)
  const [loading, setLoading] = useState(true)
  const [apiOnline, setApiOnline] = useState(true)

  const refreshProfile = useCallback(async () => {
    const token = getStoredToken()
    if (!token) {
      setUser(null)
      setWallet(null)
      setLoading(false)
      return
    }
    try {
      const { data } = await api.me()
      setUser(data.user)
      setWallet(data.wallet)
      setApiOnline(true)
    } catch (err) {
      if (err.status === 401) {
        setStoredToken(null)
        setUser(null)
        setWallet(null)
      } else {
        setApiOnline(false)
      }
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    refreshProfile()
  }, [refreshProfile])

  const login = async (email, password) => {
    const { data } = await api.login({ email, password })
    setStoredToken(data.token)
    setUser(data.user)
    setWallet(data.wallet)
    return data
  }

  const register = async (fullName, email, password) => {
    const { data } = await api.register({
      full_name: fullName,
      email,
      password,
    })
    setStoredToken(data.token)
    setUser(data.user)
    setWallet(data.wallet)
    return data
  }

  const logout = async () => {
    try {
      await api.logout()
    } catch {
      // Clear local session even if backend token already expired
    } finally {
      setStoredToken(null)
      setUser(null)
      setWallet(null)
    }
  }

  const updateLocalBalance = (newBalance) => {
    setWallet((prev) => (prev ? { ...prev, balance: newBalance } : prev))
  }

  return (
    <AuthContext.Provider
      value={{
        user,
        wallet,
        loading,
        apiOnline,
        login,
        register,
        logout,
        refreshProfile,
        updateLocalBalance,
      }}
    >
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}
