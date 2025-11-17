'use client';

import React, { useState, useEffect } from 'react';
import Image from 'next/image';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { useParams } from 'next/navigation';
import useCart from '@/hooks/useCart';
import ProductReviews from '@/components/ProductReviews';
import { productsService } from '@/lib/services/products';
import { Product } from '@/types';

export default function ProductDetailPage() {
  const t = useTranslations('products');
  const params = useParams();
  const { addItem } = useCart();
  const [product, setProduct] = useState<Product | null>(null);
  const [loading, setLoading] = useState(true);
  const [quantity, setQuantity] = useState(1);
  const [selectedImage, setSelectedImage] = useState(0);
  const [selectedCrypto, setSelectedCrypto] = useState<'btc' | 'eth' | 'usdt'>('btc');

  useEffect(() => {
    loadProduct();
  }, [params.id]);

  const loadProduct = async () => {
    setLoading(true);
    try {
      const productData = await productsService.getProduct(params.id as string);
      setProduct(productData);
    } catch (error) {
      console.error('Failed to load product:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleAddToCart = () => {
    if (product) {
      addItem(product, quantity);
    }
  };

  const handleBuyNow = () => {
    if (product) {
      addItem(product, quantity);
      // TODO: Navigate to checkout
    }
  };

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
    }).format(price);
  };

  const formatCryptoPrice = (crypto: string, amount?: number) => {
    if (!amount) return null;
    return `${amount.toFixed(6)} ${crypto.toUpperCase()}`;
  };

  const getCryptoPrice = () => {
    if (!product?.priceCrypto) return null;
    return product.priceCrypto[selectedCrypto] || null;
  };

  if (loading) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="text-center py-12">
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-[var(--color-agora-green)] mx-auto mb-4"></div>
          <p className="text-[var(--color-text-secondary)]">Loading product...</p>
        </div>
      </div>
    );
  }

  if (!product) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="card text-center py-12">
          <p className="text-[var(--color-text-secondary)] mb-4">Product not found</p>
          <Link href="/categories" className="btn btn-primary">
            Browse Products
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div className="container mx-auto px-4 py-8">
      {/* Breadcrumb */}
      <nav className="mb-6 text-sm text-[var(--color-text-secondary)]">
        <Link href="/" className="hover:text-[var(--color-agora-green)]">Home</Link>
        {' / '}
        <Link href="/categories" className="hover:text-[var(--color-agora-green)]">Categories</Link>
        {' / '}
        <Link href={`/category/${product.category.slug}`} className="hover:text-[var(--color-agora-green)]">
          {product.category.name}
        </Link>
        {' / '}
        <span className="text-[var(--color-text-primary)]">{product.name}</span>
      </nav>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 sm:gap-8 lg:gap-12 mb-8 sm:mb-12">
        {/* Product Images */}
        <div>
          <div className="relative aspect-square w-full mb-4 rounded-lg overflow-hidden bg-[var(--color-background-primary)]">
            {product.images && product.images.length > 0 ? (
              <Image
                src={product.images[selectedImage]}
                alt={product.name}
                fill
                className="object-cover"
                sizes="(max-width: 768px) 100vw, 50vw"
              />
            ) : (
              <div className="flex items-center justify-center h-full text-[var(--color-text-secondary)]">
                No Image
              </div>
            )}
          </div>
          {product.images && product.images.length > 1 && (
            <div className="flex gap-2">
              {product.images.map((img, index) => (
                <button
                  key={index}
                  onClick={() => setSelectedImage(index)}
                  className={`relative w-20 h-20 rounded-lg overflow-hidden border-2 ${
                    selectedImage === index
                      ? 'border-[var(--color-agora-green)]'
                      : 'border-[var(--color-border)]'
                  }`}
                >
                  <Image
                    src={img}
                    alt={`${product.name} ${index + 1}`}
                    fill
                    className="object-cover"
                    sizes="80px"
                  />
                </button>
              ))}
            </div>
          )}
        </div>

        {/* Product Info */}
        <div>
          <h1 className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)] mb-4">
            {product.name}
          </h1>

          {/* Rating */}
          {product.rating && (
            <div className="flex items-center gap-2 mb-4">
              <span className="text-lg">⭐ {product.rating.toFixed(1)}</span>
              <span className="text-sm text-[var(--color-text-secondary)]">
                ({product.reviewCount} reviews)
              </span>
            </div>
          )}

          {/* Price */}
          <div className="mb-6">
            <p className="text-2xl sm:text-3xl font-bold text-[var(--color-agora-green)] mb-2">
              {formatPrice(product.price)}
            </p>
            {product.priceCrypto && (
              <div className="space-y-2">
                <p className="text-base sm:text-lg text-[var(--color-text-secondary)]">
                  Pay with cryptocurrency:
                </p>
                <div className="flex flex-wrap gap-2">
                  {product.priceCrypto.btc && (
                    <button
                      onClick={() => setSelectedCrypto('btc')}
                      className={`px-4 py-2 rounded-lg border ${
                        selectedCrypto === 'btc'
                          ? 'border-[var(--color-agora-green)] bg-[var(--color-agora-green)]/10'
                          : 'border-[var(--color-border)]'
                      }`}
                    >
                      {formatCryptoPrice('BTC', product.priceCrypto.btc)}
                    </button>
                  )}
                  {product.priceCrypto.eth && (
                    <button
                      onClick={() => setSelectedCrypto('eth')}
                      className={`px-4 py-2 rounded-lg border ${
                        selectedCrypto === 'eth'
                          ? 'border-[var(--color-agora-green)] bg-[var(--color-agora-green)]/10'
                          : 'border-[var(--color-border)]'
                      }`}
                    >
                      {formatCryptoPrice('ETH', product.priceCrypto.eth)}
                    </button>
                  )}
                  {product.priceCrypto.usdt && (
                    <button
                      onClick={() => setSelectedCrypto('usdt')}
                      className={`px-4 py-2 rounded-lg border ${
                        selectedCrypto === 'usdt'
                          ? 'border-[var(--color-agora-green)] bg-[var(--color-agora-green)]/10'
                          : 'border-[var(--color-border)]'
                      }`}
                    >
                      {formatCryptoPrice('USDT', product.priceCrypto.usdt)}
                    </button>
                  )}
                </div>
              </div>
            )}
          </div>

          {/* Stock Status */}
          <div className="mb-6">
            {product.stock > 0 ? (
              <p className="text-[var(--color-success)] font-medium">
                ✓ {t('inStock')} ({product.stock} available)
              </p>
            ) : (
              <p className="text-[var(--color-error)] font-medium">
                ✗ {t('outOfStock')}
              </p>
            )}
          </div>

          {/* Quantity Selector */}
          {product.stock > 0 && (
            <div className="mb-6">
              <label className="block text-sm font-medium text-[var(--color-text-primary)] mb-2">
                Quantity
              </label>
              <div className="flex items-center gap-4">
                <button
                  onClick={() => setQuantity(Math.max(1, quantity - 1))}
                  className="btn btn-secondary w-12"
                >
                  -
                </button>
                <input
                  type="number"
                  min="1"
                  max={product.stock}
                  value={quantity}
                  onChange={(e) => setQuantity(Math.max(1, Math.min(product.stock, parseInt(e.target.value) || 1)))}
                  className="form-input w-20 text-center"
                />
                <button
                  onClick={() => setQuantity(Math.min(product.stock, quantity + 1))}
                  className="btn btn-secondary w-12"
                >
                  +
                </button>
              </div>
            </div>
          )}

          {/* Action Buttons */}
          {product.stock > 0 && (
            <div className="flex flex-col sm:flex-row gap-3 sm:gap-4 mb-6">
              <button onClick={handleAddToCart} className="btn btn-primary flex-1">
                {t('addToCart')}
              </button>
              <button onClick={handleBuyNow} className="btn btn-secondary flex-1">
                Buy Now
              </button>
            </div>
          )}

          {/* Seller Info */}
          {product.seller && (
            <div className="border-t border-[var(--color-border)] pt-6">
              <p className="text-sm text-[var(--color-text-secondary)] mb-2">Sold by</p>
              <div className="flex items-center gap-3">
                <span className="font-medium text-[var(--color-text-primary)]">
                  {product.seller.name}
                </span>
                {product.seller.verified && (
                  <span className="badge badge-success">Verified</span>
                )}
                {product.seller.rating && (
                  <span className="text-sm text-[var(--color-text-secondary)]">
                    ⭐ {product.seller.rating.toFixed(1)}
                  </span>
                )}
              </div>
            </div>
          )}
        </div>
      </div>

      {/* Description & Specifications */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 sm:gap-8 mb-8 sm:mb-12">
        <div className="lg:col-span-2">
          <h2 className="text-xl sm:text-2xl font-bold text-[var(--color-text-primary)] mb-4">
            {t('description')}
          </h2>
          <p className="text-sm sm:text-base text-[var(--color-text-secondary)] whitespace-pre-line">
            {product.description}
          </p>
        </div>
        <div>
          <h2 className="text-xl sm:text-2xl font-bold text-[var(--color-text-primary)] mb-4">
            {t('specifications')}
          </h2>
          {product.specifications && (
            <dl className="space-y-2">
              {Object.entries(product.specifications).map(([key, value]) => (
                <div key={key} className="flex justify-between py-2 border-b border-[var(--color-border)]">
                  <dt className="text-[var(--color-text-secondary)]">{key}</dt>
                  <dd className="text-[var(--color-text-primary)] font-medium">{value}</dd>
                </div>
              ))}
            </dl>
          )}
        </div>
      </div>

      {/* Reviews Section */}
      <div className="mt-12">
        <ProductReviews productId={product.id} />
      </div>
    </div>
  );
}

