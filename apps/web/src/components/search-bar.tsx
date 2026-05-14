"use client";

import { Search, ChevronDown } from "lucide-react";
import { Input } from "@/components/ui/input";
import type { SortField } from "@socialai/shared";

export interface SortOption {
  label: string;
  value: SortField;
}

export const SORT_OPTIONS: SortOption[] = [
  { label: "Newest", value: "created_at" },
  { label: "Most Viewed", value: "view_count" },
];

interface SearchBarProps {
  searchValue: string;
  sortValue: SortField;
  onSearchChange: (value: string) => void;
  onSortChange: (value: SortField) => void;
  placeholder?: string;
}

export function SearchBar({
  searchValue,
  sortValue,
  onSearchChange,
  onSortChange,
  placeholder = "Search images...",
}: SearchBarProps) {
  return (
    <div className="flex w-full items-center gap-2 max-w-2xl">
      <div className="relative flex-1">
        <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          value={searchValue}
          onChange={(e) => onSearchChange(e.target.value)}
          placeholder={placeholder}
          className="pl-9"
        />
      </div>
      <div className="relative">
        <select
          value={sortValue}
          onChange={(e) => onSortChange(e.target.value as SortField)}
          className="h-10 appearance-none rounded-md border border-input bg-background px-3 pr-8 text-sm ring-offset-background focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2"
        >
          {SORT_OPTIONS.map((opt) => (
            <option key={opt.value} value={opt.value}>
              {opt.label}
            </option>
          ))}
        </select>
        <ChevronDown className="pointer-events-none absolute right-2 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
      </div>
    </div>
  );
}
