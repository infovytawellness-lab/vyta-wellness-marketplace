"use client";

import { useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { VideoOverlay } from "@/components/ui/video-overlays/VideoOverlay";
import { ROUTES } from "@/lib/constants/routes";
import { homeProduct } from "@/lib/store/homeStore";

/** Intro video hosted on Cloudflare R2 (supports HTTP Range, so it streams progressively). */
const INTRO_VIDEO_URL =
  "https://pub-1da182bc1a564b158dd063ac5bccc412.r2.dev/From%20Klickpin.com-%20Clean%20girl%20makeup%20ideas%20that%20look%20expensive%20while%20staying%20practical%20realistic%20and%20beginner%20friendly%20for%20anyone%20planning%20a%20beaut.mp4";

/** Wait this long before showing the spinner, so short hiccups don't flash it. */
const SPINNER_DELAY_MS = 250;

export function IntroPlayer() {
  const router = useRouter();
  const videoRef = useRef<HTMLVideoElement>(null);
  const [isBuffering, setIsBuffering] = useState(true);
  const [error, setError] = useState<string | null>(null);
  // True once the intro can play to the end without stopping.
  const [canPreloadHome, setCanPreloadHome] = useState(false);

  useEffect(() => {
    const video = videoRef.current;
    if (!video) return;

    let spinnerTimer: ReturnType<typeof setTimeout> | undefined;

    const startBuffering = () => {
      clearTimeout(spinnerTimer);
      spinnerTimer = setTimeout(() => setIsBuffering(true), SPINNER_DELAY_MS);
    };

    const stopBuffering = () => {
      clearTimeout(spinnerTimer);
      setIsBuffering(false);
    };

    const onCanPlay = () => {
      stopBuffering();
      // Autoplay can be blocked; muted + playsInline normally allows it.
      video.play().catch(() => {});
    };

    const onError = () => {
      stopBuffering();
      setError("The video could not be loaded.");
    };

    // Not enough data to keep playing → show spinner.
    video.addEventListener("waiting", startBuffering);
    video.addEventListener("seeking", startBuffering);
    // Network stalled; only matters if playback is actually starved.
    const onStalled = () => {
      if (video.readyState < HTMLMediaElement.HAVE_FUTURE_DATA) startBuffering();
    };
    video.addEventListener("stalled", onStalled);
    // Enough data again → hide spinner.
    video.addEventListener("canplay", onCanPlay);
    video.addEventListener("playing", stopBuffering);
    video.addEventListener("seeked", stopBuffering);
    video.addEventListener("error", onError);
    const onCanPlayThrough = () => setCanPreloadHome(true);
    video.addEventListener("canplaythrough", onCanPlayThrough);

    // The video may already be ready if it loaded before this effect ran.
    if (video.readyState >= HTMLMediaElement.HAVE_FUTURE_DATA) onCanPlay();
    if (video.readyState === HTMLMediaElement.HAVE_ENOUGH_DATA) onCanPlayThrough();

    return () => {
      clearTimeout(spinnerTimer);
      video.removeEventListener("waiting", startBuffering);
      video.removeEventListener("seeking", startBuffering);
      video.removeEventListener("stalled", onStalled);
      video.removeEventListener("canplay", onCanPlay);
      video.removeEventListener("playing", stopBuffering);
      video.removeEventListener("seeked", stopBuffering);
      video.removeEventListener("error", onError);
      video.removeEventListener("canplaythrough", onCanPlayThrough);
    };
  }, []);

  return (
    <main className="relative flex-1 bg-gray-950">
      <div className="absolute inset-0">
        <VideoOverlay
          videoRef={videoRef}
          src={INTRO_VIDEO_URL}
          isBuffering={isBuffering}
          error={error}
          actionLabel="EXPLORE"
          onAction={() => router.push(ROUTES.home)}
        />
      </div>
      {/* Never shown or played: downloads the home page's first video in the background, so
          it's ready (in the browser cache) when the user clicks EXPLORE. */}
      {canPreloadHome && (
        <video hidden muted playsInline preload="auto" src={homeProduct.flavors[0].videoUrl} />
      )}
    </main>
  );
}

