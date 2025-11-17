'use client';

import { useEffect } from 'react';
import { useRouter, useParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import Link from 'next/link';
import RegisterForm from '@/components/RegisterForm';
import useAuth from '@/hooks/useAuth';

export default function RegisterPage() {
  const t = useTranslations('auth');
  const { user, loading } = useAuth();
  const router = useRouter();
  const params = useParams();
  const locale = (params?.locale as string) || 'en';

  // Redirect if already authenticated
  useEffect(() => {
    if (!loading && user) {
      router.push(`/${locale}`);
    }
  }, [user, loading, router, locale]);

  // Show loading state while checking authentication
  if (loading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-[var(--color-background-secondary)]">
        <div className="text-lg text-[var(--color-text-primary)]">{t('loading')}</div>
      </div>
    );
  }

  // Don't render register form if user is authenticated (during redirect)
  if (user) {
    return null;
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-[var(--color-background-secondary)] px-4 py-8 sm:px-6 lg:px-8">
      <div className="w-full max-w-2xl">
        {/* Modal-like Card */}
        <div className="relative bg-[var(--color-background-primary)] rounded-2xl shadow-2xl border border-[var(--color-border)] p-6 sm:p-8 lg:p-10">
          {/* Close Button */}
          <Link
            href={`/${locale}/login`}
            className="absolute top-4 right-4 sm:top-6 sm:right-6 w-10 h-10 flex items-center justify-center text-[var(--color-text-secondary)] hover:text-[var(--color-agora-green)] hover:bg-[var(--color-background-secondary)] rounded-full transition-all duration-200 group"
            aria-label="Close"
          >
            <svg className="w-5 h-5 group-hover:scale-110 transition-transform" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2.5} d="M6 18L18 6M6 6l12 12" />
            </svg>
          </Link>

          {/* Header */}
          <div className="text-center mb-6 sm:mb-8">
            <h1 className="text-3xl sm:text-4xl lg:text-5xl font-bold text-[var(--color-text-primary)] mb-2">
              {t('signUp')}
            </h1>
          </div>

          {/* Register Form with Stepper */}
          <RegisterForm />

          {/* Login link */}
          <div className="mt-6 sm:mt-8 pt-6 border-t border-[var(--color-border)] text-center text-sm">
            <span className="text-[var(--color-text-secondary)]">
              {t('haveAccount')}{' '}
            </span>
            <Link
              href={`/${locale}/login`}
              className="font-semibold text-[var(--color-agora-green)] hover:underline transition-colors"
            >
              {t('login')}
            </Link>
          </div>
        </div>
      </div>
    </div>
  );
}
