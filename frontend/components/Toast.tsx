'use client';

import React, { useEffect, useState } from 'react';
import { Toast as ToastType } from '@/contexts/ToastContext';

interface ToastProps {
  toast: ToastType;
  onRemove: (id: string) => void;
}

export default function Toast({ toast, onRemove }: ToastProps) {
  const [isExiting, setIsExiting] = useState(false);

  const handleClose = React.useCallback(() => {
    setIsExiting(true);
    setTimeout(() => {
      onRemove(toast.id);
    }, 300); // Match animation duration
  }, [toast.id, onRemove]);

  useEffect(() => {
    if (toast.duration && toast.duration > 0) {
      const timer = setTimeout(() => {
        handleClose();
      }, toast.duration);

      return () => clearTimeout(timer);
    }
  }, [toast.duration, handleClose]);

  const getIcon = () => {
    switch (toast.type) {
      case 'success':
        // White circle with checkmark
        return (
          <div className="w-5 h-5 rounded-full bg-white/20 flex items-center justify-center flex-shrink-0">
            <svg className="w-3.5 h-3.5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24" strokeWidth={3}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M5 13l4 4L19 7" />
            </svg>
          </div>
        );
      case 'error':
        // White triangle with exclamation mark (outlined for visibility)
        return (
          <div className="w-5 h-5 flex items-center justify-center flex-shrink-0">
            <svg className="w-5 h-5 text-white" viewBox="0 0 24 24" fill="none">
              <path d="M12 2L1 21h22L12 2z" stroke="white" strokeWidth="1.5" fill="white" fillOpacity="0.2"/>
              <path d="M12 9v3" stroke="white" strokeWidth="2" strokeLinecap="round"/>
              <circle cx="12" cy="16.5" r="1" fill="white"/>
            </svg>
          </div>
        );
      case 'info':
        // White circle with lowercase 'i'
        return (
          <div className="w-5 h-5 rounded-full bg-white/20 flex items-center justify-center flex-shrink-0">
            <span className="text-white text-xs font-bold leading-none">i</span>
          </div>
        );
      case 'warning':
        // White triangle with exclamation mark (outlined for visibility)
        return (
          <div className="w-5 h-5 flex items-center justify-center flex-shrink-0">
            <svg className="w-5 h-5 text-white" viewBox="0 0 24 24" fill="none">
              <path d="M12 2L1 21h22L12 2z" stroke="white" strokeWidth="1.5" fill="white" fillOpacity="0.2"/>
              <path d="M12 9v3" stroke="white" strokeWidth="2" strokeLinecap="round"/>
              <circle cx="12" cy="16.5" r="1" fill="white"/>
            </svg>
          </div>
        );
      default:
        return null;
    }
  };

  const getBackgroundColor = () => {
    switch (toast.type) {
      case 'success':
        return 'bg-[#10B981]'; // Vibrant green
      case 'error':
        return 'bg-[#EF4444]'; // Bright red
      case 'warning':
        return 'bg-[#F59E0B]'; // Amber/orange
      case 'info':
        return 'bg-[#3B82F6]'; // Bright blue
      default:
        return 'bg-[#2D3748]'; // Dark gray (default)
    }
  };

  return (
    <div
      className={`${getBackgroundColor()} pointer-events-auto flex items-center gap-3 px-4 py-3 rounded-lg transition-all duration-300 shadow-lg text-white ${
        isExiting ? 'opacity-0 translate-x-full' : 'opacity-100 translate-x-0'
      }`}
      role="alert"
    >
      {/* Icon on the left - show for all types except default */}
      {toast.type !== 'default' && (
        <div className="flex-shrink-0">
          {getIcon()}
        </div>
      )}

      {/* Message text - centered in available space */}
      <div className="flex-1 min-w-0 text-white flex items-center justify-center">
        <p className="text-sm font-medium leading-relaxed">
          {toast.message}
        </p>
      </div>

      {/* Separator line - vertical white line */}
      <div className="w-px h-6 bg-white flex-shrink-0" />

      {/* Close button */}
      <button
        onClick={handleClose}
        className="flex-shrink-0 text-white hover:text-white/80 transition-colors p-1 -m-1"
        aria-label="Close notification"
      >
        <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" strokeWidth={2}>
          <path strokeLinecap="round" strokeLinejoin="round" d="M6 18L18 6M6 6l12 12" />
        </svg>
      </button>
    </div>
  );
}

