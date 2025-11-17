'use client';

import React from 'react';

export interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'tertiary';
  size?: 'sm' | 'md' | 'lg';
  isLoading?: boolean;
  children: React.ReactNode;
}

export default function Button({
  variant = 'primary',
  size = 'md',
  isLoading = false,
  disabled,
  children,
  className = '',
  ...props
}: ButtonProps) {
  const baseClasses = 'inline-flex items-center justify-center gap-2 font-medium rounded-lg transition-all disabled:opacity-50 disabled:cursor-not-allowed min-h-[44px]';
  
  const variantClasses = {
    primary: 'bg-[var(--color-agora-green)] text-[var(--color-agora-white)] hover:bg-[var(--color-agora-green-dark)] hover:shadow-md active:bg-[#1F8D4F] disabled:bg-[var(--color-border)] disabled:text-[var(--color-text-secondary)]',
    secondary: 'bg-transparent text-[var(--color-agora-green)] border-2 border-[var(--color-agora-green)] hover:bg-[rgba(46,204,113,0.1)] active:bg-[rgba(46,204,113,0.2)]',
    tertiary: 'bg-transparent text-[var(--color-text-primary)] hover:text-[var(--color-agora-green)] hover:underline'
  };

  const sizeClasses = {
    sm: 'px-4 py-2 text-sm min-h-[40px]',
    md: 'px-6 py-3 text-base',
    lg: 'px-8 py-4 text-lg min-h-[48px]'
  };

  const classes = `${baseClasses} ${variantClasses[variant]} ${sizeClasses[size]} ${className}`;

  return (
    <button
      className={classes}
      disabled={disabled || isLoading}
      {...props}
    >
      {isLoading && (
        <svg className="animate-spin h-4 w-4" fill="none" viewBox="0 0 24 24">
          <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
          <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
        </svg>
      )}
      {children}
    </button>
  );
}
