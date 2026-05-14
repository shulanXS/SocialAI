// ========== Unified API Response Wrapper ==========

export interface Result<T = unknown> {
  code: number;
  data: T | null;
  message: string;
}

export interface PaginatedResult<T = unknown> {
  code: number;
  data: PaginatedData<T> | null;
  message: string;
}

export interface PaginatedData<T = unknown> {
  items: T[];
  total: number;
  page: number;
  limit: number;
  total_pages: number;
}

export function isResult<T>(obj: unknown): obj is Result<T> {
  return (
    typeof obj === "object" &&
    obj !== null &&
    "code" in obj &&
    "data" in obj &&
    "message" in obj
  );
}

export function isPaginatedResult<T>(obj: unknown): obj is PaginatedResult<T> {
  return (
    typeof obj === "object" &&
    obj !== null &&
    "code" in obj &&
    "data" in obj &&
    Array.isArray((obj as PaginatedResult<T>).data?.items)
  );
}
