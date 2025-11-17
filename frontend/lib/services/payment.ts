import api from '../api';
import { Cryptocurrency } from '@/types';

export interface PaymentAddressResponse {
  address: string;
  amount: number;
  currency: Cryptocurrency;
  qrCode?: string; // Base64 encoded QR code
  expiresAt: string;
}

export interface VerifyPaymentRequest {
  orderId: string;
  transactionId: string;
  currency: Cryptocurrency;
}

export interface VerifyPaymentResponse {
  verified: boolean;
  confirmed: boolean;
  confirmations?: number;
  requiredConfirmations?: number;
}

export const paymentService = {
  // Get payment address for order
  async getPaymentAddress(orderId: string, currency: Cryptocurrency): Promise<PaymentAddressResponse> {
    return api.get<PaymentAddressResponse>(`/api/payments/${orderId}/address`, { currency });
  },

  // Verify payment transaction
  async verifyPayment(data: VerifyPaymentRequest): Promise<VerifyPaymentResponse> {
    return api.post<VerifyPaymentResponse>('/api/payments/verify', data);
  },

  // Get payment status
  async getPaymentStatus(orderId: string): Promise<{
    status: 'pending' | 'confirmed' | 'failed';
    confirmations?: number;
    requiredConfirmations?: number;
    transactionId?: string;
  }> {
    return api.get(`/api/payments/${orderId}/status`);
  },

  // Get supported cryptocurrencies
  async getSupportedCurrencies(): Promise<Cryptocurrency[]> {
    return api.get<Cryptocurrency[]>('/api/payments/currencies');
  },
};

