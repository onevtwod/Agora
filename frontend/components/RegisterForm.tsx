'use client';

import React, { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useRouter, useParams } from 'next/navigation';
import Link from 'next/link';
import { z } from 'zod';
import api from '@/lib/api';
import { getGoogleOAuthConfig } from '@/lib/google-oauth';
import useToast from '../hooks/useToast';
import { registerStep1Schema, registerStep2Schema, registerStep3Schema } from '@/lib/validation/auth';
import Button from './CustomButton';
import Input from './ui/Input';
import Select from './ui/Select';
import Checkbox from './ui/Checkbox';
import Stepper, { Step } from './Stepper';

const MONTHS = [
  'January', 'February', 'March', 'April', 'May', 'June',
  'July', 'August', 'September', 'October', 'November', 'December'
];

const DAYS = Array.from({ length: 31 }, (_, i) => i + 1);
const CURRENT_YEAR = new Date().getFullYear();
const YEARS = Array.from({ length: 120 }, (_, i) => CURRENT_YEAR - i);

export default function RegisterForm() {
  const t = useTranslations('auth');
  const { showError, showSuccess } = useToast();
  const router = useRouter();
  const params = useParams();
  const locale = (params?.locale as string) || 'en';

  const [currentStep, setCurrentStep] = useState(1);
  const [username, setUsername] = useState('');
  const [useEmail, setUseEmail] = useState(false);
  const [email, setEmail] = useState('');
  const [countryCode, setCountryCode] = useState('+1');
  const [phone, setPhone] = useState('');
  const [birthMonth, setBirthMonth] = useState('');
  const [birthDay, setBirthDay] = useState('');
  const [birthYear, setBirthYear] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [acceptedTerms, setAcceptedTerms] = useState(false);
  const [errors, setErrors] = useState<Record<string, string | undefined>>({});
  const [touched, setTouched] = useState<Record<string, boolean>>({});
  const [loading, setLoading] = useState(false);

  const validateStep1 = (): boolean => {
    setTouched(prev => ({
      ...prev,
      username: true,
      email: useEmail,
      phone: !useEmail,
      birthMonth: true,
      birthDay: true,
      birthYear: true,
    }));

    try {
      const data = {
        username,
        email: useEmail ? email : undefined,
        phone: !useEmail ? phone.replace(/\D/g, '') : undefined,
        birthMonth,
        birthDay,
        birthYear,
      };
      
      registerStep1Schema.parse(data);
      setErrors({});
      return true;
    } catch (error) {
      if (error instanceof z.ZodError) {
        const fieldErrors: Record<string, string> = {};
        error.issues.forEach((issue) => {
          const field = issue.path[0] as string;
          if (field) {
            fieldErrors[field] = issue.message;
    }
        });
        setErrors(fieldErrors);
        showError('Please fix the errors in the form');
      }
      return false;
    }
  };

  const validateStep2 = (): boolean => {
    setTouched(prev => ({
      ...prev,
      email: true,
      password: true,
      confirmPassword: true,
    }));

    try {
      registerStep2Schema.parse({ email, password, confirmPassword });
      setErrors({});
      return true;
    } catch (error) {
      if (error instanceof z.ZodError) {
        const fieldErrors: Record<string, string> = {};
        error.issues.forEach((issue) => {
          const field = issue.path[0] as string;
          if (field) {
            fieldErrors[field] = issue.message;
          }
        });
        setErrors(fieldErrors);
        showError('Please fix the errors in the form');
      }
      return false;
    }
  };

  const validateStep3 = (): boolean => {
    setTouched(prev => ({ ...prev, acceptedTerms: true }));

    try {
      registerStep3Schema.parse({ acceptedTerms });
      setErrors({});
      return true;
    } catch (error) {
      if (error instanceof z.ZodError) {
        const fieldErrors: Record<string, string> = {};
        error.issues.forEach((issue) => {
          const field = issue.path[0] as string;
          if (field) {
            fieldErrors[field] = issue.message;
          }
        });
        setErrors(fieldErrors);
        showError('Please accept the terms and conditions');
      }
      return false;
    }
  };

  const handleStepChange = (step: number) => {
    setCurrentStep(step);
    setErrors({});
  };


  const handleSubmit = async () => {
    if (!validateStep3()) return;

    setLoading(true);
    setErrors({});

    try {
      const birthDate = `${birthYear}-${String(MONTHS.indexOf(birthMonth) + 1).padStart(2, '0')}-${String(birthDay).padStart(2, '0')}`;
      
      const registrationData: {
        name: string;
        email?: string;
        phone?: string;
        password: string;
        dateOfBirth?: string;
      } = {
        name: username,
        password,
        dateOfBirth: birthDate,
      };

      // Always include email (required by backend)
      if (useEmail || email.trim()) {
        registrationData.email = email;
      }
      // Include phone if provided
      if (!useEmail && phone.trim()) {
        registrationData.phone = `${countryCode}${phone}`;
      }

      const res = await api.post<{ token?: string }>('/auth/register', registrationData);

      if (res?.token) {
        // Registration successful, redirect to login or home
        showSuccess('Registration successful! Redirecting to login...');
        setTimeout(() => {
        router.push(`/${locale}/login`);
        }, 1000);
      } else {
        const errorMessage = t('registerError');
        showError(errorMessage);
      }
    } catch (err: unknown) {
      if (err instanceof z.ZodError) {
        // Should not happen here, but handle it
        showError('Invalid form data. Please check your inputs.');
      } else {
        const errorMessage = t('registerError');
        showError(errorMessage);
      }
    } finally {
      setLoading(false);
    }
  };

  const renderStep1 = () => (
    <div className="space-y-6 py-4">
      <Input
          id="username"
          type="text"
        label={t('username')}
          value={username}
          onChange={(e) => {
            setUsername(e.target.value);
          setErrors(prev => {
            const { username, ...rest } = prev;
            return rest;
          });
          }}
        onBlur={() => setTouched(prev => ({ ...prev, username: true }))}
          placeholder={t('usernamePlaceholder')}
        error={touched.username ? errors.username : undefined}
          required
        />

      {useEmail ? (
        <div>
          <Input
            id="email"
            type="email"
            label={t('email')}
            value={email}
            onChange={(e) => {
              setEmail(e.target.value);
              setErrors(prev => {
                const { email, ...rest } = prev;
                return rest;
              });
            }}
            onBlur={() => setTouched(prev => ({ ...prev, email: true }))}
            placeholder={t('emailPlaceholder')}
            error={touched.email && !useEmail ? errors.email : undefined}
            required
          />
          <button
            type="button"
            onClick={() => {
              setUseEmail(false);
              setEmail('');
              setErrors(prev => {
                const { email, ...rest } = prev;
                return rest;
              });
            }}
            className="mt-3 text-sm font-medium text-[var(--color-agora-green)] hover:underline transition-colors"
          >
            {t('usePhoneInstead')}
          </button>
        </div>
      ) : (
        <div>
          <label htmlFor="phone" className="block text-sm font-medium text-[var(--color-text-primary)] mb-3">
            {t('phoneNumber')}
          </label>
          <div className="flex gap-3">
            <div className="relative flex items-center gap-2 min-w-[120px]">
              <span className="text-xl absolute left-4 z-10">🇺🇸</span>
              <Select
                value={countryCode}
                onChange={(e) => {
                  setCountryCode(e.target.value);
                  setErrors({});
                }}
                containerClassName="flex-1"
                className="pl-10"
              >
                <option value="+1">+1</option>
                <option value="+44">+44</option>
                <option value="+86">+86</option>
                <option value="+91">+91</option>
              </Select>
            </div>
            <Input
              id="phone"
              type="tel"
              value={phone}
              onChange={(e) => {
                setPhone(e.target.value.replace(/\D/g, ''));
                setErrors(prev => {
                  const { phone, ...rest } = prev;
                  return rest;
                });
              }}
              onBlur={() => setTouched(prev => ({ ...prev, phone: true }))}
              placeholder={t('phonePlaceholder')}
              error={touched.phone ? errors.phone : undefined}
              required
              containerClassName="flex-1"
            />
          </div>
          <button
            type="button"
            onClick={() => {
              setUseEmail(true);
              setPhone('');
              setErrors(prev => ({ ...prev, phone: '' }));
            }}
            className="mt-3 text-sm font-medium text-[var(--color-agora-green)] hover:underline transition-colors"
          >
            {t('useEmailInstead')}
          </button>
        </div>
      )}

      <div>
        <label className="block text-sm font-medium text-[var(--color-text-primary)] mb-3">
          {t('dateOfBirth')}
        </label>
        <div className="grid grid-cols-3 gap-3">
          <Select
            value={birthMonth}
            onChange={(e) => {
              setBirthMonth(e.target.value);
            }}
            required
          >
            <option value="" className="text-[var(--color-text-secondary)]">{t('month')}</option>
            {MONTHS.map((month) => (
              <option key={month} value={month}>
                {month}
              </option>
            ))}
          </Select>
          <Select
            value={birthDay}
            onChange={(e) => {
              setBirthDay(e.target.value);
            }}
            required
          >
            <option value="" className="text-[var(--color-text-secondary)]">{t('date')}</option>
            {DAYS.map((day) => (
              <option key={day} value={day}>
                {day}
              </option>
            ))}
          </Select>
          <Select
            value={birthYear}
            onChange={(e) => {
              setBirthYear(e.target.value);
            }}
            required
          >
            <option value="" className="text-[var(--color-text-secondary)]">{t('year')}</option>
            {YEARS.map((year) => (
              <option key={year} value={year}>
                {year}
              </option>
            ))}
          </Select>
        </div>
      </div>
    </div>
  );

  const renderStep2 = () => (
    <div className="space-y-6 py-4">
      {/* Show email field if phone was selected in step 1 */}
      {!useEmail && (
        <Input
            id="email-step2"
            type="email"
          label={t('email')}
            value={email}
            onChange={(e) => {
              setEmail(e.target.value);
            setErrors(prev => {
              const { email, ...rest } = prev;
              return rest;
            });
            }}
          onBlur={() => setTouched(prev => ({ ...prev, email: true }))}
            placeholder={t('emailPlaceholder')}
          error={touched.email && !useEmail ? errors.email : undefined}
            required
          helperText={t('emailForAccount')}
        />
      )}

      <Input
          id="password"
          type="password"
        label={t('password')}
          value={password}
          onChange={(e) => {
            setPassword(e.target.value);
          setErrors(prev => {
            const { password, confirmPassword, ...rest } = prev;
            return rest;
          });
          }}
        onBlur={() => setTouched(prev => ({ ...prev, password: true }))}
          placeholder={t('passwordPlaceholder')}
        error={touched.password ? errors.password : undefined}
          required
          minLength={8}
        helperText={t('passwordHint')}
      />

      <Input
          id="confirmPassword"
          type="password"
        label={t('confirmPassword')}
          value={confirmPassword}
          onChange={(e) => {
            setConfirmPassword(e.target.value);
          setErrors(prev => {
            const { confirmPassword, ...rest } = prev;
            return rest;
          });
          }}
        onBlur={() => setTouched(prev => ({ ...prev, confirmPassword: true }))}
          placeholder={t('confirmPasswordPlaceholder')}
        error={touched.confirmPassword ? errors.confirmPassword : undefined}
          required
          minLength={8}
        />
    </div>
  );

  const renderStep3 = () => (
    <div className="space-y-6 py-4">
      <div className="text-center py-6">
        <div className="mx-auto w-20 h-20 rounded-full bg-[var(--color-agora-green)]/10 flex items-center justify-center mb-6">
          <svg className="w-10 h-10 text-[var(--color-agora-green)]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
        </div>
        <h3 className="text-2xl font-bold text-[var(--color-text-primary)] mb-3">
          {t('almostDone')}
        </h3>
        <p className="text-sm text-[var(--color-text-secondary)] max-w-sm mx-auto">
          {t('reviewAndAccept')}
        </p>
      </div>

      <div className="space-y-4 pt-4">
        <div className="p-4 rounded-lg border border-[var(--color-border)] bg-[var(--color-background-secondary)] hover:border-[var(--color-agora-green)] transition-colors">
          <Checkbox
            id="terms"
            checked={acceptedTerms}
            onChange={(e) => {
              setAcceptedTerms(e.target.checked);
              setErrors(prev => {
                const { acceptedTerms, ...rest } = prev;
                return rest;
              });
            }}
            error={touched.acceptedTerms ? errors.acceptedTerms : undefined}
            required
            label={
              <>
            {t('acceptTerms')}{' '}
            <Link href={`/${locale}/terms`} className="text-[var(--color-agora-green)] hover:underline font-medium">
              {t('termsAndConditions')}
            </Link>
            {' '}{t('and')}{' '}
            <Link href={`/${locale}/privacy`} className="text-[var(--color-agora-green)] hover:underline font-medium">
              {t('privacyPolicy')}
            </Link>
              </>
            }
          />
        </div>
      </div>
    </div>
  );

  // Custom render for step indicators with Agora colors
  const renderStepIndicator = ({
    step,
    currentStep,
    onStepClick
  }: {
    step: number;
    currentStep: number;
    onStepClick: (clicked: number) => void;
  }) => {
    const status = currentStep === step ? 'active' : currentStep < step ? 'inactive' : 'complete';

  return (
      <div
        onClick={() => onStepClick(step)}
        className={`relative cursor-pointer h-8 w-8 flex items-center justify-center rounded-full font-semibold transition-all duration-300 ${
          status === 'active'
            ? 'bg-[var(--color-agora-green)]'
            : status === 'complete'
            ? 'bg-[var(--color-agora-green)]'
            : 'bg-[var(--color-border)]'
        }`}
          >
        {status === 'complete' ? (
          <svg className="h-4 w-4 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2.5} d="M5 13l4 4L19 7" />
            </svg>
        ) : status === 'active' ? (
          <div className="h-3 w-3 rounded-full bg-white" />
        ) : (
          <span className={`text-sm ${status === 'inactive' ? 'text-[var(--color-text-secondary)]' : 'text-white'}`}>
            {step}
          </span>
        )}
      </div>
    );
  };

  return (
    <div className="w-full">
      <Stepper
        initialStep={1}
        onStepChange={handleStepChange}
        onFinalStepCompleted={handleSubmit}
        backButtonText={t('back')}
        nextButtonText={t('next')}
        stepCircleContainerClassName="bg-[var(--color-background-primary)] border-[var(--color-border)]"
        stepContainerClassName="bg-[var(--color-background-primary)]"
        contentClassName="bg-[var(--color-background-primary)]"
        footerClassName="bg-[var(--color-background-primary)]"
        renderStepIndicator={renderStepIndicator}
        backButtonProps={{
          onClick: (e) => {
            e.preventDefault();
            setErrors({});
          },
          className: "text-[var(--color-text-secondary)] hover:text-[var(--color-agora-green)]"
        }}
        nextButtonProps={{
          onClick: (e) => {
            if (currentStep === 1) {
              if (!validateStep1()) {
                e.preventDefault();
                e.stopPropagation();
                return;
              }
            } else if (currentStep === 2) {
              if (!validateStep2()) {
                e.preventDefault();
                e.stopPropagation();
                return;
              }
            }
            // Allow default behavior to proceed to next step
          },
          disabled: loading || (currentStep === 3 && (!acceptedTerms || Object.keys(errors).length > 0)),
          children: currentStep === 3
            ? (loading ? t('registering') : t('register'))
            : undefined
        }}
      >
        <Step>
          {renderStep1()}
        </Step>
        <Step>
          {renderStep2()}
        </Step>
        <Step>
          {renderStep3()}
        </Step>
      </Stepper>
    </div>
  );
}
