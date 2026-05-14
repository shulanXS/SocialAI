"use client";

import Image from "next/image";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { ArrowLeft, Eye, Calendar, User } from "lucide-react";
import { Navbar } from "@/components/navbar";
import { useImageDetail } from "@/hooks/use-images";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import type { Image as ImageType } from "@socialai/shared";

function formatDate(dateStr: string) {
  return new Date(dateStr).toLocaleDateString(undefined, {
    year: "numeric",
    month: "long",
    day: "numeric",
  });
}

function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / 1024 / 1024).toFixed(2)} MB`;
}

export default function ImageDetailPage() {
  const params = useParams();
  const router = useRouter();
  const id = params.id as string;

  const { data, isLoading, isError } = useImageDetail(id);

  if (isLoading) {
    return (
      <div className="min-h-screen">
        <Navbar />
        <main className="container mx-auto px-4 py-8">
          <div className="flex h-64 items-center justify-center text-muted-foreground">
            Loading...
          </div>
        </main>
      </div>
    );
  }

  if (isError || !data) {
    return (
      <div className="min-h-screen">
        <Navbar />
        <main className="container mx-auto px-4 py-8">
          <div className="flex h-64 flex-col items-center justify-center gap-4 text-center">
            <p className="text-lg text-destructive">Image not found</p>
            <Button asChild>
              <Link href="/">
                <ArrowLeft className="mr-2 h-4 w-4" />
                Back to Gallery
              </Link>
            </Button>
          </div>
        </main>
      </div>
    );
  }

  const img = data as ImageType;

  return (
    <div className="min-h-screen">
      <Navbar />
      <main className="container mx-auto max-w-4xl px-4 py-6">
        <Button
          variant="ghost"
          size="sm"
          onClick={() => router.back()}
          className="mb-4"
        >
          <ArrowLeft className="mr-2 h-4 w-4" />
          Back
        </Button>

        <Card className="overflow-hidden">
          <CardContent className="p-0">
            <div className="relative aspect-video w-full bg-muted">
              <Image
                src={img.url || img.file_path}
                alt={img.title}
                fill
                className="object-contain"
                priority
                sizes="(max-width: 896px) 100vw, 896px"
              />
            </div>
          </CardContent>
        </Card>

        <div className="mt-6 space-y-4">
          <h1 className="text-2xl font-bold">{img.title}</h1>

          {img.description && (
            <p className="text-muted-foreground">{img.description}</p>
          )}

          <div className="flex flex-wrap gap-4 text-sm text-muted-foreground">
            <div className="flex items-center gap-1.5">
              <User className="h-4 w-4" />
              <span>{img.username}</span>
            </div>
            <div className="flex items-center gap-1.5">
              <Calendar className="h-4 w-4" />
              <span>{formatDate(img.created_at)}</span>
            </div>
            <div className="flex items-center gap-1.5">
              <Eye className="h-4 w-4" />
              <span>{img.view_count} views</span>
            </div>
            <div className="flex items-center gap-1.5">
              <span>{formatBytes(img.file_size)}</span>
            </div>
          </div>
        </div>
      </main>
    </div>
  );
}
