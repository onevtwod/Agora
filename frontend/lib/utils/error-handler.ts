import * as Sentry from '@sentry/nextjs';

/**
 * Safely get error message from unknown error type
 */
export function getErrorMessage(error: unknown): string {
  if (error instanceof Error) {
    return error.message;
  }
  if (typeof error === 'string') {
    return error;
  }
  return 'An unexpected error occurred';
}

/**
 * Get safe error message for display to users
 * Filters out sensitive information
 */
export function getSafeErrorMessage(error: unknown): string {
  const message = getErrorMessage(error);
  
  // Don't expose internal errors to users
  if (message.includes('token') || message.includes('password') || message.includes('secret')) {
    return 'An error occurred. Please try again.';
  }
  
  // Network errors
  if (message.includes('fetch') || message.includes('network')) {
    return 'Network error. Please check your connection and try again.';
  }
  
  // API errors
  if (message.includes('API') || message.includes('endpoint')) {
    return 'Service temporarily unavailable. Please try again later.';
  }
  
  return message || 'An unexpected error occurred';
}

/**
 * Log error to Sentry and console (development only)
 */
export function logError(error: unknown, context?: Record<string, unknown>) {
  const message = getErrorMessage(error);
  
  // Always log to Sentry in production
  if (process.env.NODE_ENV === 'production') {
    Sentry.captureException(error, {
      extra: context,
      tags: {
        error_type: error instanceof Error ? error.constructor.name : 'Unknown',
      },
    });
  } else {
    // In development, log to console with context
    console.error('Error logged:', {
      message,
      error,
      context,
    });
  }
}

