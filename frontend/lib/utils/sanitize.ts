import DOMPurify from 'isomorphic-dompurify';

/**
 * Sanitize HTML string to prevent XSS attacks
 * @param dirty - Unsanitized HTML string
 * @param options - DOMPurify options
 * @returns Sanitized HTML string
 */
export function sanitizeHtml(
  dirty: string,
  options?: Parameters<typeof DOMPurify.sanitize>[1]
): string {
  if (!dirty) return '';

  return DOMPurify.sanitize(dirty, {
    ALLOWED_TAGS: ['b', 'i', 'em', 'strong', 'a', 'p', 'br', 'ul', 'ol', 'li'],
    ALLOWED_ATTR: ['href', 'title'],
    ALLOWED_URI_REGEXP: /^(?:(?:(?:f|ht)tps?|mailto|tel|callto|sms|cid|xmpp):|[^a-z]|[a-z+.\-]+(?:[^a-z+.\-:]|$))/i,
    ...options,
  });
}

/**
 * Sanitize plain text (strips all HTML)
 * @param dirty - Text that may contain HTML
 * @returns Plain text without HTML
 */
export function sanitizeText(dirty: string): string {
  if (!dirty) return '';

  return DOMPurify.sanitize(dirty, {
    ALLOWED_TAGS: [],
    ALLOWED_ATTR: [],
  });
}

/**
 * Sanitize user input for display in HTML
 * Use this for user-generated content like reviews, comments, etc.
 * @param userInput - User-provided input
 * @returns Safe HTML string
 */
export function sanitizeUserInput(userInput: string): string {
  return sanitizeHtml(userInput, {
    ALLOWED_TAGS: ['b', 'i', 'em', 'strong', 'p', 'br', 'ul', 'ol', 'li'],
    ALLOWED_ATTR: [],
  });
}

