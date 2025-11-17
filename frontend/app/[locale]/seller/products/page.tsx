'use client';

import React from 'react';
import Link from 'next/link';
import ProtectedRoute from '@/components/ProtectedRoute';
import { SellerProduct } from '@/types';

// Mock data
const mockProducts: SellerProduct[] = [];

export default function SellerProductsPage() {
  return (
    <ProtectedRoute requiredRole="seller">
      <SellerProductsContent />
    </ProtectedRoute>
  );
}

function SellerProductsContent() {
  const products = mockProducts;

  return (
    <div className="container mx-auto px-4 py-8">
      <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 mb-6 sm:mb-8">
        <h1 className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)]">
          Manage Products
        </h1>
        <Link href="/seller/products/add" className="btn btn-primary w-full sm:w-auto">
          Add New Product
        </Link>
      </div>

      {products.length === 0 ? (
        <div className="card text-center py-12">
          <p className="text-[var(--color-text-secondary)] mb-4">
            You haven't listed any products yet.
          </p>
          <Link href="/seller/products/add" className="btn btn-primary">
            Add Your First Product
          </Link>
        </div>
      ) : (
        <div className="space-y-4">
          {products.map((product) => (
            <div key={product.id} className="card flex items-center justify-between">
              <div className="flex items-center gap-4">
                <div className="w-20 h-20 bg-[var(--color-background-primary)] rounded flex-shrink-0" />
                <div>
                  <h3 className="font-semibold text-[var(--color-text-primary)]">
                    {product.name}
                  </h3>
                  <p className="text-sm text-[var(--color-text-secondary)]">
                    Stock: {product.stock} | Views: {product.views || 0} | Sales: {product.sales || 0}
                  </p>
                </div>
              </div>
              <div className="flex gap-2">
                <Link href={`/seller/products/${product.id}/edit`} className="btn btn-secondary btn-sm">
                  Edit
                </Link>
                <button className="btn btn-danger btn-sm">Delete</button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

