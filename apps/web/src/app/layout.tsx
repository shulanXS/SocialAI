import "./globals.css";
import { Providers } from "@/components/providers";

export const metadata = {
  title: "SocialAI Gallery",
  description: "A modern image sharing gallery system",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
