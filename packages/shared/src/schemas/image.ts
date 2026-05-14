import { z } from "zod";

export const ImageUploadSchema = z.object({
  title: z.string().min(1, "Title is required").max(255, "Title must be at most 255 characters"),
  description: z.string().max(1000, "Description must be at most 1000 characters").optional(),
  is_public: z.boolean().default(true),
});

export const ImageListQuerySchema = z.object({
  page: z.coerce.number().int().positive().default(1),
  limit: z.coerce.number().int().positive().max(100).default(20),
  sort: z.enum(["created_at", "view_count"]).default("created_at"),
  order: z.enum(["asc", "desc"]).default("desc"),
  search: z.string().default(""),
});

export type ImageUploadInput = z.infer<typeof ImageUploadSchema>;
export type ImageListQueryInput = z.infer<typeof ImageListQuerySchema>;
