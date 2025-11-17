'use client';

import React, { useState } from 'react';
import { useTranslations } from 'next-intl';
import { ProductFilters as ProductFiltersType, Category } from '@/types';

interface ProductFiltersProps {
  categories?: Category[];
  filters: ProductFiltersType;
  onFiltersChange: (filters: ProductFiltersType) => void;
  className?: string;
}

export default function ProductFilters({
  categories = [],
  filters,
  onFiltersChange,
  className = '',
}: ProductFiltersProps) {
  const t = useTranslations('common');
  const [isOpen, setIsOpen] = useState(false);

  const updateFilter = (key: keyof ProductFiltersType, value: any) => {
    onFiltersChange({ ...filters, [key]: value });
  };

  const clearFilters = () => {
    onFiltersChange({});
  };

  return (
    <div className={className}>
      {/* Mobile: Collapsible */}
      <div className="lg:hidden">
        <button
          onClick={() => setIsOpen(!isOpen)}
          className="btn btn-secondary w-full flex items-center justify-between"
        >
          <span>{t('filter')}</span>
          <svg
            className={`w-5 h-5 transition-transform ${isOpen ? 'rotate-180' : ''}`}
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" />
          </svg>
        </button>
        {isOpen && (
          <div className="mt-4 p-4 border border-[var(--color-border)] rounded-lg bg-[var(--color-background-secondary)]">
            <FilterContent
              categories={categories}
              filters={filters}
              updateFilter={updateFilter}
              clearFilters={clearFilters}
            />
          </div>
        )}
      </div>

      {/* Desktop: Always visible */}
      <div className="hidden lg:block">
        <div className="p-4 border border-[var(--color-border)] rounded-lg bg-[var(--color-background-secondary)]">
          <FilterContent
            categories={categories}
            filters={filters}
            updateFilter={updateFilter}
            clearFilters={clearFilters}
          />
        </div>
      </div>
    </div>
  );
}

function FilterContent({
  categories,
  filters,
  updateFilter,
  clearFilters,
}: {
  categories: Category[];
  filters: ProductFiltersType;
  updateFilter: (key: keyof ProductFiltersType, value: any) => void;
  clearFilters: () => void;
}) {
  const t = useTranslations('products');

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h3 className="font-semibold text-[var(--color-text-primary)]">{t('filter')}</h3>
        <button
          onClick={clearFilters}
          className="text-sm text-[var(--color-agora-green)] hover:underline"
        >
          Clear
        </button>
      </div>

      {/* Category Filter */}
      {categories.length > 0 && (
        <div>
          <label className="block text-sm font-medium text-[var(--color-text-primary)] mb-2">
            Category
          </label>
          <select
            value={filters.category || ''}
            onChange={(e) => updateFilter('category', e.target.value || undefined)}
            className="form-select w-full"
          >
            <option value="">All Categories</option>
            {categories.map((cat) => (
              <option key={cat.id} value={cat.id}>
                {cat.name}
              </option>
            ))}
          </select>
        </div>
      )}

      {/* Price Range */}
      <div>
        <label className="block text-sm font-medium text-[var(--color-text-primary)] mb-2">
          Price Range
        </label>
        <div className="flex gap-2">
          <input
            type="number"
            placeholder="Min"
            value={filters.minPrice || ''}
            onChange={(e) => updateFilter('minPrice', e.target.value ? Number(e.target.value) : undefined)}
            className="form-input flex-1"
          />
          <input
            type="number"
            placeholder="Max"
            value={filters.maxPrice || ''}
            onChange={(e) => updateFilter('maxPrice', e.target.value ? Number(e.target.value) : undefined)}
            className="form-input flex-1"
          />
        </div>
      </div>

      {/* In Stock Filter */}
      <div>
        <label className="flex items-center gap-2 cursor-pointer">
          <input
            type="checkbox"
            checked={filters.inStock === true}
            onChange={(e) => updateFilter('inStock', e.target.checked ? true : undefined)}
            className="w-4 h-4 text-[var(--color-agora-green)] border-[var(--color-border)] rounded focus:ring-[var(--color-agora-green)]"
          />
          <span className="text-sm text-[var(--color-text-primary)]">{t('inStock')} only</span>
        </label>
      </div>

      {/* Rating Filter */}
      <div>
        <label className="block text-sm font-medium text-[var(--color-text-primary)] mb-2">
          Minimum Rating
        </label>
        <select
          value={filters.rating || ''}
          onChange={(e) => updateFilter('rating', e.target.value ? Number(e.target.value) : undefined)}
          className="form-select w-full"
        >
          <option value="">Any Rating</option>
          <option value="4">4+ Stars</option>
          <option value="3">3+ Stars</option>
          <option value="2">2+ Stars</option>
          <option value="1">1+ Stars</option>
        </select>
      </div>
    </div>
  );
}

