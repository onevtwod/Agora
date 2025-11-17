'use client';

import React from 'react';
import { useTranslations } from 'next-intl';

export default function AboutPage() {
  return (
    <div className="container mx-auto px-4 py-16">
      <div className="max-w-4xl mx-auto">
        <h1 className="text-4xl font-bold text-[var(--color-text-primary)] mb-8 text-center">
          About Agora
        </h1>

        <div className="space-y-8">
          <section>
            <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-4">
              Our Mission
            </h2>
            <p className="text-[var(--color-text-secondary)] leading-relaxed">
              Agora is a decentralized e-commerce platform that enables secure, fast, and transparent
              transactions using cryptocurrency. We believe in the power of blockchain technology to
              revolutionize online commerce, making it more accessible, secure, and efficient for everyone.
            </p>
          </section>

          <section>
            <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-4">
              Our Vision
            </h2>
            <p className="text-[var(--color-text-secondary)] leading-relaxed">
              To become the leading platform for crypto-powered e-commerce, where buyers and sellers
              can transact with confidence, security, and ease. We envision a future where digital
              currencies are seamlessly integrated into everyday commerce.
            </p>
          </section>

          <section>
            <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-4">
              Technology
            </h2>
            <p className="text-[var(--color-text-secondary)] leading-relaxed">
              Built on modern web technologies and blockchain principles, Agora leverages cutting-edge
              security measures to protect user data and transactions. We support multiple cryptocurrencies
              and provide a user-friendly interface that makes crypto payments as simple as traditional methods.
            </p>
          </section>

          <section>
            <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-4">
              Security & Privacy
            </h2>
            <p className="text-[var(--color-text-secondary)] leading-relaxed">
              Your security is our top priority. We never store your private keys, and all transactions
              are processed directly between buyers and sellers. We use industry-standard encryption and
              security practices to protect your data.
            </p>
          </section>
        </div>
      </div>
    </div>
  );
}

