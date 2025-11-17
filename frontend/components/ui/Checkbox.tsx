'use client';

import React from 'react';
import { cn } from '@/lib/utils';

export interface CheckboxProps extends Omit<React.InputHTMLAttributes<HTMLInputElement>, 'type'> {
  label?: string | React.ReactNode;
  error?: string;
  helperText?: string;
  containerClassName?: string;
}

const Checkbox = React.forwardRef<HTMLInputElement, CheckboxProps>(
  ({ label, error, helperText, containerClassName, className, id, ...props }, ref) => {
    const checkboxId = id || `checkbox-${Math.random().toString(36).substr(2, 9)}`;

    return (
      <div className={cn('w-full', containerClassName)}>
        <div className="flex items-start gap-3">
          <input
            ref={ref}
            type="checkbox"
            id={checkboxId}
            className={cn(
              // Base styles
              'mt-1 w-5 h-5 rounded',
              'border-2 border-[var(--color-border)]',
              'bg-[var(--color-background-secondary)]',
              // Checked state
              'checked:bg-[var(--color-agora-green)]',
              'checked:border-[var(--color-agora-green)]',
              // Focus states
              'focus:ring-2 focus:ring-[var(--color-agora-green)]',
              'focus:ring-offset-2 focus:ring-offset-[var(--color-background-secondary)]',
              // Interactive
              'cursor-pointer transition-all',
              // Disabled state
              props.disabled && 'opacity-50 cursor-not-allowed',
              // Error state
              error && 'border-[var(--color-error)]',
              // Custom classes
              className
            )}
            aria-invalid={!!error}
            aria-describedby={
              error ? `${checkboxId}-error` : helperText ? `${checkboxId}-helper` : undefined
            }
            {...props}
          />
          {label && (
            <label
              htmlFor={checkboxId}
              className={cn(
                'text-sm text-[var(--color-text-primary)] cursor-pointer flex-1 leading-relaxed',
                props.disabled && 'cursor-not-allowed opacity-50'
              )}
            >
              {label}
            </label>
          )}
        </div>
        {error && (
          <p id={`${checkboxId}-error`} className="mt-1 ml-8 text-sm text-[var(--color-error)]">
            {error}
          </p>
        )}
        {helperText && !error && (
          <p id={`${checkboxId}-helper`} className="mt-1 ml-8 text-xs text-[var(--color-text-secondary)]">
            {helperText}
          </p>
        )}
      </div>
    );
  }
);

Checkbox.displayName = 'Checkbox';

export default Checkbox;

