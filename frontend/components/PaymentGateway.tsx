'use client';

import React, { useState, useEffect } from 'react';
import { paymentService } from '@/lib/services/payment';
import useToast from '@/hooks/useToast';
import { Cryptocurrency } from '@/types';

interface PaymentGatewayProps {
  orderId: string;
  amount: number;
  currency: Cryptocurrency;
  onPaymentVerified: () => void;
}

export default function PaymentGateway({
  orderId,
  amount,
  currency,
  onPaymentVerified,
}: PaymentGatewayProps) {
  const { showError, showSuccess } = useToast();
  const [paymentAddress, setPaymentAddress] = useState<string>('');
  const [qrCode, setQrCode] = useState<string>('');
  const [expiresAt, setExpiresAt] = useState<Date | null>(null);
  const [timeLeft, setTimeLeft] = useState<string>('');
  const [verifying, setVerifying] = useState(false);
  const [transactionId, setTransactionId] = useState('');
  const [paymentStatus, setPaymentStatus] = useState<'pending' | 'verifying' | 'confirmed' | 'failed'>('pending');

  useEffect(() => {
    loadPaymentAddress();
    const interval = setInterval(checkPaymentStatus, 10000); // Check every 10 seconds
    return () => clearInterval(interval);
  }, [orderId, currency]);

  useEffect(() => {
    if (expiresAt) {
      const interval = setInterval(() => {
        const now = new Date();
        const diff = expiresAt.getTime() - now.getTime();
        if (diff > 0) {
          const minutes = Math.floor(diff / 60000);
          const seconds = Math.floor((diff % 60000) / 1000);
          setTimeLeft(`${minutes}:${seconds.toString().padStart(2, '0')}`);
        } else {
          setTimeLeft('Expired');
        }
      }, 1000);
      return () => clearInterval(interval);
    }
  }, [expiresAt]);

  const loadPaymentAddress = async () => {
    try {
      const response = await paymentService.getPaymentAddress(orderId, currency);
      setPaymentAddress(response.address);
      setQrCode(response.qrCode || '');
      setExpiresAt(new Date(response.expiresAt));
    } catch (error) {
      showError('Failed to load payment address. Please try again.');
    }
  };

  const checkPaymentStatus = async () => {
    try {
      const status = await paymentService.getPaymentStatus(orderId);
      if (status.status === 'confirmed') {
        setPaymentStatus('confirmed');
        onPaymentVerified();
      }
    } catch (error) {
      // Silently handle status check errors (polling will retry)
    }
  };

  const handleVerifyPayment = async () => {
    if (!transactionId.trim()) {
      showError('Please enter transaction ID');
      return;
    }

    setVerifying(true);
    try {
      const result = await paymentService.verifyPayment({
        orderId,
        transactionId: transactionId.trim(),
        currency,
      });

      if (result.verified) {
        setPaymentStatus('confirmed');
        showSuccess('Payment verified successfully!');
        onPaymentVerified();
      } else {
        setPaymentStatus('failed');
        showError('Payment verification failed. Please check your transaction ID.');
      }
    } catch (error) {
      showError('Failed to verify payment. Please try again.');
    } finally {
      setVerifying(false);
    }
  };

  const formatAmount = (amount: number, currency: Cryptocurrency) => {
    const decimals = currency === 'USDT' || currency === 'USDC' ? 2 : 6;
    return `${amount.toFixed(decimals)} ${currency}`;
  };

  if (paymentStatus === 'confirmed') {
    return (
      <div className="card text-center">
        <div className="text-6xl mb-4">✓</div>
        <h2 className="text-2xl font-bold text-[var(--color-success)] mb-4">
          Payment Confirmed!
        </h2>
        <p className="text-[var(--color-text-secondary)]">
          Your order is being processed.
        </p>
      </div>
    );
  }

  return (
    <div className="card space-y-6">
      <div>
        <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-2">
          Pay with {currency}
        </h2>
        <p className="text-lg font-bold text-[var(--color-agora-green)]">
          {formatAmount(amount, currency)}
        </p>
        {timeLeft && (
          <p className="text-sm text-[var(--color-text-secondary)] mt-2">
            Time remaining: {timeLeft}
          </p>
        )}
      </div>

      {/* QR Code */}
      {qrCode && (
        <div className="flex justify-center">
          <img
            src={`data:image/png;base64,${qrCode}`}
            alt="Payment QR Code"
            className="w-48 h-48 sm:w-64 sm:h-64 border border-[var(--color-border)] rounded-lg p-4 bg-white"
          />
        </div>
      )}

      {/* Payment Address */}
      <div>
        <label className="form-label">Send payment to this address:</label>
        <div className="flex flex-col sm:flex-row gap-2">
          <input
            type="text"
            value={paymentAddress}
            readOnly
            className="form-input flex-1 font-mono text-xs sm:text-sm break-all"
          />
          <button
            onClick={() => {
              navigator.clipboard.writeText(paymentAddress);
              showSuccess('Address copied to clipboard!');
            }}
            className="btn btn-secondary sm:w-auto w-full"
            title="Copy address"
          >
            📋 Copy
          </button>
        </div>
      </div>

      {/* Transaction ID Input */}
      <div>
        <label className="form-label">
          After sending payment, enter your transaction ID:
        </label>
        <div className="flex flex-col sm:flex-row gap-2">
          <input
            type="text"
            value={transactionId}
            onChange={(e) => setTransactionId(e.target.value)}
            placeholder="Transaction ID (TX hash)"
            className="form-input flex-1 font-mono text-xs sm:text-sm"
          />
          <button
            onClick={handleVerifyPayment}
            disabled={verifying || !transactionId.trim()}
            className="btn btn-primary sm:w-auto w-full"
          >
            {verifying ? 'Verifying...' : 'Verify Payment'}
          </button>
        </div>
        <p className="form-help mt-2">
          Payment will be automatically verified once confirmed on the blockchain.
          You can also manually verify by entering your transaction ID above.
        </p>
      </div>

      {/* Payment Instructions */}
      <div className="bg-[var(--color-background-primary)] p-4 rounded-lg">
        <h3 className="font-semibold text-[var(--color-text-primary)] mb-2">
          Payment Instructions:
        </h3>
        <ol className="list-decimal list-inside space-y-1 text-sm text-[var(--color-text-secondary)]">
          <li>Send exactly {formatAmount(amount, currency)} to the address above</li>
          <li>Wait for blockchain confirmation (usually 1-5 minutes)</li>
          <li>Your payment will be automatically verified</li>
          <li>Or enter your transaction ID to verify manually</li>
        </ol>
      </div>
    </div>
  );
}

