"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { Navbar } from "@/components/navbar";
import { ImageUploadForm } from "@/components/image-upload";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useAuthStore } from "@/store/auth.store";

export default function UploadPage() {
  const router = useRouter();
  const user = useAuthStore((s) => s.user);
  const [checkDone, setCheckDone] = useState(false);

  useEffect(() => {
    // Redirect if no user in store (not logged in)
    // The backend also protects the upload endpoint, so if the user
    // somehow bypasses this client-side check, they'll get a 401 from the API.
    if (!user) {
      router.push("/login");
    } else {
      setCheckDone(true);
    }
  }, [user, router]);

  if (!checkDone) {
    return null;
  }

  return (
    <div className="min-h-screen">
      <Navbar />
      <main className="container mx-auto max-w-lg px-4 py-8">
        <Card>
          <CardHeader>
            <CardTitle>Upload Image</CardTitle>
          </CardHeader>
          <CardContent>
            <ImageUploadForm />
          </CardContent>
        </Card>
      </main>
    </div>
  );
}
