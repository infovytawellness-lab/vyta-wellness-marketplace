"use client";

import { useEffect, useRef, useState } from "react";
import { useSnapshot } from "valtio";
import { homeProduct, state } from "@/lib/store/homeStore";
import "./HomeVideo.css";

const { flavors } = homeProduct;

// A moment (seconds) where the product is fully visible in every video. Shown as a still
// picture when the video can't or shouldn't play: every video starts covered in powder.
const STILL_TIME = 3.5;

/**
 * Full-screen background of the home page: one looping video per flavour, stacked on top
 * of each other. Picking another flavour starts its video from the beginning and
 * cross-fades to it once it's playing, so there's never an empty frame in between.
 * Position and size are set in HomeVideo.css.
 */
export const HomeVideo = () => {
  const { curBackdropColor } = useSnapshot(state);
  const selectedId = (flavors.find(({ color }) => color === curBackdropColor) ?? flavors[0]).id;
  // The video on screen. Stays on the previous flavour until the selected one is ready.
  const [visibleId, setVisibleId] = useState<string | null>(null);
  // True once a video has loaded enough to play to the end without stopping.
  const [canLoadOthers, setCanLoadOthers] = useState(false);
  const videosRef = useRef(new Map<string, HTMLVideoElement>());

  useEffect(() => {
    const videos = videosRef.current;
    const video = videos.get(selectedId);
    if (!video) return;

    // Stop flavours that were skipped before they ever appeared (quick clicks).
    videos.forEach((other) => {
      if (other !== video && getComputedStyle(other).opacity === "0") other.pause();
    });

    const events = new AbortController();
    const show = () => {
      if (!events.signal.aborted) setVisibleId(selectedId);
    };
    const showStill = () => {
      video.addEventListener("loadeddata", show, { signal: events.signal });
      video.addEventListener("seeked", show, { signal: events.signal });
      video.currentTime = STILL_TIME;
    };

    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      showStill();
    } else {
      video.muted = true; // Browsers only autoplay muted videos.
      // Still playing means it's still fading out: carry on from there instead of jumping.
      if (video.paused) video.currentTime = 0;
      video.play().then(show, (error: DOMException) => {
        // Autoplay blocked, e.g. iPhone in Low Power Mode.
        if (!events.signal.aborted && error.name === "NotAllowedError") showStill();
      });
    }

    return () => events.abort();
  }, [selectedId]);

  // Stop everything when leaving the page.
  useEffect(() => {
    const videos = videosRef.current;
    return () => videos.forEach((video) => video.pause());
  }, []);

  return (
    <div className="home-video" aria-hidden>
      <div className="home-video--frame">
        {flavors.map(({ id, videoUrl }) => (
          <video
            key={id}
            ref={(element) => {
              if (element) videosRef.current.set(id, element);
              else videosRef.current.delete(id);
            }}
            src={videoUrl}
            className={id === visibleId ? "is-visible" : undefined}
            // The other flavours download in the background, after the selected one, so they
            // don't slow it down.
            preload={id === selectedId || id === visibleId || canLoadOthers ? "auto" : "none"}
            onCanPlayThrough={() => setCanLoadOthers(true)}
            loop
            muted
            playsInline
            tabIndex={-1}
            onTransitionEnd={(event) => {
              // Faded out: no need to keep playing it.
              if (id !== visibleId && id !== selectedId) event.currentTarget.pause();
            }}
          />
        ))}
      </div>
    </div>
  );
};
