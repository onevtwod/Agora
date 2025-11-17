'use client';

import { useEffect, useState } from 'react';
import { useRouter, useParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import Image from 'next/image';
import Link from 'next/link';
import useAuth from '@/hooks/useAuth';
import useToast from '@/hooks/useToast';
import { GoogleSignUpButton } from '@/components/GoogleSignInButton';
import { getGoogleOAuthConfig } from '@/lib/google-oauth';

export default function LoginPage() {
  const t = useTranslations('auth');
  const { user, loading: authLoading, login } = useAuth();
  const { showError } = useToast();
  const router = useRouter();
  const params = useParams();
  const locale = (params?.locale as string) || 'en';
  
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const isGoogleConfigured = Boolean(getGoogleOAuthConfig());

  // Redirect if already authenticated
  useEffect(() => {
    if (!authLoading && user) {
      router.push(`/${locale}`);
    }
  }, [user, authLoading, router, locale]);

  // Show loading state while checking authentication
  if (authLoading) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="text-lg">{t('loading')}</div>
      </div>
    );
  }

  // Don't render login form if user is authenticated (during redirect)
  if (user) {
    return null;
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setLoading(true);
    try {
      await login({ email, password });
    } catch (err: unknown) {
      const errorMessage = t('loginError');
      setError(errorMessage);
      showError(errorMessage);
    } finally {
      setLoading(false);
    }
  };

  const handleGoogleSuccess = () => {
    setError(null);
  };

  const handleGoogleError = (errorMsg: string) => {
    setError(errorMsg);
  };

  return (
    <div className="flex min-h-screen">
      {/* Left Side - Image */}
      <div className="hidden lg:flex lg:w-1/2 bg-gradient-to-br from-[var(--color-agora-green)]/20 to-[var(--color-agora-dark-bg)] relative overflow-hidden">
        <div className="absolute inset-0 flex items-center justify-center p-12">
          <div className="text-center text-white">
            <h2 className="text-4xl font-bold mb-4">Welcome to Agora</h2>
            <p className="text-lg opacity-90">
              Decentralized e-commerce powered by cryptocurrency
            </p>
          </div>
        </div>
        {/* Decorative background pattern */}
        <div className="absolute inset-0 opacity-10">
          <div className="absolute top-1/4 left-1/4 w-64 h-64 bg-[var(--color-agora-green)] rounded-full blur-3xl"></div>
          <div className="absolute bottom-1/4 right-1/4 w-96 h-96 bg-[var(--color-agora-green)] rounded-full blur-3xl"></div>
        </div>
      </div>

      {/* Right Side - Login Form */}
      <div className="flex-1 flex items-center justify-center bg-[var(--color-background-secondary)] px-4 sm:px-6 lg:px-8 py-12">
        <div className="w-full max-w-md">
          {/* Icon */}
          <div className="flex justify-center mb-8">
            <div className="w-16 h-16 rounded-full bg-[var(--color-background-primary)] flex items-center justify-center">
              <svg className="w-8 h-8 text-[var(--color-text-secondary)]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />
              </svg>
            </div>
          </div>

          {/* Header */}
          <div className="text-center mb-8">
            <h1 className="text-3xl sm:text-4xl font-bold text-[var(--color-text-primary)] mb-2">
              {t('loginTitle') || 'Log in'}
            </h1>
            <p className="text-base text-[var(--color-text-secondary)]">
              {t('loginSubtitle') || 'Welcome back'}
            </p>
          </div>

          {/* Login Form */}
          <div className="space-y-6">
            <form onSubmit={handleSubmit} className="space-y-4">
              <div>
                <label htmlFor="email" className="block text-sm font-medium text-[var(--color-text-primary)] mb-2">
                  {t('email')}
                </label>
                <input
                  id="email"
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder={t('emailPlaceholder') || 'Enter your email'}
                  required
                  className="w-full px-4 py-3 border border-[var(--color-border)] rounded-lg bg-[var(--color-background-secondary)] text-[var(--color-text-primary)] focus:outline-none focus:ring-2 focus:ring-[var(--color-agora-green)] focus:border-transparent transition-all"
                />
              </div>

              <div>
                <div className="flex items-center justify-between mb-2">
                  <label htmlFor="password" className="block text-sm font-medium text-[var(--color-text-primary)]">
                    {t('password')}
                  </label>
                  <Link
                    href={`/${locale}/forgot-password`}
                    className="text-sm text-[var(--color-agora-green)] hover:underline"
                  >
                    {t('forgotPassword')}
                  </Link>
                </div>
                <input
                  id="password"
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder={t('passwordPlaceholder') || 'Enter your password'}
                  required
                  className="w-full px-4 py-3 border border-[var(--color-border)] rounded-lg bg-[var(--color-background-secondary)] text-[var(--color-text-primary)] focus:outline-none focus:ring-2 focus:ring-[var(--color-agora-green)] focus:border-transparent transition-all"
                />
              </div>

              {error && (
                <div className="p-3 rounded-lg bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800">
                  <p className="text-sm text-red-600 dark:text-red-400">{error}</p>
                </div>
              )}

              <button
                type="submit"
                disabled={loading}
                className="w-full py-3 px-4 bg-[var(--color-text-primary)] text-[var(--color-background-secondary)] font-medium rounded-lg hover:opacity-90 transition-opacity disabled:opacity-50 disabled:cursor-not-allowed min-h-[44px]"
              >
                {loading ? t('loggingIn') || 'Logging in...' : t('login') || 'Log in'}
              </button>
            </form>

            {/* OR Divider */}
            {isGoogleConfigured && (
              <div className="relative my-6">
                <div className="absolute inset-0 flex items-center">
                  <div className="w-full border-t border-[var(--color-border)]"></div>
                </div>
                <div className="relative flex justify-center text-sm">
                  <span className="bg-[var(--color-background-secondary)] px-4 text-[var(--color-text-secondary)]">
                    OR
                  </span>
                </div>
              </div>
            )}

            {/* Google Sign Up Button */}
            {isGoogleConfigured && (
              <GoogleSignUpButton
                onSuccess={handleGoogleSuccess}
                onError={handleGoogleError}
              />
            )}

            {/* Sign up link */}
            <div className="text-center text-sm pt-4">
              <span className="text-[var(--color-text-secondary)]">
                {t('noAccount') || "Don't have an account?"}{' '}
              </span>
              <Link
                href={`/${locale}/register`}
                className="font-medium text-[var(--color-agora-green)] hover:underline"
              >
                {t('signUp') || 'Sign up'}
              </Link>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
