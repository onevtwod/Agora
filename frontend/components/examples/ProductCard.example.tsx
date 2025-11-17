/**
 * Example Component: ProductCard
 *
 * This is an example of how to use translations in a product card component.
 * This file serves as a reference for implementing i18n in your components.
 */

'use client';

import { useTranslations } from 'next-intl';
import Image from 'next/image';

interface Product {
  id: string;
  name: string;
  price: number;
  image: string;
  inStock: boolean;
  description: string;
}

interface ProductCardProps {
  product: Product;
}

export default function ProductCard({ product }: ProductCardProps) {
  const t = useTranslations('products');
  const tCommon = useTranslations('common');

  const handleAddToCart = () => {
    // Add to cart logic here
    console.log('Adding to cart:', product.id);
  };

  return (
    <div className="rounded-lg border border-gray-200 bg-white p-4 shadow-sm transition-shadow hover:shadow-md dark:border-gray-700 dark:bg-gray-800">
      {/* Product Image */}
      <div className="relative aspect-square overflow-hidden rounded-lg bg-gray-100 dark:bg-gray-700">
        <Image
          src={product.image}
          alt={product.name}
          fill
          className="object-cover"
        />
        {!product.inStock && (
          <div className="absolute inset-0 flex items-center justify-center bg-black bg-opacity-50">
            <span className="rounded-full bg-red-500 px-3 py-1 text-sm font-semibold text-white">
              {t('outOfStock')}
            </span>
          </div>
        )}
      </div>

      {/* Product Info */}
      <div className="mt-4">
        <h3 className="text-lg font-semibold text-gray-900 dark:text-white">
          {product.name}
        </h3>
        <p className="mt-1 text-sm text-gray-600 dark:text-gray-400">
          {product.description}
        </p>

        {/* Price */}
        <div className="mt-3 flex items-center justify-between">
          <div>
            <span className="text-xs text-gray-500 dark:text-gray-400">
              {t('price')}
            </span>
            <p className="text-xl font-bold text-gray-900 dark:text-white">
              ${product.price.toFixed(2)}
            </p>
          </div>

          {/* Stock Status */}
          <span
            className={`rounded-full px-2 py-1 text-xs font-medium ${
              product.inStock
                ? 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200'
                : 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200'
            }`}
          >
            {product.inStock ? t('inStock') : t('outOfStock')}
          </span>
        </div>

        {/* Action Buttons */}
        <div className="mt-4 flex gap-2">
          <button
            onClick={handleAddToCart}
            disabled={!product.inStock}
            className="flex-1 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-blue-700 disabled:cursor-not-allowed disabled:bg-gray-400"
          >
            {t('addToCart')}
          </button>
          <button
            className="rounded-lg border border-gray-300 px-4 py-2 text-sm font-medium text-gray-700 transition-colors hover:bg-gray-50 dark:border-gray-600 dark:text-gray-300 dark:hover:bg-gray-700"
          >
            {t('viewDetails')}
          </button>
        </div>
      </div>
    </div>
  );
}

/**
 * Usage Example:
 *
 * import ProductCard from '@/components/examples/ProductCard.example';
 *
 * export default function ProductsPage() {
 *   const product = {
 *     id: '1',
 *     name: 'Example Product',
 *     price: 29.99,
 *     image: '/product-image.jpg',
 *     inStock: true,
 *     description: 'This is a great product!'
 *   };
 *
 *   return <ProductCard product={product} />;
 * }
 *
 * Note: This component uses translations from the 'products' namespace.
 * Make sure all required keys exist in your translation files.
 */
