import { HomeOverlay } from "@/components/ui/fiber-overlays/HomeOverlay";
import { HomeVideo } from "@/components/home/HomeVideo";

export default function Home() {
  return (
    <main className="flex flex-1 h-screen">
      <HomeVideo />
      <HomeOverlay />
    </main>
  );
}
