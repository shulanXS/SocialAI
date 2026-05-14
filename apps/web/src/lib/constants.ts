export const SITE_NAME = "SocialAI Gallery";

export const IMAGE_PAGE_SIZE = 20;
export const MAX_IMAGE_SIZE_MB = 10;
export const ALLOWED_IMAGE_TYPES = [
  "image/jpeg",
  "image/png",
  "image/gif",
  "image/webp",
];

export const DEFAULT_SORT_FIELD = "created_at";
export const DEFAULT_SORT_ORDER = "desc" as const;

export const API_BASE = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1";
export const API_UPLOADS_URL = `${API_BASE.replace("/api/v1", "")}/uploads`;
