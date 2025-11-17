'use client';

import React, { useState } from 'react';
import { useTranslations } from 'next-intl';
import Link from 'next/link';
import { z } from 'zod';
import useAuth from '../hooks/useAuth';
import useToast from '../hooks/useToast';
import GoogleSignInButton from './GoogleSignInButton';
import { getGoogleOAuthConfig } from '@/lib/google-oauth';
import { loginSchema } from '@/lib/validation/auth';
import Button from './CustomButton';
import Input from './ui/Input';

export default function LoginForm() {
  const t = useTranslations('auth');
  const { login, loading } = useAuth();
  const { showError } = useToast();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [errors, setErrors] = useState<{ email?: string; password?: string }>({});
  const [touched, setTouched] = useState<{ email: boolean; password: boolean }>({
    email: false,
    password: false,
  });
  const isGoogleConfigured = Boolean(getGoogleOAuthConfig());

  // Real-time validation
  const validateField = (field: 'email' | 'password', value: string) => {
    if (!touched[field]) return;

    try {
      if (field === 'email') {
        loginSchema.pick({ email: true }).parse({ email: value });
      } else {
        loginSchema.pick({ password: true }).parse({ password: value });
      }
      setErrors(prev => ({ ...prev, [field]: undefined }));
    } catch (error) {
      if (error instanceof z.ZodError) {
        const fieldError = error.errors.find(e => e.path.includes(field));
        setErrors(prev => ({ ...prev, [field]: fieldError?.message }));
      }
    }
  };

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrors({});
    setTouched({ email: true, password: true });

    // Validate entire form
    try {
      const validated = loginSchema.parse({ email, password });
      // Clear any errors
      setErrors({});
      
      // Submit form
      await login(validated);
    } catch (err: unknown) {
      if (err instanceof z.ZodError) {
        // Handle validation errors
        const fieldErrors: { email?: string; password?: string } = {};
        err.errors.forEach((error) => {
          const field = error.path[0] as 'email' | 'password';
          if (field) {
            fieldErrors[field] = error.message;
          }
        });
        setErrors(fieldErrors);
        showError('Please fix the errors in the form');
      } else {
        // Handle API errors
        const errorMessage = t('loginError');
        showError(errorMessage);
      }
    }
  };

  const handleGoogleSuccess = () => {
    setErrors({});
    // Optionally show success message or redirect
  };

  const handleGoogleError = (errorMsg: string) => {
    showError(errorMsg);
  };

  return (
    <div className="grid gap-6 w-full max-w-sm">
      {/* Google Sign-In */}
      {isGoogleConfigured && (
        <>
          <GoogleSignInButton
            onSuccess={handleGoogleSuccess}
            onError={handleGoogleError}
          />

          {/* Divider */}
          <div className="relative">
            <div className="absolute inset-0 flex items-center">
              <div className="w-full border-t border-[var(--color-border)]"></div>
            </div>
            <div className="relative flex justify-center text-sm">
              <span className="bg-[var(--color-background-secondary)] px-2 text-[var(--color-text-secondary)]">
                {t('orContinueWith')}
              </span>
            </div>
          </div>
        </>
      )}

      {/* Email/Password Form */}
      <form onSubmit={submit} className="grid gap-6">
        <Input
          id="email"
          type="email"
          label={t('email')}
          value={email}
          onChange={e => {
            setEmail(e.target.value);
            validateField('email', e.target.value);
          }}
          onBlur={() => {
            setTouched(prev => ({ ...prev, email: true }));
            validateField('email', email);
          }}
          placeholder={t('emailPlaceholder')}
          error={touched.email ? errors.email : undefined}
          required
        />
        <div>
          <div className="flex items-center justify-between mb-2">
            <label htmlFor="password" className="block text-sm font-medium text-[var(--color-text-primary)]">
              {t('password')}
            </label>
            <Link href="/forgot-password" className="text-sm font-medium text-[var(--color-agora-green)] hover:underline transition-colors">
              {t('forgotPassword')}
            </Link>
          </div>
          <Input
            id="password"
            type="password"
            value={password}
            onChange={e => {
              setPassword(e.target.value);
              validateField('password', e.target.value);
            }}
            onBlur={() => {
              setTouched(prev => ({ ...prev, password: true }));
              validateField('password', password);
            }}
            placeholder={t('passwordPlaceholder')}
            error={touched.password ? errors.password : undefined}
            required
          />
        </div>
        <Button
          type="submit"
          variant="primary"
          isLoading={loading}
          className="w-full"
        >
          {loading ? t('loggingIn') : t('login')}
        </Button>
      </form>
    </div>
  );
}
