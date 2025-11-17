'use client';

import { GoogleOAuthProvider as GoogleProvider } from '@react-oauth/google';
import { getGoogleOAuthConfig } from '@/lib/google-oauth';

export default function GoogleOAuthProvider({ children }: { children: React.ReactNode }) {
  const config = getGoogleOAuthConfig();

  // If Google OAuth is not configured, render children without the provider
  // This allows graceful degradation - the app works without Google Sign-In
  if (!config) {
    return <>{children}</>;
  }

  return (
    <GoogleProvider clientId={config.clientId}>
      {children}
    </GoogleProvider>
  );
}
