'use client';

import React, { useState, useEffect } from 'react';
import { useTranslations } from 'next-intl';
import ProductGrid from '@/components/ProductGrid';
import ProductFilters from '@/components/ProductFilters';
import Pagination from '@/components/Pagination';
import { productsService } from '@/lib/services/products';
import { Product, ProductFilters as ProductFiltersType, SortOption, Pagination as PaginationType, Category } from '@/types';

export default function CategoriesPage() {
  const t = useTranslations('products');
  const [filters, setFilters] = useState<ProductFiltersType>({});
  const [sort, setSort] = useState<SortOption>('newest');
  const [page, setPage] = useState(1);
  const [products, setProducts] = useState<Product[]>([]);
  const [pagination, setPagination] = useState<PaginationType>({
    page: 1,
    limit: 12,
    total: 0,
    totalPages: 0,
  });
  const [categories, setCategories] = useState<Category[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    loadCategories();
  }, []);

  useEffect(() => {
    loadProducts();
  }, [filters, sort, page]);

  const loadCategories = async () => {
    try {
      const cats = await productsService.getCategories();
      setCategories(cats);
    } catch (error) {
      console.error('Failed to load categories:', error);
    }
  };

  const loadProducts = async () => {
    setLoading(true);
    try {
      const response = await productsService.getProducts({
        page,
        limit: 12,
        ...filters,
        sort,
      });
      setProducts(response.data);
      setPagination(response.pagination);
    } catch (error) {
      console.error('Failed to load products:', error);
      setProducts([]);
    } finally {
      setLoading(false);
    }
  };

  const handlePageChange = (newPage: number) => {
    setPage(newPage);
  };

  return (
    <div className="container mx-auto px-4 py-8">
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-[var(--color-text-primary)] mb-2">
          All Products
        </h1>
        <p className="text-[var(--color-text-secondary)]">
          Browse our complete catalog
        </p>
      </div>

      <div className="flex flex-col lg:flex-row gap-6 sm:gap-8">
        {/* Filters Sidebar */}
        <aside className="lg:w-64 flex-shrink-0 order-2 lg:order-1">
          <ProductFilters
            categories={categories}
            filters={filters}
            onFiltersChange={setFilters}
          />
        </aside>

        {/* Products Grid */}
        <div className="flex-1 order-1 lg:order-2">
          {/* Sort and View Options */}
          <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3 sm:gap-4 mb-6">
            <p className="text-xs sm:text-sm text-[var(--color-text-secondary)]">
              {loading ? 'Loading...' : `Showing ${products.length} of ${pagination.total} products`}
            </p>
            <select
              value={sort}
              onChange={(e) => setSort(e.target.value as SortOption)}
              className="form-select w-full sm:w-48"
            >
              <option value="newest">Newest First</option>
              <option value="oldest">Oldest First</option>
              <option value="price-asc">Price: Low to High</option>
              <option value="price-desc">Price: High to Low</option>
              <option value="name-asc">Name: A to Z</option>
              <option value="name-desc">Name: Z to A</option>
              <option value="rating-desc">Highest Rated</option>
              <option value="popular">Most Popular</option>
            </select>
          </div>

          {/* Products */}
          {loading ? (
            <div className="text-center py-12">
              <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-[var(--color-agora-green)] mx-auto mb-4"></div>
              <p className="text-[var(--color-text-secondary)]">Loading products...</p>
            </div>
          ) : (
            <ProductGrid products={products} columns={3} />
          )}

          {/* Pagination */}
          {pagination.totalPages > 1 && (
            <div className="mt-8">
              <Pagination
                pagination={pagination}
                onPageChange={handlePageChange}
              />
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

