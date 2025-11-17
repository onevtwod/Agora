'use client';

import React, { useState, useEffect } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { useParams } from 'next/navigation';
import ProductGrid from '@/components/ProductGrid';
import Carousel from '@/components/Carousel';
import LogoLoop from '@/components/LogoLoop';
import { productsService } from '@/lib/services/products';
import { Product } from '@/types';

export default function Home() {
  const t = useTranslations('home');
  const params = useParams();
  const locale = (params?.locale as string) || 'en';
  const [featuredProducts, setFeaturedProducts] = useState<Product[]>([]);
  const [newArrivals, setNewArrivals] = useState<Product[]>([]);
  const [bestSellers, setBestsellers] = useState<Product[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    loadProducts();
  }, []);

  const loadProducts = async () => {
    setLoading(true);
    try {
      const [featured, newProducts, best] = await Promise.all([
        productsService.getFeatured(8).catch(() => []),
        productsService.getNewArrivals(8).catch(() => []),
        productsService.getBestsellers(8).catch(() => []),
      ]);
      setFeaturedProducts(featured);
      setNewArrivals(newProducts);
      setBestsellers(best);
    } catch (error) {
      // Silently handle errors - show empty state instead of breaking the page
      console.warn('Failed to load products. Using empty state:', error);
      setFeaturedProducts([]);
      setNewArrivals([]);
      setBestsellers([]);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen">
      {/* Hero Section */}
      <section className="bg-gradient-to-br from-[var(--color-agora-green)]/10 to-[var(--color-background-primary)] py-12 sm:py-16 md:py-20">
        <div className="container mx-auto px-4">
          <div className="max-w-3xl mx-auto text-center">
            <h1 className="text-3xl sm:text-4xl md:text-5xl font-bold text-[var(--color-text-primary)] mb-4 sm:mb-6">
              Welcome to Agora
            </h1>
            <p className="text-base sm:text-lg md:text-xl text-[var(--color-text-secondary)] mb-6 sm:mb-8 px-4">
              Shop with cryptocurrency. Fast, secure, decentralized e-commerce.
            </p>
            <div className="flex flex-col sm:flex-row gap-3 sm:gap-4 justify-center px-4">
              <Link href="/categories" className="inline-flex items-center justify-center px-8 py-4 text-lg font-medium text-white bg-[var(--color-agora-green)] rounded-lg hover:bg-[var(--color-agora-green-dark)] hover:shadow-md transition-all min-h-[48px] w-full sm:w-auto">
                Explore Products
              </Link>
              <Link href="/about" className="inline-flex items-center justify-center px-8 py-4 text-lg font-medium text-[var(--color-agora-green)] border-2 border-[var(--color-agora-green)] rounded-lg hover:bg-[rgba(46,204,113,0.1)] transition-all min-h-[48px] w-full sm:w-auto">
                Learn More
              </Link>
            </div>
          </div>
        </div>
      </section>

      {/* Ads Banner Carousel */}
      <section className="py-8 sm:py-12 bg-[var(--color-background-primary)]">
        <div className="container mx-auto px-4">
          <div className="flex justify-center">
            <div className="" style={{position: 'relative', maxWidth: '500px', width: '100%' }}>
              <Carousel
                baseWidth={800}
                autoplay={true}
                autoplayDelay={4000}
                pauseOnHover={true}
                loop={true}
                round={false}
                className="w-full"
                containerClassName="flex items-center justify-center"
              />
            </div>
          </div>
        </div>
      </section>

      {/* How It Works */}
      <section className="py-12 sm:py-16 bg-[var(--color-background-secondary)]">
        <div className="container mx-auto px-4">
          <h2 className="text-2xl sm:text-3xl font-bold text-center text-[var(--color-text-primary)] mb-8 sm:mb-12">
            How Crypto Payments Work
          </h2>
          <div className="flex justify-center">
            <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-6 sm:gap-8 w-full max-w-5xl">
              <div className="text-center">
                <div className="w-16 h-16 bg-[var(--color-agora-green)] rounded-full flex items-center justify-center mx-auto mb-4">
                  <span className="text-2xl">1</span>
                </div>
                <h3 className="font-semibold text-[var(--color-text-primary)] mb-2">Select Products</h3>
                <p className="text-[var(--color-text-secondary)]">
                  Browse and add items to your cart
                </p>
              </div>
              <div className="text-center">
                <div className="w-16 h-16 bg-[var(--color-agora-green)] rounded-full flex items-center justify-center mx-auto mb-4">
                  <span className="text-2xl">2</span>
                </div>
                <h3 className="font-semibold text-[var(--color-text-primary)] mb-2">Choose Crypto</h3>
                <p className="text-[var(--color-text-secondary)]">
                  Select your preferred cryptocurrency
                </p>
              </div>
              <div className="text-center">
                <div className="w-16 h-16 bg-[var(--color-agora-green)] rounded-full flex items-center justify-center mx-auto mb-4">
                  <span className="text-2xl">3</span>
                </div>
                <h3 className="font-semibold text-[var(--color-text-primary)] mb-2">Pay & Receive</h3>
                <p className="text-[var(--color-text-secondary)]">
                  Send payment and get your order
                </p>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Featured Products */}
      <section className="py-12 sm:py-16">
        <div className="container mx-auto px-4">
          <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between mb-6 sm:mb-8 gap-4">
            <h2 className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)]">
              Featured Products
            </h2>
            <Link
              href="/categories"
              className="text-[var(--color-agora-green)] hover:underline text-sm sm:text-base"
            >
              View All →
            </Link>
          </div>
          {loading ? (
            <div className="text-center py-12">
              <svg className="animate-spin h-12 w-12 border-2 border-[var(--color-agora-green)] border-t-transparent rounded-full mx-auto mb-4" fill="none" viewBox="0 0 24 24">
                <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
                <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              <p className="text-[var(--color-text-secondary)]">Loading products...</p>
            </div>
          ) : (
            <ProductGrid products={featuredProducts} columns={4} className="max-w-7xl mx-auto" />
          )}
        </div>
      </section>

      {/* New Arrivals */}
      <section className="py-12 sm:py-16 bg-[var(--color-background-secondary)]">
        <div className="container mx-auto px-4">
          <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between mb-6 sm:mb-8 gap-4">
            <h2 className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)]">
              New Arrivals
            </h2>
            <Link
              href="/categories?sort=newest"
              className="text-[var(--color-agora-green)] hover:underline text-sm sm:text-base"
            >
              View All →
            </Link>
          </div>
          {loading ? (
            <div className="text-center py-12">
              <svg className="animate-spin h-12 w-12 border-2 border-[var(--color-agora-green)] border-t-transparent rounded-full mx-auto mb-4" fill="none" viewBox="0 0 24 24">
                <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
                <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              <p className="text-[var(--color-text-secondary)]">Loading products...</p>
            </div>
          ) : (
            <ProductGrid products={newArrivals} columns={4} className="max-w-7xl mx-auto" />
          )}
        </div>
      </section>

      {/* Bestsellers */}
      <section className="py-12 sm:py-16">
        <div className="container mx-auto px-4">
          <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between mb-6 sm:mb-8 gap-4">
            <h2 className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)]">
              Bestsellers
            </h2>
            <Link
              href="/categories?sort=popular"
              className="text-[var(--color-agora-green)] hover:underline text-sm sm:text-base"
            >
              View All →
            </Link>
          </div>
          {loading ? (
            <div className="text-center py-12">
              <svg className="animate-spin h-12 w-12 border-2 border-[var(--color-agora-green)] border-t-transparent rounded-full mx-auto mb-4" fill="none" viewBox="0 0 24 24">
                <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
                <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              <p className="text-[var(--color-text-secondary)]">Loading products...</p>
            </div>
          ) : (
            <ProductGrid products={bestSellers} columns={4} className="max-w-7xl mx-auto" />
          )}
        </div>
      </section>

      {/* Trust & Security */}
      <section className="py-12 sm:py-16 bg-[var(--color-background-secondary)]">
        <div className="container mx-auto px-4">
          <div className="max-w-4xl mx-auto text-center">
            <h2 className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)] mb-4 sm:mb-6">
              Trust & Security
            </h2>
            <p className="text-base sm:text-lg text-[var(--color-text-secondary)] mb-6 sm:mb-8 px-4">
              Your transactions are secured with blockchain technology. We never store your private keys,
              and all payments are processed directly between you and the seller.
            </p>
            <div className="flex flex-wrap justify-center gap-4 sm:gap-6">
              <div className="flex items-center gap-2">
                <span className="text-2xl">🔒</span>
                <span className="text-[var(--color-text-primary)]">Secure Payments</span>
              </div>
              <div className="flex items-center gap-2">
                <span className="text-2xl">⚡</span>
                <span className="text-[var(--color-text-primary)]">Fast Transactions</span>
              </div>
              <div className="flex items-center gap-2">
                <span className="text-2xl">🌐</span>
                <span className="text-[var(--color-text-primary)]">Decentralized</span>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Supermarket Brands */}
      <section className="py-12 sm:py-16 bg-[var(--color-background-primary)]">
        <div className="container mx-auto px-4">
          <div className="text-center mb-8 sm:mb-12">
            <h2 className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)] mb-2">
              Shop from Top Supermarket Brands
            </h2>
            <p className="text-base text-[var(--color-text-secondary)]">
              Browse products from trusted retailers and brands
            </p>
          </div>
          <div style={{ height: '120px', position: 'relative', overflow: 'hidden' }}>
            <LogoLoop
              logos={[
                {
                  node: (
                    <div className="flex items-center justify-center h-full px-6">
                      <span className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)]">
                        Walmart
                      </span>
                    </div>
                  ),
                  title: 'Walmart',
                  href: `/${locale}/categories?brand=walmart`
                },
                {
                  node: (
                    <div className="flex items-center justify-center h-full px-6">
                      <span className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)]">
                        Target
                      </span>
                    </div>
                  ),
                  title: 'Target',
                  href: `/${locale}/categories?brand=target`
                },
                {
                  node: (
                    <div className="flex items-center justify-center h-full px-6">
                      <span className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)]">
                        Costco
                      </span>
                    </div>
                  ),
                  title: 'Costco',
                  href: `/${locale}/categories?brand=costco`
                },
                {
                  node: (
                    <div className="flex items-center justify-center h-full px-6">
                      <span className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)]">
                        Kroger
                      </span>
                    </div>
                  ),
                  title: 'Kroger',
                  href: `/${locale}/categories?brand=kroger`
                },
                {
                  node: (
                    <div className="flex items-center justify-center h-full px-6">
                      <span className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)]">
                        Safeway
                      </span>
                    </div>
                  ),
                  title: 'Safeway',
                  href: `/${locale}/categories?brand=safeway`
                },
                {
                  node: (
                    <div className="flex items-center justify-center h-full px-6">
                      <span className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)]">
                        Whole Foods
                      </span>
                    </div>
                  ),
                  title: 'Whole Foods',
                  href: `/${locale}/categories?brand=whole-foods`
                },
                {
                  node: (
                    <div className="flex items-center justify-center h-full px-6">
                      <span className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)]">
                        Publix
                      </span>
                    </div>
                  ),
                  title: 'Publix',
                  href: `/${locale}/categories?brand=publix`
                },
                {
                  node: (
                    <div className="flex items-center justify-center h-full px-6">
                      <span className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)]">
                        Trader Joe's
                      </span>
                    </div>
                  ),
                  title: "Trader Joe's",
                  href: `/${locale}/categories?brand=trader-joes`
                },
                {
                  node: (
                    <div className="flex items-center justify-center h-full px-6">
                      <span className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)]">
                        Aldi
                      </span>
                    </div>
                  ),
                  title: 'Aldi',
                  href: `/${locale}/categories?brand=aldi`
                },
                {
                  node: (
                    <div className="flex items-center justify-center h-full px-6">
                      <span className="text-2xl sm:text-3xl font-bold text-[var(--color-text-primary)]">
                        Sprouts
                      </span>
                    </div>
                  ),
                  title: 'Sprouts',
                  href: `/${locale}/categories?brand=sprouts`
                }
              ]}
              speed={80}
              direction="left"
              logoHeight={64}
              gap={48}
              pauseOnHover={true}
              hoverSpeed={20}
              fadeOut={true}
              fadeOutColor="var(--color-background-primary)"
              scaleOnHover={true}
              ariaLabel="Supermarket brands"
              className="py-4"
            />
          </div>
        </div>
      </section>
    </div>
  );
}
