'use client';

import React from 'react';
import Link from 'next/link';
import ProtectedRoute from '@/components/ProtectedRoute';
import useAuth from '@/hooks/useAuth';
import { SellerStats } from '@/types';

// Mock data
const mockStats: SellerStats = {
  totalSales: 0,
  totalOrders: 0,
  totalProducts: 0,
  revenue: 0,
  period: 'month',
};

export default function SellerDashboardPage() {
  return (
    <ProtectedRoute requiredRole="seller">
      <SellerDashboardContent />
    </ProtectedRoute>
  );
}

function SellerDashboardContent() {
  const { user } = useAuth();
  const stats = mockStats;

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
    }).format(price);
  };

  return (
    <div className="container mx-auto px-4 py-8">
      <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 mb-6 sm:mb-8">
        <div>
          <h1 className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)] mb-2">
            Seller Dashboard
          </h1>
          <p className="text-sm sm:text-base text-[var(--color-text-secondary)]">
            Welcome back, {user?.name || 'Seller'}
          </p>
        </div>
      </div>

      {/* Stats Grid */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 sm:gap-6 mb-6 sm:mb-8">
        <div className="card">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-[var(--color-text-secondary)] mb-1">Total Sales</p>
              <p className="text-2xl font-bold text-[var(--color-text-primary)]">
                {stats.totalSales}
              </p>
            </div>
            <div className="w-12 h-12 bg-[var(--color-agora-green)]/10 rounded-lg flex items-center justify-center">
              <svg className="w-6 h-6 text-[var(--color-agora-green)]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M16 11V7a4 4 0 00-8 0v4M5 9h14l1 12H4L5 9z" />
              </svg>
            </div>
          </div>
        </div>

        <div className="card">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-[var(--color-text-secondary)] mb-1">Total Orders</p>
              <p className="text-2xl font-bold text-[var(--color-text-primary)]">
                {stats.totalOrders}
              </p>
            </div>
            <div className="w-12 h-12 bg-[var(--color-info)]/10 rounded-lg flex items-center justify-center">
              <svg className="w-6 h-6 text-[var(--color-info)]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2" />
              </svg>
            </div>
          </div>
        </div>

        <div className="card">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-[var(--color-text-secondary)] mb-1">Total Products</p>
              <p className="text-2xl font-bold text-[var(--color-text-primary)]">
                {stats.totalProducts}
              </p>
            </div>
            <div className="w-12 h-12 bg-[var(--color-warning)]/10 rounded-lg flex items-center justify-center">
              <svg className="w-6 h-6 text-[var(--color-warning)]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4" />
              </svg>
            </div>
          </div>
        </div>

        <div className="card">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-[var(--color-text-secondary)] mb-1">Revenue</p>
              <p className="text-2xl font-bold text-[var(--color-agora-green)]">
                {formatPrice(stats.revenue)}
              </p>
            </div>
            <div className="w-12 h-12 bg-[var(--color-success)]/10 rounded-lg flex items-center justify-center">
              <svg className="w-6 h-6 text-[var(--color-success)]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </div>
          </div>
        </div>
      </div>

      {/* Quick Actions */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-6 mb-6 sm:mb-8">
        <Link href="/seller/products" className="card hover:shadow-lg transition-shadow">
          <div className="flex items-center gap-4">
            <div className="w-12 h-12 bg-[var(--color-agora-green)]/10 rounded-lg flex items-center justify-center">
              <svg className="w-6 h-6 text-[var(--color-agora-green)]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 6v6m0 0v6m0-6h6m-6 0H6" />
              </svg>
            </div>
            <div>
              <h3 className="font-semibold text-[var(--color-text-primary)]">Manage Products</h3>
              <p className="text-sm text-[var(--color-text-secondary)]">Add, edit, or delete products</p>
            </div>
          </div>
        </Link>

        <Link href="/seller/orders" className="card hover:shadow-lg transition-shadow">
          <div className="flex items-center gap-4">
            <div className="w-12 h-12 bg-[var(--color-info)]/10 rounded-lg flex items-center justify-center">
              <svg className="w-6 h-6 text-[var(--color-info)]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2" />
              </svg>
            </div>
            <div>
              <h3 className="font-semibold text-[var(--color-text-primary)]">Manage Orders</h3>
              <p className="text-sm text-[var(--color-text-secondary)]">View and process orders</p>
            </div>
          </div>
        </Link>

        <Link href="/seller/analytics" className="card hover:shadow-lg transition-shadow">
          <div className="flex items-center gap-4">
            <div className="w-12 h-12 bg-[var(--color-warning)]/10 rounded-lg flex items-center justify-center">
              <svg className="w-6 h-6 text-[var(--color-warning)]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
              </svg>
            </div>
            <div>
              <h3 className="font-semibold text-[var(--color-text-primary)]">Analytics</h3>
              <p className="text-sm text-[var(--color-text-secondary)]">View sales and performance</p>
            </div>
          </div>
        </Link>
      </div>

      {/* Recent Orders */}
      <div className="card">
        <div className="flex items-center justify-between mb-6">
          <h2 className="text-xl font-bold text-[var(--color-text-primary)]">Recent Orders</h2>
          <Link href="/seller/orders" className="text-sm text-[var(--color-agora-green)] hover:underline">
            View All →
          </Link>
        </div>
        <p className="text-[var(--color-text-secondary)]">No recent orders</p>
      </div>
    </div>
  );
}

