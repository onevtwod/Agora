'use client';

import React, { useState } from 'react';

interface FAQItem {
  question: string;
  answer: string;
}

const faqs: FAQItem[] = [
  {
    question: 'How do I pay with cryptocurrency?',
    answer: 'During checkout, select your preferred cryptocurrency (BTC, ETH, USDT, etc.). You will receive a wallet address and QR code to send the payment. Once confirmed on the blockchain, your order will be processed.',
  },
  {
    question: 'What cryptocurrencies are accepted?',
    answer: 'We currently accept Bitcoin (BTC), Ethereum (ETH), and Tether (USDT). More cryptocurrencies will be added in the future.',
  },
  {
    question: 'How long does payment confirmation take?',
    answer: 'Payment confirmation times vary by cryptocurrency. Bitcoin typically takes 10-60 minutes, while Ethereum and USDT are usually faster (1-5 minutes).',
  },
  {
    question: 'Can I return or refund my purchase?',
    answer: 'Yes, you can return items within 30 days of delivery. Refunds will be processed in the same cryptocurrency you used for payment. See our Returns Policy for details.',
  },
  {
    question: 'How do I become a seller?',
    answer: 'Registered users can apply to become sellers from their account dashboard. You will need to provide business information and payout wallet addresses.',
  },
  {
    question: 'Is my payment information secure?',
    answer: 'Yes. We never store your private keys or wallet information. All transactions are processed directly on the blockchain, ensuring maximum security.',
  },
];

export default function FAQPage() {
  const [openIndex, setOpenIndex] = useState<number | null>(null);

  return (
    <div className="container mx-auto px-4 py-16">
      <div className="max-w-3xl mx-auto">
        <h1 className="text-4xl font-bold text-[var(--color-text-primary)] mb-8 text-center">
          Frequently Asked Questions
        </h1>

        <div className="space-y-4">
          {faqs.map((faq, index) => (
            <div key={index} className="card">
              <button
                onClick={() => setOpenIndex(openIndex === index ? null : index)}
                className="w-full flex items-center justify-between text-left"
              >
                <h3 className="font-semibold text-[var(--color-text-primary)] pr-4">
                  {faq.question}
                </h3>
                <svg
                  className={`w-5 h-5 flex-shrink-0 text-[var(--color-text-secondary)] transition-transform ${
                    openIndex === index ? 'rotate-180' : ''
                  }`}
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" />
                </svg>
              </button>
              {openIndex === index && (
                <p className="mt-4 text-[var(--color-text-secondary)]">
                  {faq.answer}
                </p>
              )}
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}

