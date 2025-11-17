'use client';

import React from 'react';
import Image from 'next/image';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { Product } from '@/types';
import useCart from '@/hooks/useCart';

interface ProductCardProps {
  product: Product;
  showAddToCart?: boolean;
  className?: string;
}

export default function ProductCard({ 
  product, 
  showAddToCart = true,
  className = '' 
}: ProductCardProps) {
  const t = useTranslations('products');
  const { addItem } = useCart();

  const handleAddToCart = (e: React.MouseEvent) => {
    e.preventDefault();
    e.stopPropagation();
    addItem(product, 1);
  };

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
    }).format(price);
  };

  const formatCryptoPrice = (crypto: string, amount?: number) => {
    if (!amount) return null;
    return `${amount.toFixed(6)} ${crypto}`;
  };

  return (
    <div className={`card group w-full ${className}`}>
      <Link href={`/product/${product.id}`} className="block">
        <div className="relative aspect-square w-full overflow-hidden rounded-lg bg-[var(--color-background-primary)] mb-4">
          {product.images && product.images.length > 0 ? (
            <Image
              src={product.images[0]}
              alt={product.name}
              fill
              className="object-cover transition-transform duration-300 group-hover:scale-105"
              sizes="(max-width: 768px) 100vw, (max-width: 1200px) 50vw, 33vw"
            />
          ) : (
            <div className="flex items-center justify-center h-full text-[var(--color-text-secondary)]">
              No Image
            </div>
          )}
          {product.stock === 0 && (
            <div className="absolute top-2 right-2">
              <span className="badge badge-error">{t('outOfStock')}</span>
            </div>
          )}
        </div>

        <div className="space-y-2">
          <div className="flex items-start justify-between gap-2">
            <h3 className="font-semibold text-[var(--color-text-primary)] line-clamp-2 group-hover:text-[var(--color-agora-green)] transition-colors">
              {product.name}
            </h3>
            {product.rating && (
              <div className="flex items-center gap-1 flex-shrink-0">
                {[1, 2, 3, 4, 5].map((star) => (
                  <svg
                    key={star}
                    className={`w-4 h-4 ${
                      star <= Math.round(product.rating)
                        ? 'text-[var(--color-warning)] fill-current'
                        : 'text-[var(--color-border)]'
                    }`}
                    fill={star <= Math.round(product.rating) ? 'currentColor' : 'none'}
                    viewBox="0 0 24 24"
                  >
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M11.049 2.927c.3-.921 1.603-.921 1.902 0l1.519 4.674a1 1 0 00.95.69h4.915c.969 0 1.371 1.24.588 1.81l-3.976 2.888a1 1 0 00-.363 1.118l1.518 4.674c.3.922-.755 1.688-1.538 1.118l-3.976-2.888a1 1 0 00-1.176 0l-3.976 2.888c-.783.57-1.838-.197-1.538-1.118l1.518-4.674a1 1 0 00-.363-1.118l-3.976-2.888c-.784-.57-.38-1.81.588-1.81h4.914a1 1 0 00.951-.69l1.519-4.674z" />
                  </svg>
                ))}
                <span className="text-sm text-[var(--color-text-secondary)] ml-1">
                  {product.rating.toFixed(1)}
                </span>
              </div>
            )}
          </div>

          <div className="flex flex-col gap-1">
            <div className="flex items-center gap-2">
              <span className="text-xl font-bold text-[var(--color-text-primary)]">
                {formatPrice(product.price)}
              </span>
            </div>
            {product.priceCrypto?.btc && (
              <span className="text-sm text-[var(--color-text-secondary)]">
                ≈ {formatCryptoPrice('BTC', product.priceCrypto.btc)}
              </span>
            )}
          </div>

          {product.seller && (
            <p className="text-sm text-[var(--color-text-secondary)]">
              {t('seller')}: {product.seller.name}
            </p>
          )}

          {showAddToCart && (
            <button
              onClick={handleAddToCart}
              disabled={product.stock === 0}
              className="w-full mt-4 px-6 py-3 text-base font-medium text-white bg-[var(--color-agora-green)] rounded-lg hover:bg-[var(--color-agora-green-dark)] hover:shadow-md transition-all disabled:opacity-50 disabled:cursor-not-allowed disabled:bg-[var(--color-border)] disabled:text-[var(--color-text-secondary)] min-h-[44px]"
            >
              {product.stock === 0 ? t('outOfStock') : t('addToCart')}
            </button>
          )}
        </div>
      </Link>
    </div>
  );
}

