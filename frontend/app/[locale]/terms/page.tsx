'use client';

import React from 'react';

export default function TermsPage() {
  return (
    <div className="container mx-auto px-4 py-16">
      <div className="max-w-4xl mx-auto">
        <h1 className="text-4xl font-bold text-[var(--color-text-primary)] mb-8">
          Terms of Service
        </h1>

        <div className="prose prose-lg max-w-none space-y-6 text-[var(--color-text-secondary)]">
          <section>
            <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-4">
              1. Acceptance of Terms
            </h2>
            <p>
              By accessing and using Agora, you accept and agree to be bound by the terms and
              provision of this agreement. If you do not agree to abide by the above, please do
              not use this service.
            </p>
          </section>

          <section>
            <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-4">
              2. Use License
            </h2>
            <p>
              Permission is granted to temporarily use Agora for personal, non-commercial transitory
              viewing only. This is the grant of a license, not a transfer of title, and under this
              license you may not modify or copy the materials.
            </p>
          </section>

          <section>
            <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-4">
              3. Cryptocurrency Payments
            </h2>
            <p>
              All cryptocurrency transactions are final once confirmed on the blockchain. We are not
              responsible for any losses due to incorrect wallet addresses or network fees. Please
              verify all payment details before sending.
            </p>
          </section>

          <section>
            <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-4">
              4. User Accounts
            </h2>
            <p>
              You are responsible for maintaining the confidentiality of your account credentials.
              You agree to notify us immediately of any unauthorized use of your account.
            </p>
          </section>

          <section>
            <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-4">
              5. Seller Responsibilities
            </h2>
            <p>
              Sellers are responsible for accurate product descriptions, pricing, and fulfillment of
              orders. Agora acts as a platform and is not responsible for seller actions or product quality.
            </p>
          </section>
        </div>
      </div>
    </div>
  );
}

