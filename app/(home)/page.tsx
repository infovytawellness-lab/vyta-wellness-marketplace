
import { HomeOverlay } from "@/components/ui/fiber-overlays/HomeOverlay";
import { HomeCanvas as Canvas } from "../../components/fiber/canvas/HomeCanvas";

export default function Home() {
  return (
    <main className="flex flex-1 h-screen">
      <Canvas />
      <HomeOverlay />
    </main>
  );
}
