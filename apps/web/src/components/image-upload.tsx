"use client";

import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import Image from "next/image";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { Upload, X, ImageIcon, AlertCircle, CheckCircle } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useImageUpload } from "@/hooks/use-images";
import { ALLOWED_IMAGE_TYPES, MAX_IMAGE_SIZE_MB } from "@/lib/constants";

const schema = z.object({
  title: z.string().min(1, "Title is required").max(255),
  description: z.string().max(1000).optional(),
  is_public: z.boolean().default(true),
  file: z
    .instanceof(File, { message: "Please select an image file" })
    .refine((f) => ALLOWED_IMAGE_TYPES.includes(f.type), "Only jpeg, png, gif, webp allowed")
    .refine((f) => f.size <= MAX_IMAGE_SIZE_MB * 1024 * 1024, `Max size is ${MAX_IMAGE_SIZE_MB}MB`),
});

type FormValues = z.infer<typeof schema>;

export function ImageUploadForm() {
  const router = useRouter();
  const upload = useImageUpload();
  const [preview, setPreview] = useState<string | null>(null);
  const [isDragging, setIsDragging] = useState(false);

  const {
    register,
    handleSubmit,
    watch,
    reset,
    setValue,
    formState: { errors },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { is_public: true },
  });

  const file = watch("file");
  const isPublic = watch("is_public");

  const handleFile = useCallback((f: File) => {
    setValue("file", f);
    const url = URL.createObjectURL(f);
    setPreview(url);
  }, [setValue]);

  const clearFile = useCallback(() => {
    setValue("file", undefined as unknown as File);
    if (preview) URL.revokeObjectURL(preview);
    setPreview(null);
  }, [setValue, preview]);

  const onDrop = useCallback(
    (e: React.DragEvent) => {
      e.preventDefault();
      setIsDragging(false);
      const f = e.dataTransfer.files[0];
      if (f && ALLOWED_IMAGE_TYPES.includes(f.type)) {
        handleFile(f);
      }
    },
    [handleFile]
  );

  const onSubmit = useCallback(
    async (data: FormValues) => {
      try {
        const result = await upload.mutateAsync({
          file: data.file,
          title: data.title,
          description: data.description,
          is_public: data.is_public,
        });
        reset();
        if (preview) URL.revokeObjectURL(preview);
        setPreview(null);
        router.push(`/images/${result.data!.id}`);
      } catch {
        // Error handled by mutation state
      }
    },
    [upload, reset, router, preview]
  );

  useEffect(() => {
    return () => {
      if (preview) URL.revokeObjectURL(preview);
    };
  }, [preview]);

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-5">
      {/* Drop zone */}
      <div className="space-y-2">
        <label className="block text-sm font-medium">Image File</label>

        {preview ? (
          <div className="relative overflow-hidden rounded-lg border">
            <div className="relative aspect-video w-full bg-muted">
              <Image
                src={preview}
                alt="Preview"
                fill
                className="object-contain"
                sizes="(max-width: 640px) 100vw, 512px"
              />
            </div>
            <button
              type="button"
              onClick={clearFile}
              className="absolute right-2 top-2 flex h-8 w-8 items-center justify-center rounded-full bg-black/60 text-white hover:bg-black/80 transition-colors"
            >
              <X className="h-4 w-4" />
            </button>
            <div className="border-t px-4 py-3 text-sm text-muted-foreground">
              {(file!.size / 1024 / 1024).toFixed(2)} MB — {file!.type}
            </div>
          </div>
        ) : (
          <label
            htmlFor="file-input"
            onDragOver={(e) => { e.preventDefault(); setIsDragging(true); }}
            onDragLeave={() => setIsDragging(false)}
            onDrop={onDrop}
            className={`flex cursor-pointer flex-col items-center justify-center rounded-lg border-2 border-dashed p-8 text-center transition-colors ${
              isDragging
                ? "border-primary bg-primary/5"
                : "border-muted-foreground/25 hover:border-muted-foreground/50"
            }`}
          >
            <div className="flex h-12 w-12 items-center justify-center rounded-full bg-muted">
              {isDragging ? (
                <ImageIcon className="h-6 w-6 text-primary" />
              ) : (
                <Upload className="h-6 w-6 text-muted-foreground" />
              )}
            </div>
            <p className="mt-3 text-sm font-medium">
              {isDragging ? "Drop your image here" : "Drag & drop or click to upload"}
            </p>
            <p className="mt-1 text-xs text-muted-foreground">
              JPEG, PNG, GIF, WebP up to {MAX_IMAGE_SIZE_MB}MB
            </p>
            <input
              id="file-input"
              type="file"
              accept={ALLOWED_IMAGE_TYPES.join(",")}
              className="hidden"
              onChange={(e) => {
                const f = e.target.files?.[0];
                if (f) handleFile(f);
              }}
            />
          </label>
        )}
        {errors.file && (
          <p className="flex items-center gap-1 text-sm text-destructive">
            <AlertCircle className="h-3 w-3" />
            {errors.file.message}
          </p>
        )}
      </div>

      {/* Title */}
      <div className="space-y-2">
        <label className="text-sm font-medium">Title</label>
        <Input {...register("title")} placeholder="Give your image a title" />
        {errors.title && (
          <p className="flex items-center gap-1 text-sm text-destructive">
            <AlertCircle className="h-3 w-3" />
            {errors.title.message}
          </p>
        )}
      </div>

      {/* Description */}
      <div className="space-y-2">
        <label className="text-sm font-medium">Description (optional)</label>
        <textarea
          {...register("description")}
          className="flex min-h-[80px] w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
          placeholder="Add a description..."
        />
        {errors.description && (
          <p className="flex items-center gap-1 text-sm text-destructive">
            <AlertCircle className="h-3 w-3" />
            {errors.description.message}
          </p>
        )}
      </div>

      {/* Visibility toggle */}
      <div className="flex items-center gap-2">
        <input
          type="checkbox"
          id="is_public"
          {...register("is_public")}
          checked={isPublic}
          className="h-4 w-4 rounded border-input"
        />
        <label htmlFor="is_public" className="text-sm">
          Make this image public
        </label>
      </div>

      {/* Submit */}
      <Button type="submit" disabled={upload.isPending} className="w-full">
        {upload.isPending ? "Uploading..." : "Upload Image"}
      </Button>

      {/* Feedback */}
      {upload.isError && (
        <p className="flex items-center gap-2 text-sm text-destructive">
          <AlertCircle className="h-4 w-4" />
          {upload.error instanceof Error ? upload.error.message : "Upload failed. Please try again."}
        </p>
      )}
      {upload.isSuccess && (
        <p className="flex items-center gap-2 text-sm text-green-600">
          <CheckCircle className="h-4 w-4" />
          Image uploaded successfully!
        </p>
      )}
    </form>
  );
}
