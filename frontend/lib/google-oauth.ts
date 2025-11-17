/**
 * Google OAuth Configuration
 *
 * To set up Google OAuth:
 * 1. Go to https://console.cloud.google.com/apis/credentials
 * 2. Create a new OAuth 2.0 Client ID
 * 3. Add authorized redirect URIs:
 *    - http://localhost:3000 (for development)
 *    - https://yourdomain.com (for production)
 * 4. Copy the Client ID to your .env.local file
 */

export const GOOGLE_CLIENT_ID = process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID || '';

export const isGoogleOAuthConfigured = () => {
  return Boolean(GOOGLE_CLIENT_ID && GOOGLE_CLIENT_ID !== '');
};

/**
 * Validates that Google OAuth is properly configured
 * Throws an error if configuration is missing
 */
export const validateGoogleOAuthConfig = () => {
  if (!isGoogleOAuthConfigured()) {
    throw new Error(
      'Google OAuth is not configured. Please set NEXT_PUBLIC_GOOGLE_CLIENT_ID in your .env.local file. ' +
      'See .env.local.example for setup instructions.'
    );
  }
};

/**
 * Get Google OAuth configuration
 * Returns null if not configured (graceful degradation)
 */
export const getGoogleOAuthConfig = () => {
  if (!isGoogleOAuthConfigured()) {
    console.warn('Google OAuth is not configured. Google Sign-In will be disabled.');
    return null;
  }

  return {
    clientId: GOOGLE_CLIENT_ID,
  };
};
