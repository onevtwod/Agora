import api from '../api';
import { Order, ShippingAddress, Cryptocurrency } from '@/types';

export interface CreateOrderRequest {
  items: Array<{
    productId: string;
    quantity: number;
  }>;
  shippingAddress: ShippingAddress;
  billingAddress?: ShippingAddress;
  paymentMethod: 'crypto';
  paymentCurrency: Cryptocurrency;
}

export interface CreateOrderResponse {
  order: Order;
  paymentAddress: string;
  paymentAmount: number;
  paymentQrCode?: string;
  expiresAt: string;
}

export const ordersService = {
  // Create new order
  async createOrder(data: CreateOrderRequest): Promise<CreateOrderResponse> {
    return api.post<CreateOrderResponse>('/api/orders', data);
  },

  // Get user's orders
  async getMyOrders(page: number = 1, limit: number = 10): Promise<{ orders: Order[]; total: number }> {
    return api.get<{ orders: Order[]; total: number }>('/api/orders', { page, limit });
  },

  // Get single order
  async getOrder(id: string): Promise<Order> {
    return api.get<Order>(`/api/orders/${id}`);
  },

  // Confirm payment for order
  async confirmPayment(orderId: string, transactionId: string): Promise<Order> {
    return api.post<Order>(`/api/orders/${orderId}/confirm-payment`, { transactionId });
  },

  // Cancel order
  async cancelOrder(orderId: string): Promise<Order> {
    return api.post<Order>(`/api/orders/${orderId}/cancel`);
  },
};

