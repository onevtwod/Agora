'use client';

import React from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import ProtectedRoute from '@/components/ProtectedRoute';
import { Order, OrderStatus } from '@/types';

// Mock data
const mockOrders: Order[] = [];

export default function OrdersPage() {
  return (
    <ProtectedRoute>
      <OrdersContent />
    </ProtectedRoute>
  );
}

function OrdersContent() {
  const t = useTranslations('account');
  const orders = mockOrders;

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
    }).format(price);
  };

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString();
  };

  const getStatusBadge = (status: OrderStatus) => {
    const statusMap = {
      pending: { label: 'Pending', class: 'badge-warning' },
      processing: { label: 'Processing', class: 'badge-info' },
      confirmed: { label: 'Confirmed', class: 'badge-info' },
      shipped: { label: 'Shipped', class: 'badge-info' },
      delivered: { label: 'Delivered', class: 'badge-success' },
      cancelled: { label: 'Cancelled', class: 'badge-error' },
      refunded: { label: 'Refunded', class: 'badge-error' },
    };
    const statusInfo = statusMap[status] || statusMap.pending;
    return <span className={`badge ${statusInfo.class}`}>{statusInfo.label}</span>;
  };

  if (orders.length === 0) {
    return (
      <div className="container mx-auto px-4 py-8">
        <h1 className="text-3xl font-bold text-[var(--color-text-primary)] mb-8">
          {t('orderHistory')}
        </h1>
        <div className="card text-center py-12">
          <p className="text-[var(--color-text-secondary)] mb-4">{t('noOrders')}</p>
          <Link href="/categories" className="btn btn-primary">
            Start Shopping
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div className="container mx-auto px-4 py-8">
      <h1 className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)] mb-6 sm:mb-8">
        {t('orderHistory')}
      </h1>

      <div className="space-y-4">
        {orders.map((order) => (
          <Link
            key={order.id}
            href={`/account/orders/${order.id}`}
            className="card hover:shadow-lg transition-shadow block"
          >
            <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 sm:gap-4">
              <div className="flex-1">
                <div className="flex flex-col sm:flex-row sm:items-center gap-2 sm:gap-4 mb-2">
                  <span className="font-semibold text-[var(--color-text-primary)] text-sm sm:text-base">
                    {t('orderNumber')} {order.orderNumber}
                  </span>
                  {getStatusBadge(order.status)}
                </div>
                <p className="text-xs sm:text-sm text-[var(--color-text-secondary)]">
                  {t('orderDate')}: {formatDate(order.createdAt)}
                </p>
                <p className="text-xs sm:text-sm text-[var(--color-text-secondary)]">
                  {order.items.length} item(s)
                </p>
              </div>
              <div className="text-left sm:text-right">
                <p className="text-base sm:text-lg font-bold text-[var(--color-agora-green)]">
                  {formatPrice(order.total)}
                </p>
                <span className="text-xs sm:text-sm text-[var(--color-text-secondary)]">
                  {t('viewOrder')} →
                </span>
              </div>
            </div>
          </Link>
        ))}
      </div>
    </div>
  );
}

