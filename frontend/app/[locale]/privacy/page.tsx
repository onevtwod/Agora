'use client';

import React from 'react';

export default function PrivacyPage() {
  return (
    <div className="container mx-auto px-4 py-16">
      <div className="max-w-4xl mx-auto">
        <h1 className="text-4xl font-bold text-[var(--color-text-primary)] mb-8">
          Privacy Policy
        </h1>

        <div className="prose prose-lg max-w-none space-y-6 text-[var(--color-text-secondary)]">
          <section>
            <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-4">
              Information We Collect
            </h2>
            <p>
              We collect information that you provide directly to us, including name, email address,
              shipping address, and payment information. We also collect transaction data related to
              your purchases and sales.
            </p>
          </section>

          <section>
            <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-4">
              How We Use Your Information
            </h2>
            <p>
              We use the information we collect to process transactions, communicate with you about
              your orders, improve our services, and comply with legal obligations.
            </p>
          </section>

          <section>
            <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-4">
              Cryptocurrency Privacy
            </h2>
            <p>
              We do not store your private keys or wallet information. All cryptocurrency transactions
              are processed on public blockchains. While blockchain transactions are transparent,
              we do not link your wallet addresses to your personal information without your consent.
            </p>
          </section>

          <section>
            <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-4">
              Data Security
            </h2>
            <p>
              We implement appropriate security measures to protect your personal information.
              However, no method of transmission over the internet is 100% secure.
            </p>
          </section>

          <section>
            <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-4">
              Contact Us
            </h2>
            <p>
              If you have questions about this Privacy Policy, please contact us at privacy@agora.com
            </p>
          </section>
        </div>
      </div>
    </div>
  );
}

