import api from '../api';
import { Review } from '@/types';

export interface CreateReviewRequest {
  productId: string;
  rating: number;
  title?: string;
  comment: string;
  orderId?: string; // For verified purchase badge
}

export const reviewsService = {
  // Get reviews for a product
  async getProductReviews(productId: string, page: number = 1, limit: number = 10): Promise<{ reviews: Review[]; total: number; averageRating: number }> {
    return api.get<{ reviews: Review[]; total: number; averageRating: number }>(`/api/products/${productId}/reviews`, { page, limit });
  },

  // Create a review
  async createReview(data: CreateReviewRequest): Promise<Review> {
    return api.post<Review>('/api/reviews', data);
  },

  // Update a review
  async updateReview(reviewId: string, data: Partial<CreateReviewRequest>): Promise<Review> {
    return api.put<Review>(`/api/reviews/${reviewId}`, data);
  },

  // Delete a review
  async deleteReview(reviewId: string): Promise<void> {
    return api.delete(`/api/reviews/${reviewId}`);
  },

  // Get user's reviews
  async getMyReviews(): Promise<Review[]> {
    return api.get<Review[]>('/api/reviews/me');
  },
};

