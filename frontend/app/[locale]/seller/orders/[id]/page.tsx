'use client';

import React, { useState, useEffect } from 'react';
import { useParams, useRouter } from 'next/navigation';
import ProtectedRoute from '@/components/ProtectedRoute';
import useToast from '@/hooks/useToast';
import { sellerService } from '@/lib/services/seller';
import { Order, OrderStatus } from '@/types';

export default function SellerOrderDetailPage() {
  return (
    <ProtectedRoute requiredRole="seller">
      <SellerOrderDetailContent />
    </ProtectedRoute>
  );
}

function SellerOrderDetailContent() {
  const params = useParams();
  const router = useRouter();
  const { showError, showSuccess } = useToast();
  const orderId = params.id as string;
  
  const [order, setOrder] = useState<Order | null>(null);
  const [loading, setLoading] = useState(true);
  const [trackingNumber, setTrackingNumber] = useState('');
  const [updating, setUpdating] = useState(false);

  useEffect(() => {
    loadOrder();
  }, [orderId]);

  const loadOrder = async () => {
    setLoading(true);
    try {
      const orderData = await sellerService.getOrder(orderId);
      setOrder(orderData);
      setTrackingNumber(orderData.trackingNumber || '');
    } catch (error) {
      showError('Failed to load order. Please refresh the page.');
    } finally {
      setLoading(false);
    }
  };

  const handleStatusUpdate = async (status: OrderStatus) => {
    setUpdating(true);
    try {
      await sellerService.updateOrderStatus(orderId, {
        status,
        trackingNumber: trackingNumber || undefined,
      });
      showSuccess('Order status updated successfully!');
      loadOrder();
    } catch (error) {
      showError('Failed to update order status. Please try again.');
    } finally {
      setUpdating(false);
    }
  };

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
    }).format(price);
  };

  if (loading) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="text-center py-12">
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-[var(--color-agora-green)] mx-auto mb-4"></div>
          <p className="text-[var(--color-text-secondary)]">Loading order...</p>
        </div>
      </div>
    );
  }

  if (!order) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="card text-center py-12">
          <p className="text-[var(--color-text-secondary)] mb-4">Order not found</p>
          <button onClick={() => router.push('/seller/orders')} className="btn btn-primary">
            Back to Orders
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="container mx-auto px-4 py-8">
      <div className="mb-8">
        <button
          onClick={() => router.push('/seller/orders')}
          className="text-[var(--color-agora-green)] hover:underline mb-4 text-sm sm:text-base"
        >
          ← Back to Orders
        </button>
        <h1 className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)]">
          Order #{order.orderNumber}
        </h1>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 sm:gap-8">
        {/* Main Content */}
        <div className="lg:col-span-2 space-y-4 sm:space-y-6 order-2 lg:order-1">
          {/* Order Items */}
          <div className="card">
            <h2 className="text-xl font-bold text-[var(--color-text-primary)] mb-4">
              Order Items
            </h2>
            <div className="space-y-4">
              {order.items.map((item) => (
                <div key={item.id} className="flex gap-4 pb-4 border-b border-[var(--color-border)] last:border-0">
                  <div className="w-20 h-20 bg-[var(--color-background-primary)] rounded flex-shrink-0" />
                  <div className="flex-1">
                    <h3 className="font-semibold text-[var(--color-text-primary)]">
                      {item.product.name}
                    </h3>
                    <p className="text-sm text-[var(--color-text-secondary)]">
                      Quantity: {item.quantity} × {formatPrice(item.price)}
                    </p>
                    <p className="text-[var(--color-agora-green)] font-semibold">
                      {formatPrice(item.subtotal)}
                    </p>
                  </div>
                </div>
              ))}
            </div>
          </div>

          {/* Shipping Address */}
          <div className="card">
            <h2 className="text-xl font-bold text-[var(--color-text-primary)] mb-4">
              Shipping Address
            </h2>
            <div className="text-[var(--color-text-secondary)]">
              <p>{order.shippingAddress.firstName} {order.shippingAddress.lastName}</p>
              <p>{order.shippingAddress.address}</p>
              <p>
                {order.shippingAddress.city}, {order.shippingAddress.state} {order.shippingAddress.zipCode}
              </p>
              <p>{order.shippingAddress.country}</p>
              <p>Phone: {order.shippingAddress.phone}</p>
            </div>
          </div>
        </div>

        {/* Sidebar */}
        <div className="lg:col-span-1 order-1 lg:order-2">
          <div className="card space-y-4 sm:space-y-6 sticky top-20 lg:top-24">
            {/* Order Status */}
            <div>
              <h3 className="font-semibold text-[var(--color-text-primary)] mb-2">
                Order Status
              </h3>
              <p className="text-lg font-bold text-[var(--color-agora-green)] capitalize">
                {order.status}
              </p>
            </div>

            {/* Order Summary */}
            <div>
              <h3 className="font-semibold text-[var(--color-text-primary)] mb-4">
                Order Summary
              </h3>
              <div className="space-y-2 text-sm">
                <div className="flex justify-between">
                  <span className="text-[var(--color-text-secondary)]">Subtotal</span>
                  <span className="text-[var(--color-text-primary)]">{formatPrice(order.subtotal)}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-[var(--color-text-secondary)]">Shipping</span>
                  <span className="text-[var(--color-text-primary)]">{formatPrice(order.shipping)}</span>
                </div>
                <div className="flex justify-between font-bold text-lg pt-2 border-t border-[var(--color-border)]">
                  <span className="text-[var(--color-text-primary)]">Total</span>
                  <span className="text-[var(--color-agora-green)]">{formatPrice(order.total)}</span>
                </div>
              </div>
            </div>

            {/* Payment Info */}
            {order.paymentMethod === 'crypto' && (
              <div>
                <h3 className="font-semibold text-[var(--color-text-primary)] mb-2">
                  Payment
                </h3>
                <p className="text-sm text-[var(--color-text-secondary)]">
                  Method: {order.paymentCurrency}
                </p>
                {order.paymentTransactionId && (
                  <p className="text-sm text-[var(--color-text-secondary)] break-all">
                    TX: {order.paymentTransactionId}
                  </p>
                )}
              </div>
            )}

            {/* Status Update */}
            <div>
              <h3 className="font-semibold text-[var(--color-text-primary)] mb-4">
                Update Status
              </h3>
              
              {order.status === 'confirmed' && (
                <button
                  onClick={() => handleStatusUpdate('processing')}
                  disabled={updating}
                  className="btn btn-primary w-full mb-2"
                >
                  {updating ? 'Updating...' : 'Mark as Processing'}
                </button>
              )}

              {order.status === 'processing' && (
                <div className="space-y-2">
                  <input
                    type="text"
                    value={trackingNumber}
                    onChange={(e) => setTrackingNumber(e.target.value)}
                    placeholder="Tracking number"
                    className="form-input w-full text-sm sm:text-base"
                  />
                  <button
                    onClick={() => handleStatusUpdate('shipped')}
                    disabled={updating || !trackingNumber}
                    className="btn btn-primary w-full"
                  >
                    {updating ? 'Updating...' : 'Mark as Shipped'}
                  </button>
                </div>
              )}

              {order.status === 'shipped' && (
                <button
                  onClick={() => handleStatusUpdate('delivered')}
                  disabled={updating}
                  className="btn btn-success w-full"
                >
                  {updating ? 'Updating...' : 'Mark as Delivered'}
                </button>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

