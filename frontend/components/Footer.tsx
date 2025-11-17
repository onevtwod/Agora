'use client';

import React from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { useParams } from 'next/navigation';

export default function Footer() {
  const t = useTranslations('footer');
  const params = useParams();
  const locale = (params?.locale as string) || 'en';

  return (
    <footer className="bg-[var(--color-agora-dark-bg)] text-[var(--color-text-secondary-dark)] mt-auto">
      <div className="container mx-auto px-4 py-12">
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-8">
          {/* Company */}
          <div>
            <h3 className="font-semibold text-[var(--color-text-primary-dark)] mb-4">
              {t('company')}
            </h3>
            <ul className="space-y-2">
              <li>
                <Link
                  href={`/${locale}/about`}
                  className="text-sm text-[var(--color-text-primary-dark)] hover:text-[var(--color-agora-green)] transition-colors"
                >
                  {t('aboutUs')}
                </Link>
              </li>
              <li>
                <Link
                  href={`/${locale}/contact`}
                  className="text-sm text-[var(--color-text-primary-dark)] hover:text-[var(--color-agora-green)] transition-colors"
                >
                  {t('contactUs')}
                </Link>
              </li>
            </ul>
          </div>

          {/* Support */}
          <div>
            <h3 className="font-semibold text-[var(--color-text-primary-dark)] mb-4">
              {t('support')}
            </h3>
            <ul className="space-y-2">
              <li>
                <Link
                  href={`/${locale}/faq`}
                  className="text-sm text-[var(--color-text-primary-dark)] hover:text-[var(--color-agora-green)] transition-colors"
                >
                  {t('faq')}
                </Link>
              </li>
              <li>
                <Link
                  href={`/${locale}/shipping`}
                  className="text-sm text-[var(--color-text-primary-dark)] hover:text-[var(--color-agora-green)] transition-colors"
                >
                  {t('shipping')}
                </Link>
              </li>
              <li>
                <Link
                  href={`/${locale}/returns`}
                  className="text-sm text-[var(--color-text-primary-dark)] hover:text-[var(--color-agora-green)] transition-colors"
                >
                  {t('returns')}
                </Link>
              </li>
            </ul>
          </div>

          {/* Legal */}
          <div>
            <h3 className="font-semibold text-[var(--color-text-primary-dark)] mb-4">
              {t('legal')}
            </h3>
            <ul className="space-y-2">
              <li>
                <Link
                  href={`/${locale}/privacy`}
                  className="text-sm text-[var(--color-text-primary-dark)] hover:text-[var(--color-agora-green)] transition-colors"
                >
                  {t('privacyPolicy')}
                </Link>
              </li>
              <li>
                <Link
                  href={`/${locale}/terms`}
                  className="text-sm text-[var(--color-text-primary-dark)] hover:text-[var(--color-agora-green)] transition-colors"
                >
                  {t('termsOfService')}
                </Link>
              </li>
            </ul>
          </div>

          {/* Newsletter */}
          <div>
            <h3 className="font-semibold text-[var(--color-text-primary-dark)] mb-4">
              {t('newsletter')}
            </h3>
            <p className="text-sm text-[var(--color-text-secondary-dark)] mb-4">
              {t('subscribeNewsletter')}
            </p>
            <form className="flex gap-2">
              <input
                type="email"
                placeholder={t('enterEmail')}
                className="flex-1 px-4 py-3 border border-[var(--color-border-dark)] rounded-lg bg-[var(--color-background-secondary-dark)] text-[var(--color-text-primary-dark)] placeholder:text-[var(--color-placeholder)] focus:outline-none focus:ring-2 focus:ring-[var(--color-agora-green)] focus:border-[var(--color-agora-green)] transition-all text-base min-h-[44px]"
              />
              <button type="submit" className="btn btn-primary min-h-[44px]">
                {t('subscribe')}
              </button>
            </form>
          </div>
        </div>

        <div className="mt-8 pt-8 border-t border-[var(--color-border-dark)] text-center">
          <p className="text-sm text-[var(--color-text-secondary-dark)]">
            {t('copyright')}
          </p>
        </div>
      </div>
    </footer>
  );
}

