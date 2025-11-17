'use client';

import { useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import useAuth from '@/hooks/useAuth';
import { UserRole } from '@/types';

interface ProtectedRouteProps {
  children: React.ReactNode;
  requireAuth?: boolean;
  requiredRole?: UserRole | UserRole[];
  redirectTo?: string;
}

export default function ProtectedRoute({
  children,
  requireAuth = true,
  requiredRole,
  redirectTo = '/login',
}: ProtectedRouteProps) {
  const { user, loading } = useAuth();
  const router = useRouter();
  const t = useTranslations('auth');

  useEffect(() => {
    if (!loading && requireAuth && !user) {
      router.push(redirectTo);
      return;
    }

    if (!loading && user && requiredRole) {
      const roles = Array.isArray(requiredRole) ? requiredRole : [requiredRole];
      const userRole = user.role as UserRole;
      if (!roles.includes(userRole)) {
        router.push('/account/dashboard');
      }
    }
  }, [user, loading, requireAuth, redirectTo, router, requiredRole]);

  // Show loading state while checking authentication
  if (loading) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="text-lg">{t('loading')}</div>
      </div>
    );
  }

  // If user is not authenticated and auth is required, don't render children
  if (requireAuth && !user) {
    return null;
  }

  // Check role if required
  if (user && requiredRole) {
    const roles = Array.isArray(requiredRole) ? requiredRole : [requiredRole];
    const userRole = user.role as UserRole;
    if (!roles.includes(userRole)) {
      return null;
    }
  }

  // If user is authenticated or auth is not required, render children
  return <>{children}</>;
}
