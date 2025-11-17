'use client';

import React, { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useRouter } from 'next/navigation';
import useCart from '@/hooks/useCart';
import useAuth from '@/hooks/useAuth';
import useToast from '@/hooks/useToast';
import ProtectedRoute from '@/components/ProtectedRoute';
import PaymentGateway from '@/components/PaymentGateway';
import { ordersService } from '@/lib/services/orders';
import { ShippingAddress, Cryptocurrency } from '@/types';

export default function CheckoutPage() {
  return (
    <ProtectedRoute>
      <CheckoutContent />
    </ProtectedRoute>
  );
}

function CheckoutContent() {
  const t = useTranslations('checkout');
  const router = useRouter();
  const { cart } = useCart();
  const { user } = useAuth();
  const { showError } = useToast();
  const [step, setStep] = useState(1);
  const [shippingAddress, setShippingAddress] = useState<ShippingAddress>({
    firstName: '',
    lastName: '',
    address: '',
    city: '',
    state: '',
    zipCode: '',
    country: '',
    phone: '',
  });
  const [selectedCrypto, setSelectedCrypto] = useState<Cryptocurrency>('BTC');
  const [loading, setLoading] = useState(false);
  const [orderId, setOrderId] = useState<string | null>(null);

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
    }).format(price);
  };

  const handleShippingSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setStep(2);
  };

  const handlePaymentSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    
    try {
      const orderData = await ordersService.createOrder({
        items: cart.items.map(item => ({
          productId: item.product.id,
          quantity: item.quantity,
        })),
        shippingAddress,
        paymentMethod: 'crypto',
        paymentCurrency: selectedCrypto,
      });
      
      setOrderId(orderData.order.id);
      setStep(3);
    } catch (error) {
      showError('Failed to create order. Please try again.');
    } finally {
      setLoading(false);
    }
  };

  const handlePaymentVerified = () => {
    router.push(`/order-confirmation/${orderId}`);
  };

  if (cart.items.length === 0) {
    return (
      <div className="container mx-auto px-4 py-16">
        <div className="max-w-md mx-auto text-center">
          <h1 className="text-3xl font-bold text-[var(--color-text-primary)] mb-4">
            {t('title')}
          </h1>
          <p className="text-[var(--color-text-secondary)] mb-8">
            Your cart is empty
          </p>
          <button onClick={() => router.push('/categories')} className="btn btn-primary">
            Continue Shopping
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="container mx-auto px-4 py-8">
      <h1 className="text-3xl font-bold text-[var(--color-text-primary)] mb-8">
        {t('title')}
      </h1>

      {/* Progress Steps */}
      <div className="flex items-center justify-center mb-8 sm:mb-12 overflow-x-auto pb-4">
        <div className="flex items-center gap-2 sm:gap-4 min-w-max">
          <div className={`flex items-center gap-1 sm:gap-2 ${step >= 1 ? 'text-[var(--color-agora-green)]' : 'text-[var(--color-text-secondary)]'}`}>
            <div className={`w-8 h-8 sm:w-10 sm:h-10 rounded-full flex items-center justify-center text-sm sm:text-base flex-shrink-0 ${
              step >= 1 ? 'bg-[var(--color-agora-green)] text-white' : 'bg-[var(--color-background-primary)]'
            }`}>
              {step > 1 ? '✓' : '1'}
            </div>
            <span className="hidden sm:inline text-sm">Shipping</span>
          </div>
          <div className={`w-8 sm:w-16 h-1 ${step >= 2 ? 'bg-[var(--color-agora-green)]' : 'bg-[var(--color-border)]'}`} />
          <div className={`flex items-center gap-1 sm:gap-2 ${step >= 2 ? 'text-[var(--color-agora-green)]' : 'text-[var(--color-text-secondary)]'}`}>
            <div className={`w-8 h-8 sm:w-10 sm:h-10 rounded-full flex items-center justify-center text-sm sm:text-base flex-shrink-0 ${
              step >= 2 ? 'bg-[var(--color-agora-green)] text-white' : 'bg-[var(--color-background-primary)]'
            }`}>
              {step > 2 ? '✓' : '2'}
            </div>
            <span className="hidden sm:inline text-sm">Payment</span>
          </div>
          <div className={`w-8 sm:w-16 h-1 ${step >= 3 ? 'bg-[var(--color-agora-green)]' : 'bg-[var(--color-border)]'}`} />
          <div className={`flex items-center gap-1 sm:gap-2 ${step >= 3 ? 'text-[var(--color-agora-green)]' : 'text-[var(--color-text-secondary)]'}`}>
            <div className={`w-8 h-8 sm:w-10 sm:h-10 rounded-full flex items-center justify-center text-sm sm:text-base flex-shrink-0 ${
              step >= 3 ? 'bg-[var(--color-agora-green)] text-white' : 'bg-[var(--color-background-primary)]'
            }`}>
              3
            </div>
            <span className="hidden sm:inline text-sm">Confirm</span>
          </div>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 sm:gap-8">
        {/* Main Content */}
        <div className="lg:col-span-2 order-2 lg:order-1">
          {step === 1 && (
            <form onSubmit={handleShippingSubmit} className="card">
              <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-6">
                {t('shippingAddress')}
              </h2>
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 sm:gap-4">
                <div className="form-group">
                  <label className="form-label">{t('firstName')}</label>
                  <input
                    type="text"
                    required
                    value={shippingAddress.firstName}
                    onChange={(e) => setShippingAddress({ ...shippingAddress, firstName: e.target.value })}
                    className="form-input"
                  />
                </div>
                <div className="form-group">
                  <label className="form-label">{t('lastName')}</label>
                  <input
                    type="text"
                    required
                    value={shippingAddress.lastName}
                    onChange={(e) => setShippingAddress({ ...shippingAddress, lastName: e.target.value })}
                    className="form-input"
                  />
                </div>
                <div className="form-group sm:col-span-2">
                  <label className="form-label">{t('address')}</label>
                  <input
                    type="text"
                    required
                    value={shippingAddress.address}
                    onChange={(e) => setShippingAddress({ ...shippingAddress, address: e.target.value })}
                    className="form-input"
                  />
                </div>
                <div className="form-group">
                  <label className="form-label">{t('city')}</label>
                  <input
                    type="text"
                    required
                    value={shippingAddress.city}
                    onChange={(e) => setShippingAddress({ ...shippingAddress, city: e.target.value })}
                    className="form-input"
                  />
                </div>
                <div className="form-group">
                  <label className="form-label">{t('state')}</label>
                  <input
                    type="text"
                    required
                    value={shippingAddress.state}
                    onChange={(e) => setShippingAddress({ ...shippingAddress, state: e.target.value })}
                    className="form-input"
                  />
                </div>
                <div className="form-group">
                  <label className="form-label">{t('zipCode')}</label>
                  <input
                    type="text"
                    required
                    value={shippingAddress.zipCode}
                    onChange={(e) => setShippingAddress({ ...shippingAddress, zipCode: e.target.value })}
                    className="form-input"
                  />
                </div>
                <div className="form-group">
                  <label className="form-label">{t('country')}</label>
                  <input
                    type="text"
                    required
                    value={shippingAddress.country}
                    onChange={(e) => setShippingAddress({ ...shippingAddress, country: e.target.value })}
                    className="form-input"
                  />
                </div>
                <div className="form-group">
                  <label className="form-label">{t('phone')}</label>
                  <input
                    type="tel"
                    required
                    value={shippingAddress.phone}
                    onChange={(e) => setShippingAddress({ ...shippingAddress, phone: e.target.value })}
                    className="form-input"
                  />
                </div>
              </div>
              <button type="submit" className="btn btn-primary mt-6">
                Continue to Payment
              </button>
            </form>
          )}

          {step === 2 && (
            <form onSubmit={handlePaymentSubmit} className="card">
              <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-6">
                {t('paymentMethod')}
              </h2>
              
              <div className="mb-6">
                <label className="form-label">Select Cryptocurrency</label>
                <div className="grid grid-cols-3 gap-4">
                  {(['BTC', 'ETH', 'USDT'] as Cryptocurrency[]).map((crypto) => (
                    <button
                      key={crypto}
                      type="button"
                      onClick={() => setSelectedCrypto(crypto)}
                      className={`p-4 rounded-lg border-2 ${
                        selectedCrypto === crypto
                          ? 'border-[var(--color-agora-green)] bg-[var(--color-agora-green)]/10'
                          : 'border-[var(--color-border)]'
                      }`}
                    >
                      <div className="font-semibold text-[var(--color-text-primary)]">{crypto}</div>
                    </button>
                  ))}
                </div>
              </div>

              <div className="border-t border-[var(--color-border)] pt-6">
                <h3 className="font-semibold text-[var(--color-text-primary)] mb-4">
                  Order Summary
                </h3>
                <div className="space-y-2 text-sm">
                  <div className="flex justify-between">
                    <span className="text-[var(--color-text-secondary)]">Subtotal</span>
                    <span className="text-[var(--color-text-primary)]">{formatPrice(cart.subtotal)}</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-[var(--color-text-secondary)]">Shipping</span>
                    <span className="text-[var(--color-text-primary)]">{formatPrice(cart.shipping)}</span>
                  </div>
                  <div className="flex justify-between font-bold text-lg pt-2 border-t border-[var(--color-border)]">
                    <span className="text-[var(--color-text-primary)]">Total</span>
                    <span className="text-[var(--color-agora-green)]">{formatPrice(cart.total)}</span>
                  </div>
                </div>
              </div>

              <div className="flex flex-col sm:flex-row gap-3 sm:gap-4 mt-6">
                <button
                  type="button"
                  onClick={() => setStep(1)}
                  className="btn btn-secondary flex-1"
                >
                  Back
                </button>
                <button type="submit" className="btn btn-primary flex-1" disabled={loading}>
                  {loading ? 'Processing...' : t('placeOrder')}
                </button>
              </div>
            </form>
          )}

          {step === 3 && orderId && (
            <PaymentGateway
              orderId={orderId}
              amount={cart.total}
              currency={selectedCrypto}
              onPaymentVerified={handlePaymentVerified}
            />
          )}
        </div>

        {/* Order Summary Sidebar */}
        <div className="lg:col-span-1 order-1 lg:order-2">
          <div className="card sticky top-20 lg:top-24">
            <h3 className="text-xl font-bold text-[var(--color-text-primary)] mb-4">
              {t('orderSummary')}
            </h3>
            <div className="space-y-4">
              {cart.items.map((item) => (
                <div key={item.id} className="flex gap-3">
                  <div className="w-16 h-16 bg-[var(--color-background-primary)] rounded flex-shrink-0" />
                  <div className="flex-1">
                    <p className="text-sm font-medium text-[var(--color-text-primary)]">
                      {item.product.name}
                    </p>
                    <p className="text-xs text-[var(--color-text-secondary)]">
                      Qty: {item.quantity}
                    </p>
                    <p className="text-sm text-[var(--color-agora-green)]">
                      {formatPrice(item.price * item.quantity)}
                    </p>
                  </div>
                </div>
              ))}
              <div className="border-t border-[var(--color-border)] pt-4">
                <div className="flex justify-between text-sm mb-2">
                  <span className="text-[var(--color-text-secondary)]">Subtotal</span>
                  <span className="text-[var(--color-text-primary)]">{formatPrice(cart.subtotal)}</span>
                </div>
                <div className="flex justify-between text-sm mb-2">
                  <span className="text-[var(--color-text-secondary)]">Shipping</span>
                  <span className="text-[var(--color-text-primary)]">{formatPrice(cart.shipping)}</span>
                </div>
                <div className="flex justify-between font-bold text-lg pt-2 border-t border-[var(--color-border)]">
                  <span className="text-[var(--color-text-primary)]">Total</span>
                  <span className="text-[var(--color-agora-green)]">{formatPrice(cart.total)}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

