'use client';

import React, { useState } from 'react';
import { useTranslations } from 'next-intl';
import ProtectedRoute from '@/components/ProtectedRoute';
import useAuth from '@/hooks/useAuth';

export default function ProfilePage() {
  return (
    <ProtectedRoute>
      <ProfileContent />
    </ProtectedRoute>
  );
}

function ProfileContent() {
  const t = useTranslations('account');
  const { user } = useAuth();
  const [name, setName] = useState(user?.name || '');
  const [email] = useState(user?.email || '');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    // TODO: Update profile
    await new Promise(resolve => setTimeout(resolve, 1000));
    setLoading(false);
  };

  return (
    <div className="container mx-auto px-4 py-8">
      <h1 className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)] mb-6 sm:mb-8">
        {t('profile')}
      </h1>

      <div className="max-w-2xl w-full">
        <form onSubmit={handleSubmit} className="card">
          <h2 className="text-xl font-bold text-[var(--color-text-primary)] mb-6">
            {t('personalInfo')}
          </h2>

          <div className="space-y-4">
            <div className="form-group">
              <label className="form-label">{t('name')}</label>
              <input
                type="text"
                value={name}
                onChange={(e) => setName(e.target.value)}
                className="form-input"
                placeholder={t('name')}
              />
            </div>

            <div className="form-group">
              <label className="form-label">{t('email')}</label>
              <input
                type="email"
                value={email}
                disabled
                className="form-input bg-[var(--color-background-primary)]"
              />
              <p className="form-help">Email cannot be changed</p>
            </div>

            <div className="form-group">
              <label className="form-label">{t('accountType')}</label>
              <input
                type="text"
                value={user?.role || 'buyer'}
                disabled
                className="form-input bg-[var(--color-background-primary)]"
              />
            </div>
          </div>

          <div className="mt-6 flex gap-4">
            <button type="submit" className="btn btn-primary" disabled={loading}>
              {loading ? 'Saving...' : t('saveChanges')}
            </button>
          </div>
        </form>

        {/* Change Password */}
        <div className="card mt-6">
          <h2 className="text-xl font-bold text-[var(--color-text-primary)] mb-6">
            {t('changePassword')}
          </h2>
          <div className="space-y-4">
            <div className="form-group">
              <label className="form-label">{t('currentPassword')}</label>
              <input type="password" className="form-input" />
            </div>
            <div className="form-group">
              <label className="form-label">{t('newPassword')}</label>
              <input type="password" className="form-input" />
            </div>
            <button type="button" className="btn btn-secondary">
              {t('changePassword')}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}

