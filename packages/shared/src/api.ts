// ========== API Paths & HTTP Status ==========

export const API_BASE = "/api/v1";

export const API_PATHS = {
  // Auth
  AUTH_REGISTER: `${API_BASE}/auth/register`,
  AUTH_LOGIN: `${API_BASE}/auth/login`,
  AUTH_REFRESH: `${API_BASE}/auth/refresh`,
  AUTH_LOGOUT: `${API_BASE}/auth/logout`,
  AUTH_LOGOUT_ALL: `${API_BASE}/auth/logout/all`,

  // Images
  IMAGES: `${API_BASE}/images`,
  IMAGE_DETAIL: (id: string) => `${API_BASE}/images/${id}`,

  // Health
  HEALTH: `${API_BASE}/health`,
} as const;

export const HTTP_STATUS = {
  OK: 200,
  CREATED: 201,
  BAD_REQUEST: 400,
  UNAUTHORIZED: 401,
  FORBIDDEN: 403,
  NOT_FOUND: 404,
  CONFLICT: 409,
  TOO_MANY_REQUESTS: 429,
  INTERNAL_SERVER_ERROR: 500,
} as const;
