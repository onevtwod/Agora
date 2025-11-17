import api from '../api';
import { Product, PaginatedResponse, ProductFilters, SortOption, Category } from '@/types';

export interface GetProductsParams {
  page?: number;
  limit?: number;
  category?: string;
  search?: string;
  minPrice?: number;
  maxPrice?: number;
  inStock?: boolean;
  rating?: number;
  sort?: SortOption;
}

export const productsService = {
  // Get all products with filters and pagination
  async getProducts(params: GetProductsParams = {}): Promise<PaginatedResponse<Product>> {
    return api.get<PaginatedResponse<Product>>('/api/products', params);
  },

  // Get single product by ID
  async getProduct(id: string): Promise<Product> {
    return api.get<Product>(`/api/products/${id}`);
  },

  // Get featured products
  async getFeatured(limit: number = 8): Promise<Product[]> {
    return api.get<Product[]>('/api/products/featured', { limit });
  },

  // Get new arrivals
  async getNewArrivals(limit: number = 8): Promise<Product[]> {
    return api.get<Product[]>('/api/products/new-arrivals', { limit });
  },

  // Get bestsellers
  async getBestsellers(limit: number = 8): Promise<Product[]> {
    return api.get<Product[]>('/api/products/bestsellers', { limit });
  },

  // Search products
  async searchProducts(query: string, params: Omit<GetProductsParams, 'search'> = {}): Promise<PaginatedResponse<Product>> {
    return api.get<PaginatedResponse<Product>>('/api/products/search', { ...params, q: query });
  },

  // Get all categories
  async getCategories(): Promise<Category[]> {
    return api.get<Category[]>('/api/categories');
  },

  // Get category by slug
  async getCategoryBySlug(slug: string): Promise<Category> {
    return api.get<Category>(`/api/categories/${slug}`);
  },

  // Get products by category
  async getProductsByCategory(slug: string, params: Omit<GetProductsParams, 'category'> = {}): Promise<PaginatedResponse<Product>> {
    return api.get<PaginatedResponse<Product>>(`/api/categories/${slug}/products`, params);
  },
};

