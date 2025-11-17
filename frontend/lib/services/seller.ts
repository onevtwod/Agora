import api from '../api';
import { Product, Order, SellerStats, SellerProduct } from '@/types';

export interface CreateProductRequest {
  name: string;
  description: string;
  shortDescription?: string;
  price: number;
  stock: number;
  categoryId: string;
  images: string[]; // URLs after upload
  specifications?: Record<string, string>;
  tags?: string[];
}

export interface UpdateProductRequest extends Partial<CreateProductRequest> {
  id: string;
}

export interface UpdateOrderStatusRequest {
  status: Order['status'];
  trackingNumber?: string;
}

export const sellerService = {
  // Products
  async getMyProducts(page: number = 1, limit: number = 20): Promise<{ products: SellerProduct[]; total: number }> {
    return api.get<{ products: SellerProduct[]; total: number }>('/api/seller/products', { page, limit });
  },

  async getProduct(id: string): Promise<SellerProduct> {
    return api.get<SellerProduct>(`/api/seller/products/${id}`);
  },

  async createProduct(data: CreateProductRequest): Promise<Product> {
    return api.post<Product>('/api/seller/products', data);
  },

  async updateProduct(data: UpdateProductRequest): Promise<Product> {
    const { id, ...updateData } = data;
    return api.put<Product>(`/api/seller/products/${id}`, updateData);
  },

  async deleteProduct(id: string): Promise<void> {
    return api.delete(`/api/seller/products/${id}`);
  },

  // Orders
  async getMyOrders(page: number = 1, limit: number = 20): Promise<{ orders: Order[]; total: number }> {
    return api.get<{ orders: Order[]; total: number }>('/api/seller/orders', { page, limit });
  },

  async getOrder(id: string): Promise<Order> {
    return api.get<Order>(`/api/seller/orders/${id}`);
  },

  async updateOrderStatus(orderId: string, data: UpdateOrderStatusRequest): Promise<Order> {
    return api.put<Order>(`/api/seller/orders/${orderId}/status`, data);
  },

  // Analytics
  async getStats(period: 'day' | 'week' | 'month' | 'year' = 'month'): Promise<SellerStats> {
    return api.get<SellerStats>('/api/seller/stats', { period });
  },
};

