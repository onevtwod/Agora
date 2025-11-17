'use client';

import React, { useState, useEffect } from 'react';
import Link from 'next/link';
import ProtectedRoute from '@/components/ProtectedRoute';
import useToast from '@/hooks/useToast';
import { sellerService } from '@/lib/services/seller';
import { Order, OrderStatus } from '@/types';

export default function SellerOrdersPage() {
  return (
    <ProtectedRoute requiredRole="seller">
      <SellerOrdersContent />
    </ProtectedRoute>
  );
}

function SellerOrdersContent() {
  const { showError, showSuccess } = useToast();
  const [orders, setOrders] = useState<Order[]>([]);
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);

  useEffect(() => {
    loadOrders();
  }, [page]);

  const loadOrders = async () => {
    setLoading(true);
    try {
      const response = await sellerService.getMyOrders(page, 20);
      setOrders(response.orders);
      setTotal(response.total);
    } catch (error) {
      showError('Failed to load orders. Please refresh the page.');
    } finally {
      setLoading(false);
    }
  };

  const handleStatusUpdate = async (orderId: string, status: OrderStatus, trackingNumber?: string) => {
    try {
      await sellerService.updateOrderStatus(orderId, { status, trackingNumber });
      showSuccess('Order status updated successfully!');
      loadOrders();
    } catch (error) {
      showError('Failed to update order status. Please try again.');
    }
  };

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

  if (loading) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="text-center py-12">
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-[var(--color-agora-green)] mx-auto mb-4"></div>
          <p className="text-[var(--color-text-secondary)]">Loading orders...</p>
        </div>
      </div>
    );
  }

  return (
    <div className="container mx-auto px-4 py-8">
      <h1 className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)] mb-6 sm:mb-8">
        Manage Orders
      </h1>

      {orders.length === 0 ? (
        <div className="card text-center py-12">
          <p className="text-[var(--color-text-secondary)]">No orders yet</p>
        </div>
      ) : (
        <div className="space-y-4">
          {orders.map((order) => (
            <div key={order.id} className="card">
              <div className="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-3 sm:gap-4">
                <div className="flex-1">
                  <div className="flex flex-col sm:flex-row sm:items-center gap-2 sm:gap-4 mb-2">
                    <span className="font-semibold text-[var(--color-text-primary)] text-sm sm:text-base">
                      Order #{order.orderNumber}
                    </span>
                    {getStatusBadge(order.status)}
                  </div>
                  <p className="text-xs sm:text-sm text-[var(--color-text-secondary)] mb-1">
                    Date: {formatDate(order.createdAt)}
                  </p>
                  <p className="text-xs sm:text-sm text-[var(--color-text-secondary)] mb-1">
                    Items: {order.items.length} • Total: {formatPrice(order.total)}
                  </p>
                  {order.trackingNumber && (
                    <p className="text-xs sm:text-sm text-[var(--color-text-secondary)] break-all">
                      Tracking: {order.trackingNumber}
                    </p>
                  )}
                </div>

                <div className="flex flex-col sm:flex-row lg:flex-col gap-2 w-full sm:w-auto lg:w-auto">
                  <Link
                    href={`/seller/orders/${order.id}`}
                    className="btn btn-secondary btn-sm w-full sm:w-auto"
                  >
                    View Details
                  </Link>

                  {/* Status Update Actions */}
                  {order.status === 'confirmed' && (
                    <button
                      onClick={() => handleStatusUpdate(order.id, 'processing')}
                      className="btn btn-primary btn-sm w-full sm:w-auto"
                    >
                      Mark as Processing
                    </button>
                  )}
                  {order.status === 'processing' && (
                    <div className="space-y-2 w-full">
                      <input
                        type="text"
                        placeholder="Tracking number"
                        id={`tracking-${order.id}`}
                        className="form-input text-sm w-full"
                      />
                      <button
                        onClick={() => {
                          const tracking = (document.getElementById(`tracking-${order.id}`) as HTMLInputElement)?.value;
                          handleStatusUpdate(order.id, 'shipped', tracking);
                        }}
                        className="btn btn-primary btn-sm w-full"
                      >
                        Mark as Shipped
                      </button>
                    </div>
                  )}
                </div>
              </div>
            </div>
          ))}
        </div>
      )}

      {/* Pagination */}
      {total > 20 && (
        <div className="mt-8 flex justify-center gap-2">
          <button
            onClick={() => setPage(p => Math.max(1, p - 1))}
            disabled={page === 1}
            className="btn btn-secondary btn-sm"
          >
            Previous
          </button>
          <span className="flex items-center px-4 text-[var(--color-text-secondary)]">
            Page {page} of {Math.ceil(total / 20)}
          </span>
          <button
            onClick={() => setPage(p => p + 1)}
            disabled={page >= Math.ceil(total / 20)}
            className="btn btn-secondary btn-sm"
          >
            Next
          </button>
        </div>
      )}
    </div>
  );
}

