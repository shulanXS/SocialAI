import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type { Result } from "@socialai/shared";
import type { ImageListRes, ImageDetailRes, ImageListReq } from "@socialai/shared";
import type { Image as ImageType } from "@socialai/shared";

interface ListResponse {
  images: ImageType[];
  total: number;
  page: number;
  limit: number;
  total_pages: number;
}

export function useImages(params: ImageListReq = {}) {
  const { page = 1, limit = 20, sort = "created_at", search = "" } = params;

  return useQuery({
    queryKey: ["images", { page, limit, sort, search }],
    queryFn: () => {
      const q = new URLSearchParams();
      q.set("page", String(page));
      q.set("limit", String(limit));
      if (sort) q.set("sort", sort);
      if (search) q.set("search", search);
      return api.get<Result<ListResponse>>(`/images?${q.toString()}`);
    },
    select: (res) => res.data!,
  });
}

export function useImageDetail(id: string) {
  return useQuery({
    queryKey: ["images", id],
    queryFn: () => api.get<Result<ImageDetailRes>>(`/images/${id}`),
    select: (res) => res.data!,
    enabled: !!id,
  });
}

export function useImageUpload() {
  const qc = useQueryClient();

  return useMutation({
    mutationFn: async (payload: {
      file: File;
      title: string;
      description?: string;
      is_public?: boolean;
    }) => {
      const formData = new FormData();
      formData.append("file", payload.file);
      formData.append("title", payload.title);
      if (payload.description) formData.append("description", payload.description);
      formData.append("is_public", String(payload.is_public ?? true));
      return api.postFormData<Result<ImageDetailRes>>("/images", formData);
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["images"] });
    },
  });
}

export function useImageDelete() {
  const qc = useQueryClient();

  return useMutation({
    mutationFn: (id: string) =>
      api.delete<Result<{ message: string }>>(`/images/${id}`),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["images"] });
    },
  });
}
