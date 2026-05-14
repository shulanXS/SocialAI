"use client";

import { useCallback, useEffect, useRef } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { ImageGrid } from "@/components/image-card";
import { SearchBar } from "@/components/search-bar";
import { Pagination } from "@/components/pagination";
import { useImages } from "@/hooks/use-images";
import { IMAGE_PAGE_SIZE } from "@/lib/constants";
import type { SortField } from "@socialai/shared";

const DEFAULT_SORT: SortField = "created_at";

export default function HomePageClient() {
  const router = useRouter();
  const searchParams = useSearchParams();

  const page = Number(searchParams.get("page") ?? "1");
  const search = searchParams.get("search") ?? "";
  const sort = (searchParams.get("sort") as SortField) || DEFAULT_SORT;

  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const { data, isLoading, isError } = useImages({
    page,
    limit: IMAGE_PAGE_SIZE,
    sort,
    search,
  });

  const updateParams = useCallback(
    (updates: Record<string, string | null>) => {
      const params = new URLSearchParams(searchParams.toString());
      for (const [key, value] of Object.entries(updates)) {
        if (value === null || value === "" || value === DEFAULT_SORT) {
          params.delete(key);
        } else {
          params.set(key, value);
        }
      }
      const query = params.toString();
      router.push(query ? `/?${query}` : "/", { scroll: false });
    },
    [router, searchParams]
  );

  const handleSearchChange = useCallback(
    (value: string) => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
      debounceRef.current = setTimeout(() => {
        updateParams({ search: value, page: null });
      }, 350);
    },
    [updateParams]
  );

  const handleSortChange = useCallback(
    (value: SortField) => {
      updateParams({ sort: value, page: null });
    },
    [updateParams]
  );

  const handlePageChange = useCallback(
    (p: number) => {
      updateParams({ page: String(p) });
      window.scrollTo({ top: 0, behavior: "smooth" });
    },
    [updateParams]
  );

  useEffect(() => {
    return () => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
    };
  }, []);

  const totalPages = data?.total_pages ?? 1;

  return (
    <>
      <div className="mb-6 flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <SearchBar
          searchValue={search}
          sortValue={sort}
          onSearchChange={handleSearchChange}
          onSortChange={handleSortChange}
        />
      </div>

      {isLoading && (
        <div className="flex h-64 items-center justify-center text-muted-foreground">
          Loading...
        </div>
      )}

      {isError && (
        <div className="flex h-64 items-center justify-center text-destructive">
          Failed to load images. Is the API server running?
        </div>
      )}

      {!isLoading && !isError && (
        <>
          <ImageGrid images={data?.images ?? []} />
          <Pagination
            page={page}
            totalPages={totalPages}
            onPageChange={handlePageChange}
          />
        </>
      )}
    </>
  );
}
