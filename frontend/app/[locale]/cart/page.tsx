'use client';

import React from 'react';
import Image from 'next/image';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { useParams } from 'next/navigation';
import useCart from '@/hooks/useCart';
import Counter from '@/components/Counter';

export default function CartPage() {
  const t = useTranslations('cart');
  const { cart, updateQuantity, removeItem, clearCart } = useCart();
  const params = useParams();
  const locale = (params?.locale as string) || 'en';

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
    }).format(price);
  };

  // Helper function to calculate places array based on max value
  const getPlaces = (maxValue: number): number[] => {
    if (maxValue < 10) return [1];
    if (maxValue < 100) return [10, 1];
    if (maxValue < 1000) return [100, 10, 1];
    if (maxValue < 10000) return [1000, 100, 10, 1];
    return [10000, 1000, 100, 10, 1];
  };

  if (cart.items.length === 0) {
    return (
      <div className="container mx-auto py-16">
        <div className="max-w-md mx-auto text-center">
          <h1 className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)] mb-4">
            {t('title')}
          </h1>
          <p className="text-[var(--color-text-secondary)] mb-8">{t('empty')}</p>
          <Link href={`/${locale}/categories`} className="inline-flex items-center justify-center px-6 py-3 text-base font-medium text-white bg-[var(--color-agora-green)] rounded-lg hover:bg-[var(--color-agora-green-dark)] hover:shadow-md transition-all min-h-[44px]">
            {t('continueShopping')}
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div className="container mx-auto py-8">
      <h1 className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)] mb-6 sm:mb-8">
        {t('title')}
      </h1>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 sm:gap-8 max-w-7xl mx-auto">
        {/* Cart Items */}
        <div className="lg:col-span-2 space-y-4 order-2 lg:order-1">
          {cart.items.map((item) => (
            <div key={item.id} className="card flex flex-col sm:flex-row gap-4">
              {/* Product Image */}
              <div className="relative w-full sm:w-32 h-32 flex-shrink-0 rounded-lg overflow-hidden bg-[var(--color-background-primary)]">
                {item.product.images && item.product.images.length > 0 ? (
                  <Image
                    src={item.product.images[0]}
                    alt={item.product.name}
                    fill
                    className="object-cover"
                    sizes="128px"
                  />
                ) : (
                  <div className="flex items-center justify-center h-full text-[var(--color-text-secondary)]">
                    No Image
                  </div>
                )}
              </div>

              {/* Product Info */}
              <div className="flex-1">
                <h3 className="font-semibold text-[var(--color-text-primary)] mb-2">
                  {item.product.name}
                </h3>
                <p className="text-[var(--color-text-secondary)] text-sm mb-4">
                  {item.product.shortDescription || item.product.description}
                </p>
                <p className="text-lg font-bold text-[var(--color-agora-green)] mb-4">
                  {formatPrice(item.price)}
                </p>

                {/* Quantity Controls */}
                <div className="flex flex-col sm:flex-row items-start sm:items-center gap-3 sm:gap-4">
                  <div className="flex items-center gap-2 w-full sm:w-auto">
                    <label className="text-sm text-[var(--color-text-secondary)] whitespace-nowrap">
                      {t('quantity')}:
                    </label>
                    <div className="flex items-center gap-2">
                      <button
                        onClick={() => updateQuantity(item.id, Math.max(1, item.quantity - 1))}
                        disabled={item.quantity <= 1}
                        className="btn btn-secondary w-10 h-10 p-0 flex items-center justify-center disabled:opacity-50 disabled:cursor-not-allowed"
                        aria-label="Decrease quantity"
                      >
                        -
                      </button>
                      <div className="flex items-center justify-center min-w-[60px] bg-[var(--color-background-secondary)] rounded border border-[var(--color-border)]">
                        <Counter
                          value={item.quantity}
                          places={getPlaces(item.product.stock || 999)}
                          fontSize={24}
                          padding={4}
                          gap={2}
                          textColor="var(--color-text-primary)"
                          fontWeight={600}
                          borderRadius={4}
                          horizontalPadding={8}
                          gradientHeight={8}
                          gradientFrom="var(--color-background-secondary)"
                          gradientTo="transparent"
                        />
                      </div>
                      <button
                        onClick={() => updateQuantity(item.id, Math.min(item.product.stock || 999, item.quantity + 1))}
                        disabled={item.quantity >= (item.product.stock || 999)}
                        className="btn btn-secondary w-10 h-10 p-0 flex items-center justify-center disabled:opacity-50 disabled:cursor-not-allowed"
                        aria-label="Increase quantity"
                      >
                        +
                      </button>
                    </div>
                  </div>
                  <button
                    onClick={() => removeItem(item.id)}
                    className="text-sm text-[var(--color-error)] hover:underline sm:ml-auto w-full sm:w-auto text-left sm:text-right"
                  >
                    {t('remove')}
                  </button>
                </div>
              </div>
            </div>
          ))}

          <div className="flex justify-end">
            <button
              onClick={clearCart}
              className="text-sm text-[var(--color-error)] hover:underline"
            >
              Clear Cart
            </button>
          </div>
        </div>

        {/* Order Summary */}
        <div className="lg:col-span-1 order-1 lg:order-2">
          <div className="card sticky top-20 lg:top-24">
            <h2 className="text-xl font-bold text-[var(--color-text-primary)] mb-6">
              Order Summary
            </h2>

            <div className="space-y-4 mb-6">
              <div className="flex justify-between text-[var(--color-text-secondary)]">
                <span>{t('subtotal')}</span>
                <span>{formatPrice(cart.subtotal)}</span>
              </div>
              <div className="flex justify-between text-[var(--color-text-secondary)]">
                <span>Shipping</span>
                <span>{formatPrice(cart.shipping)}</span>
              </div>
              <div className="border-t border-[var(--color-border)] pt-4">
                <div className="flex justify-between text-lg font-bold text-[var(--color-text-primary)]">
                  <span>{t('total')}</span>
                  <span className="text-[var(--color-agora-green)]">
                    {formatPrice(cart.total)}
                  </span>
                </div>
              </div>
            </div>

            <Link href={`/${locale}/checkout`} className="btn btn-primary w-full mb-3 sm:mb-4">
              {t('checkout')}
            </Link>
            <Link href={`/${locale}/categories`} className="btn btn-secondary w-full">
              {t('continueShopping')}
            </Link>
          </div>
        </div>
      </div>
    </div>
  );
}

