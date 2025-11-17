'use client';

import { useTranslations } from 'next-intl';
import Link from 'next/link';
import { useParams } from 'next/navigation';
import useAuth from '@/hooks/useAuth';
import UserMenu from './UserMenu';

export default function AuthLinks() {
  const t = useTranslations('auth');
  const { user, loading } = useAuth();
  const params = useParams();
  const locale = (params?.locale as string) || 'en';

  // Show loading state
  if (loading) {
    return (
      <div className="flex items-center gap-3">
        <div className="h-8 w-8 animate-pulse rounded-full bg-gray-300 dark:bg-gray-700"></div>
      </div>
    );
  }

  // Show UserMenu if authenticated
  if (user) {
    return <UserMenu />;
  }

  // Show Login/Register links if not authenticated
  return (
    <div className="flex items-center gap-3">
      <Link
        href={`/${locale}/login`}
        className="rounded-lg px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-gray-800 transition-colors"
      >
        {t('login')}
      </Link>
      <Link
        href={`/${locale}/register`}
        className="rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 transition-colors"
      >
        {t('signUp')}
      </Link>
    </div>
  );
}
