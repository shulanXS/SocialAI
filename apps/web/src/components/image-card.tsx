"use client";

import Link from "next/link";
import Image from "next/image";
import { Eye } from "lucide-react";
import { Card, CardContent, CardFooter } from "@/components/ui/card";
import type { Image as ImageType } from "@socialai/shared";

interface ImageCardProps {
  image: ImageType;
}

export function ImageGrid({ images }: { images: ImageType[] }) {
  if (images.length === 0) {
    return (
      <div className="flex h-64 items-center justify-center text-muted-foreground">
        No images found. Be the first to upload!
      </div>
    );
  }

  return (
    <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
      {images.map((image) => (
        <ImageCard key={image.id} image={image} />
      ))}
    </div>
  );
}

export function ImageCard({ image }: ImageCardProps) {
  return (
    <Card className="overflow-hidden transition-shadow hover:shadow-md">
      <CardContent className="p-0">
        <Link
          href={`/images/${image.id}`}
          className="block relative aspect-square overflow-hidden bg-muted"
        >
          <Image
            src={image.url || image.file_path}
            alt={image.title}
            fill
            className="object-cover transition-transform hover:scale-105"
            sizes="(max-width: 640px) 50vw, (max-width: 1024px) 33vw, 25vw"
          />
        </Link>
      </CardContent>
      <CardFooter className="flex items-center justify-between p-3 text-xs text-muted-foreground">
        <span className="truncate font-medium text-foreground">{image.title}</span>
        <div className="flex items-center gap-1">
          <Eye className="h-3 w-3" />
          <span>{image.view_count}</span>
        </div>
      </CardFooter>
    </Card>
  );
}
