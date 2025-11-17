import api from '../api';

export interface UploadResponse {
  url: string;
  filename: string;
  size: number;
}

export const uploadService = {
  // Upload single image
  async uploadImage(file: File): Promise<UploadResponse> {
    const formData = new FormData();
    formData.append('file', file);
    formData.append('type', 'image');

    return api.post<UploadResponse>('/api/upload/image', formData);
  },

  // Upload multiple images
  async uploadImages(files: File[]): Promise<UploadResponse[]> {
    const formData = new FormData();
    files.forEach((file) => {
      formData.append('files', file);
    });
    formData.append('type', 'image');

    return api.post<UploadResponse[]>('/api/upload/images', formData);
  },

  // Delete uploaded image
  async deleteImage(url: string): Promise<void> {
    return api.delete('/api/upload/image', { url });
  },
};

