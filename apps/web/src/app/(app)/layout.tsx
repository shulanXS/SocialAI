import { redirect } from "next/navigation";

export default function AppLayout({ children }: { children: React.ReactNode }) {
  return <>{children}</>;
}
