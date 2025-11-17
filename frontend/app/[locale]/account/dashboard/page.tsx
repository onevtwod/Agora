'use client';

import React from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import ProtectedRoute from '@/components/ProtectedRoute';
import useAuth from '@/hooks/useAuth';

export default function DashboardPage() {
  return (
    <ProtectedRoute>
      <DashboardContent />
    </ProtectedRoute>
  );
}

function DashboardContent() {
  const t = useTranslations('account');
  const { user } = useAuth();

  return (
    <div className="container mx-auto px-4 py-8">
      <h1 className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)] mb-2">
        {t('title')}
      </h1>
      <p className="text-sm sm:text-base text-[var(--color-text-secondary)] mb-6 sm:mb-8">
        {t('subtitle')}
      </p>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-6 mb-6 sm:mb-8">
        <Link href="/account/orders" className="card hover:shadow-lg transition-shadow">
          <div className="flex items-center gap-4">
            <div className="w-12 h-12 bg-[var(--color-agora-green)]/10 rounded-lg flex items-center justify-center">
              <svg className="w-6 h-6 text-[var(--color-agora-green)]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M16 11V7a4 4 0 00-8 0v4M5 9h14l1 12H4L5 9z" />
              </svg>
            </div>
            <div>
              <h3 className="font-semibold text-[var(--color-text-primary)]">{t('orders')}</h3>
              <p className="text-sm text-[var(--color-text-secondary)]">{t('ordersDescription')}</p>
            </div>
          </div>
        </Link>

        <Link href="/account/profile" className="card hover:shadow-lg transition-shadow">
          <div className="flex items-center gap-4">
            <div className="w-12 h-12 bg-[var(--color-info)]/10 rounded-lg flex items-center justify-center">
              <svg className="w-6 h-6 text-[var(--color-info)]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />
              </svg>
            </div>
            <div>
              <h3 className="font-semibold text-[var(--color-text-primary)]">{t('profile')}</h3>
              <p className="text-sm text-[var(--color-text-secondary)]">{t('personalInfo')}</p>
            </div>
          </div>
        </Link>

        <Link href="/account/wallet" className="card hover:shadow-lg transition-shadow">
          <div className="flex items-center gap-4">
            <div className="w-12 h-12 bg-[var(--color-warning)]/10 rounded-lg flex items-center justify-center">
              <svg className="w-6 h-6 text-[var(--color-warning)]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </div>
            <div>
              <h3 className="font-semibold text-[var(--color-text-primary)]">Wallet</h3>
              <p className="text-sm text-[var(--color-text-secondary)]">Manage crypto transactions</p>
            </div>
          </div>
        </Link>

        {user?.role === 'seller' && (
          <Link href="/seller/dashboard" className="card hover:shadow-lg transition-shadow">
            <div className="flex items-center gap-4">
              <div className="w-12 h-12 bg-[var(--color-agora-green)]/10 rounded-lg flex items-center justify-center">
                <svg className="w-6 h-6 text-[var(--color-agora-green)]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
                </svg>
              </div>
              <div>
                <h3 className="font-semibold text-[var(--color-text-primary)]">Seller Dashboard</h3>
                <p className="text-sm text-[var(--color-text-secondary)]">Manage your store</p>
              </div>
            </div>
          </Link>
        )}
      </div>

      {/* Recent Activity */}
      <div className="card">
        <h2 className="text-xl font-bold text-[var(--color-text-primary)] mb-4">
          Recent Activity
        </h2>
        <p className="text-[var(--color-text-secondary)]">
          Your recent orders and activities will appear here
        </p>
      </div>
    </div>
  );
}

