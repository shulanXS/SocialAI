// ========== Image Types ==========

export type SortField = "created_at" | "view_count";

export interface Image {
  id: string;
  user_id: string;
  username: string;
  title: string;
  description: string | null;
  original_name: string;
  filename: string;
  file_path: string;
  file_size: number;
  content_type: string;
  view_count: number;
  is_public: boolean;
  created_at: string;
  url?: string;
}

// Request types
export interface ImageListReq {
  page?: number;
  limit?: number;
  sort?: SortField;
  search?: string;
}

export interface ImageUploadReq {
  file: File;
  title: string;
  description?: string;
  is_public?: boolean;
}

// Response types
export interface ImageListRes {
  images: Image[];
  total: number;
  page: number;
  limit: number;
  total_pages: number;
}

export interface ImageDetailRes extends Image {}

export const ALLOWED_IMAGE_TYPES = [
  "image/jpeg",
  "image/png",
  "image/gif",
  "image/webp",
] as const;

export const MAX_IMAGE_SIZE = 10 * 1024 * 1024; // 10MB

export const DEFAULT_PAGE_SIZE = 20;
export const MAX_PAGE_SIZE = 100;
