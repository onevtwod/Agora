'use client';

import React, { useState, useRef } from 'react';
import { uploadService } from '@/lib/services/upload';
import useToast from '@/hooks/useToast';

interface ImageUploadProps {
  value: string[];
  onChange: (urls: string[]) => void;
  maxImages?: number;
  maxSizeMB?: number;
  className?: string;
}

export default function ImageUpload({
  value = [],
  onChange,
  maxImages = 5,
  maxSizeMB = 5,
  className = '',
}: ImageUploadProps) {
  const { showError, showSuccess } = useToast();
  const [uploading, setUploading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const handleFileSelect = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = Array.from(e.target.files || []);
    if (files.length === 0) return;

    // Validate file count
    if (value.length + files.length > maxImages) {
      setError(`Maximum ${maxImages} images allowed`);
      return;
    }

    // Validate file sizes
    const invalidFiles = files.filter(file => file.size > maxSizeMB * 1024 * 1024);
    if (invalidFiles.length > 0) {
      setError(`Some files exceed ${maxSizeMB}MB limit`);
      return;
    }

    setError(null);
    setUploading(true);

    try {
      const uploadPromises = files.map(file => uploadService.uploadImage(file));
      const results = await Promise.all(uploadPromises);
      const newUrls = results.map(r => r.url);
      onChange([...value, ...newUrls]);
      showSuccess(`${files.length} image${files.length > 1 ? 's' : ''} uploaded successfully`);
    } catch (err) {
      const errorMessage = 'Failed to upload images. Please try again.';
      setError(errorMessage);
      showError(errorMessage);
    } finally {
      setUploading(false);
      if (fileInputRef.current) {
        fileInputRef.current.value = '';
      }
    }
  };

  const handleRemove = (index: number) => {
    const newUrls = value.filter((_, i) => i !== index);
    onChange(newUrls);
  };

  const handleClick = () => {
    fileInputRef.current?.click();
  };

  return (
    <div className={className}>
      <div className="flex flex-wrap gap-4 mb-4">
        {value.map((url, index) => (
          <div key={index} className="relative group">
            <img
              src={url}
              alt={`Upload ${index + 1}`}
              className="w-32 h-32 object-cover rounded-lg border border-[var(--color-border)]"
            />
            <button
              onClick={() => handleRemove(index)}
              className="absolute top-2 right-2 w-6 h-6 bg-[var(--color-error)] text-white rounded-full flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity"
              aria-label="Remove image"
            >
              ×
            </button>
          </div>
        ))}

        {value.length < maxImages && (
          <button
            type="button"
            onClick={handleClick}
            disabled={uploading}
            className="w-32 h-32 border-2 border-dashed border-[var(--color-border)] rounded-lg flex flex-col items-center justify-center hover:border-[var(--color-agora-green)] transition-colors disabled:opacity-50"
          >
            {uploading ? (
              <>
                <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-[var(--color-agora-green)] mb-2"></div>
                <span className="text-xs text-[var(--color-text-secondary)]">Uploading...</span>
              </>
            ) : (
              <>
                <svg className="w-8 h-8 text-[var(--color-text-secondary)] mb-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
                </svg>
                <span className="text-xs text-[var(--color-text-secondary)]">Add Image</span>
              </>
            )}
          </button>
        )}
      </div>

      <input
        ref={fileInputRef}
        type="file"
        accept="image/*"
        multiple
        onChange={handleFileSelect}
        className="hidden"
      />

      {error && (
        <p className="text-sm text-[var(--color-error)] mb-2">{error}</p>
      )}

      <p className="text-xs text-[var(--color-text-secondary)]">
        {value.length}/{maxImages} images • Max {maxSizeMB}MB per image
      </p>
    </div>
  );
}

