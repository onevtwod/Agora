'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import Image from 'next/image';
import { useTranslations } from 'next-intl';
import { usePathname, useParams } from 'next/navigation';
import useAuth from '@/hooks/useAuth';
import useCart from '@/hooks/useCart';
import useTheme from '@/hooks/useTheme';
import AuthLinks from './AuthLinks';
import UserMenu from './UserMenu';
import SearchBar from './SearchBar';
import { ThemeSwitcherCompact } from './ThemeSwitcher';
import LanguageSwitcher from './LanguageSwitcher';

export default function Header() {
  const t = useTranslations('navigation');
  const { user } = useAuth();
  const { getItemCount } = useCart();
  const { resolvedTheme } = useTheme();
  const pathname = usePathname();
  const params = useParams();
  const locale = (params?.locale as string) || 'en';
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

  const cartItemCount = getItemCount();
  
  // Use grayscale logo for light mode, regular logo for dark mode
  const logoSrc = resolvedTheme === 'dark' 
    ? '/agora-high-resolution-logo-transparent.png'
    : '/agora-high-resolution-logo-grayscale-transparent.png';

  const isActive = (path: string) => {
    return pathname?.includes(path);
  };

  return (
    <header className="sticky top-0 z-50 w-full border-b border-[var(--color-border)] bg-[var(--color-background-secondary)] backdrop-blur-sm">
      <div className="container mx-auto px-3 sm:px-4">
        <div className="flex h-14 sm:h-16 items-center justify-between gap-2 sm:gap-4">
          {/* Logo */}
          <Link href={`/${locale}`} className="flex items-center gap-2 flex-shrink-0">
            <Image
              src={logoSrc}
              alt="Agora"
              width={120}
              height={40}
              className="h-6 sm:h-8 w-auto"
              priority
            />
          </Link>

          {/* Desktop Navigation */}
          <nav className="hidden md:flex items-center gap-6">
            <Link
              href={`/${locale}/categories`}
              className={`text-sm font-medium transition-colors ${
                isActive('/categories')
                  ? 'text-[var(--color-agora-green)]'
                  : 'text-[var(--color-text-primary)] hover:text-[var(--color-agora-green)]'
              }`}
            >
              {t('categories')}
            </Link>
            {user && (
              <>
                <Link
                  href={`/${locale}/account/dashboard`}
                  className={`text-sm font-medium transition-colors ${
                    isActive('/account')
                      ? 'text-[var(--color-agora-green)]'
                      : 'text-[var(--color-text-primary)] hover:text-[var(--color-agora-green)]'
                  }`}
                >
                  {t('account')}
                </Link>
                {user.role === 'seller' && (
                  <Link
                    href={`/${locale}/seller/dashboard`}
                    className={`text-sm font-medium transition-colors ${
                      isActive('/seller')
                        ? 'text-[var(--color-agora-green)]'
                        : 'text-[var(--color-text-primary)] hover:text-[var(--color-agora-green)]'
                    }`}
                  >
                    Seller Dashboard
                  </Link>
                )}
              </>
            )}
          </nav>

          {/* Search Bar - Desktop */}
          <div className="hidden lg:block flex-1 max-w-md mx-8">
            <SearchBar />
          </div>

          {/* Right Side Actions */}
          <div className="flex items-center gap-2 sm:gap-3 flex-shrink-0">
            {/* Search Icon - Mobile */}
            <Link
              href={`/${locale}/search`}
              className="lg:hidden p-2 text-[var(--color-text-primary)] hover:text-[var(--color-agora-green)] transition-colors"
              aria-label="Search"
            >
              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
              </svg>
            </Link>

            {/* Cart */}
            <Link
              href={`/${locale}/cart`}
              className="relative p-2 text-[var(--color-text-primary)] hover:text-[var(--color-agora-green)] transition-colors min-w-[44px] min-h-[44px] flex items-center justify-center"
              aria-label="Shopping Cart"
            >
              <svg className="w-5 h-5 sm:w-6 sm:h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M3 3h2l.4 2M7 13h10l4-8H5.4M7 13L5.4 5M7 13l-2.293 2.293c-.63.63-.184 1.707.707 1.707H17m0 0a2 2 0 100 4 2 2 0 000-4zm-8 2a2 2 0 11-4 0 2 2 0 014 0z" />
              </svg>
              {cartItemCount > 0 && (
                <span className="absolute top-0 right-0 flex h-5 w-5 items-center justify-center rounded-full bg-[var(--color-agora-green)] text-xs font-bold text-[var(--color-agora-white)]">
                  {cartItemCount > 99 ? '99+' : cartItemCount}
                </span>
              )}
            </Link>

            {/* Theme Switcher */}
            <ThemeSwitcherCompact />

            {/* Language Switcher */}
            <LanguageSwitcher />

            {/* Auth Links / User Menu */}
            {user ? <UserMenu /> : <AuthLinks />}

            {/* Mobile Menu Button */}
            <button
              onClick={() => setMobileMenuOpen(!mobileMenuOpen)}
              className="md:hidden p-2 text-[var(--color-text-primary)] min-w-[44px] min-h-[44px] flex items-center justify-center"
              aria-label="Toggle menu"
            >
              <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                {mobileMenuOpen ? (
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
                ) : (
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 6h16M4 12h16M4 18h16" />
                )}
              </svg>
            </button>
          </div>
        </div>

        {/* Mobile Menu */}
        {mobileMenuOpen && (
          <div className="md:hidden border-t border-[var(--color-border)] py-4">
            <nav className="flex flex-col gap-4">
              <Link
                href={`/${locale}`}
                onClick={() => setMobileMenuOpen(false)}
                className={`text-sm font-medium ${
                  isActive('/') && pathname === `/${locale}`
                    ? 'text-[var(--color-agora-green)]'
                    : 'text-[var(--color-text-primary)]'
                }`}
              >
                {t('home')}
              </Link>
              <Link
                href={`/${locale}/categories`}
                onClick={() => setMobileMenuOpen(false)}
                className={`text-sm font-medium ${
                  isActive('/categories')
                    ? 'text-[var(--color-agora-green)]'
                    : 'text-[var(--color-text-primary)]'
                }`}
              >
                {t('categories')}
              </Link>
              {user && (
                <>
                  <Link
                    href={`/${locale}/account/dashboard`}
                    onClick={() => setMobileMenuOpen(false)}
                    className={`text-sm font-medium ${
                      isActive('/account')
                        ? 'text-[var(--color-agora-green)]'
                        : 'text-[var(--color-text-primary)]'
                    }`}
                  >
                    {t('account')}
                  </Link>
                  {user.role === 'seller' && (
                    <Link
                      href={`/${locale}/seller/dashboard`}
                      onClick={() => setMobileMenuOpen(false)}
                      className={`text-sm font-medium ${
                        isActive('/seller')
                          ? 'text-[var(--color-agora-green)]'
                          : 'text-[var(--color-text-primary)]'
                      }`}
                    >
                      Seller Dashboard
                    </Link>
                  )}
                </>
              )}
              <div className="pt-2">
                <SearchBar />
              </div>
            </nav>
          </div>
        )}
      </div>
    </header>
  );
}

