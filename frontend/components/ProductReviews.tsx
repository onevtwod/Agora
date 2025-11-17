'use client';

import React, { useState, useEffect } from 'react';
import { useTranslations } from 'next-intl';
import useAuth from '@/hooks/useAuth';
import useToast from '@/hooks/useToast';
import { reviewsService } from '@/lib/services/reviews';
import { Review } from '@/types';
import { sanitizeUserInput } from '@/lib/utils/sanitize';

interface ProductReviewsProps {
  productId: string;
  orderId?: string; // For verified purchase badge
}

export default function ProductReviews({ productId, orderId }: ProductReviewsProps) {
  const t = useTranslations('products');
  const { user } = useAuth();
  const { showError, showSuccess } = useToast();
  const [reviews, setReviews] = useState<Review[]>([]);
  const [averageRating, setAverageRating] = useState(0);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [formData, setFormData] = useState({
    rating: 5,
    title: '',
    comment: '',
  });
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    loadReviews();
  }, [productId]);

  const loadReviews = async () => {
    setLoading(true);
    try {
      const response = await reviewsService.getProductReviews(productId);
      setReviews(response.reviews);
      setAverageRating(response.averageRating);
    } catch (error) {
      showError('Failed to load reviews. Please try again later.');
    } finally {
      setLoading(false);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!user) {
      showError('Please login to leave a review');
      return;
    }

    setSubmitting(true);
    try {
      await reviewsService.createReview({
        productId,
        ...formData,
        // Sanitize user input
        title: sanitizeUserInput(formData.title),
        comment: sanitizeUserInput(formData.comment),
        orderId,
      });
      setFormData({ rating: 5, title: '', comment: '' });
      setShowForm(false);
      showSuccess('Review submitted successfully!');
      loadReviews();
    } catch (error) {
      showError('Failed to submit review. Please try again.');
    } finally {
      setSubmitting(false);
    }
  };

  if (loading) {
    return (
      <div className="text-center py-8">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-[var(--color-agora-green)] mx-auto"></div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Reviews Header */}
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold text-[var(--color-text-primary)] mb-2">
            {t('reviews')} ({reviews.length})
          </h2>
          {averageRating > 0 && (
            <div className="flex items-center gap-2">
              <span className="text-2xl font-bold text-[var(--color-text-primary)]">
                {averageRating.toFixed(1)}
              </span>
              <div className="flex">
                {[1, 2, 3, 4, 5].map((star) => (
                  <span key={star} className="text-yellow-400">
                    {star <= Math.round(averageRating) ? '★' : '☆'}
                  </span>
                ))}
              </div>
            </div>
          )}
        </div>
        {user && !showForm && (
          <button onClick={() => setShowForm(true)} className="btn btn-primary">
            Write a Review
          </button>
        )}
      </div>

      {/* Review Form */}
      {showForm && user && (
        <form onSubmit={handleSubmit} className="card">
          <h3 className="font-semibold text-[var(--color-text-primary)] mb-4">
            Write a Review
          </h3>
          <div className="space-y-4">
            <div>
              <label className="form-label">Rating</label>
              <div className="flex gap-2">
                {[1, 2, 3, 4, 5].map((star) => (
                  <button
                    key={star}
                    type="button"
                    onClick={() => setFormData({ ...formData, rating: star })}
                    className={`text-2xl ${
                      star <= formData.rating
                        ? 'text-yellow-400'
                        : 'text-[var(--color-text-secondary)]'
                    }`}
                  >
                    ★
                  </button>
                ))}
              </div>
            </div>
            <div className="form-group">
              <label className="form-label">Title (optional)</label>
              <input
                type="text"
                value={formData.title}
                onChange={(e) => setFormData({ ...formData, title: e.target.value })}
                className="form-input"
                placeholder="Summary of your experience"
              />
            </div>
            <div className="form-group">
              <label className="form-label">Review</label>
              <textarea
                required
                value={formData.comment}
                onChange={(e) => setFormData({ ...formData, comment: e.target.value })}
                className="form-textarea"
                rows={4}
                placeholder="Share your experience with this product"
              />
            </div>
            <div className="flex gap-4">
              <button type="submit" className="btn btn-primary" disabled={submitting}>
                {submitting ? 'Submitting...' : 'Submit Review'}
              </button>
              <button
                type="button"
                onClick={() => {
                  setShowForm(false);
                  setFormData({ rating: 5, title: '', comment: '' });
                }}
                className="btn btn-secondary"
              >
                Cancel
              </button>
            </div>
          </div>
        </form>
      )}

      {/* Reviews List */}
      {reviews.length === 0 ? (
        <div className="card text-center py-8">
          <p className="text-[var(--color-text-secondary)]">
            No reviews yet. Be the first to review this product!
          </p>
        </div>
      ) : (
        <div className="space-y-4">
          {reviews.map((review) => (
            <div key={review.id} className="card">
              <div className="flex items-start justify-between mb-2">
                <div className="flex items-center gap-3">
                  <div className="w-10 h-10 bg-[var(--color-agora-green)] rounded-full flex items-center justify-center text-white font-semibold">
                    {review.userName.charAt(0).toUpperCase()}
                  </div>
                  <div>
                    <p className="font-semibold text-[var(--color-text-primary)]">
                      {review.userName}
                    </p>
                    <div className="flex items-center gap-2">
                      <div className="flex">
                        {[1, 2, 3, 4, 5].map((star) => (
                          <span
                            key={star}
                            className={star <= review.rating ? 'text-yellow-400' : 'text-gray-300'}
                          >
                            ★
                          </span>
                        ))}
                      </div>
                      {review.verifiedPurchase && (
                        <span className="badge badge-success text-xs">Verified Purchase</span>
                      )}
                    </div>
                  </div>
                </div>
                <span className="text-sm text-[var(--color-text-secondary)]">
                  {new Date(review.createdAt).toLocaleDateString()}
                </span>
              </div>
              {review.title && (
                <h4 className="font-semibold text-[var(--color-text-primary)] mb-2">
                  {review.title}
                </h4>
              )}
              <p 
                className="text-[var(--color-text-secondary)]"
                dangerouslySetInnerHTML={{ __html: sanitizeUserInput(review.comment) }}
              />
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

