'use client';

import React, { createContext, useCallback, useEffect, useState } from 'react';
import api from '../lib/api';

type User = Record<string, unknown> | null;

type Credentials = { email: string; password: string } | Record<string, unknown>;

type AuthContextValue = {
  user: User;
  loading: boolean;
  login: (creds: Credentials) => Promise<void>;
  logout: () => void;
  setUser: (u: User) => void;
};

export const AuthContext = createContext<AuthContextValue | undefined>(undefined);

function getTokenFromCookie(): string | null {
  if (typeof window === 'undefined') return null;
  const m = document.cookie.split('; ').find(s => s.startsWith('token='));
  if (!m) return null;
  return decodeURIComponent(m.split('=')[1]);
}

function setTokenCookie(token: string | null, days = 7) {
  if (typeof window === 'undefined') return;
  if (!token) {
    document.cookie = 'token=; path=/; expires=Thu, 01 Jan 1970 00:00:00 GMT';
    return;
  }
  const maxAge = days * 24 * 60 * 60;
  document.cookie = `token=${encodeURIComponent(token)}; path=/; max-age=${maxAge}; SameSite=Lax`;
}

export const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [user, setUser] = useState<User>(null);
  const [loading, setLoading] = useState(true);

  const bootstrap = useCallback(async () => {
    setLoading(true);
    try {
      const token = getTokenFromCookie();
      if (token) {
        api.setToken(token);
        try {
          const me = await api.get<Record<string, unknown>>('/me');
          setUser(me ?? null);
        } catch (err) {
          // Silently handle auth errors - API might not be available
          if (process.env.NODE_ENV === 'development') {
            console.warn('Failed fetching /me (API may not be configured):', err);
          }
          setUser(null);
        }
      } else {
        setUser(null);
      }
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    bootstrap();
  }, [bootstrap]);

  const login = useCallback(async (creds: Credentials) => {
    setLoading(true);
    try {
      const res = await api.post<{ token?: string; user?: Record<string, unknown> } | null>('/auth/login', creds);
      const token = res?.token ?? null;
      const returnedUser = res?.user ?? null;
      if (token) {
        setTokenCookie(token);
        api.setToken(token);
      }
      if (returnedUser) setUser(returnedUser as User);
      else {
        // attempt to fetch profile
        try {
          const me = await api.get<Record<string, unknown>>('/me');
          setUser(me ?? null);
        } catch (err) {
          // Silently handle auth errors - API might not be available
          if (process.env.NODE_ENV === 'development') {
            console.warn('Failed fetching /me after login (API may not be configured):', err);
          }
          setUser(null);
        }
      }
    } finally {
      setLoading(false);
    }
  }, []);

  const logout = useCallback(() => {
    setTokenCookie(null);
    api.setToken(null);
    setUser(null);
  }, []);

  return (
    <AuthContext.Provider value={{ user, loading, login, logout, setUser }}>
      {children}
    </AuthContext.Provider>
  );
};

export default AuthProvider;
