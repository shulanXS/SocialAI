import { Suspense } from "react";
import HomePageClient from "./home-client";
import { Navbar } from "@/components/navbar";

export default function HomePage() {
  return (
    <div className="min-h-screen">
      <Navbar />
      <main className="container mx-auto px-4 py-6">
        <div className="mb-6 flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <h1 className="text-2xl font-bold">Gallery</h1>
        </div>
        <Suspense
          fallback={
            <div className="flex h-64 items-center justify-center text-muted-foreground">
              Loading...
            </div>
          }
        >
          <HomePageClient />
        </Suspense>
      </main>
    </div>
  );
}
