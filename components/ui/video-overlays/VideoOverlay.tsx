"use client";

import type { Ref } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { AiOutlineArrowRight } from "react-icons/ai";
import "./VideoOverlay.css";

type VideoOverlayProps = {
  /** Ref the parent uses to drive loading/buffering on the <video> element. */
  videoRef: Ref<HTMLVideoElement>;
  src: string;
  /** Show the busy spinner (initial load or mid-playback buffering). */
  isBuffering: boolean;
  /** Message shown when the video failed to load. */
  error?: string | null;
  /** Text of the bottom-center button. */
  actionLabel?: string;
  /** Called when the bottom-center button is clicked; the button is hidden if omitted. */
  onAction?: () => void;
};

/**
 * Presentational layer for a full-screen video: renders the <video> element,
 * a YouTube-style busy spinner while buffering, an error message and an
 * optional bottom-center action button.
 * All load/buffer state lives in the parent.
 */
export const VideoOverlay = ({
  videoRef,
  src,
  isBuffering,
  error,
  actionLabel = "EXPLORE",
  onAction,
}: VideoOverlayProps) => {
  return (
    <div className="relative h-full w-full overflow-hidden bg-black">
      <video
        ref={videoRef}
        src={src}
        className="h-full w-full object-cover"
        preload="auto"
        autoPlay
        loop
        muted
        playsInline
      />

      <AnimatePresence>
        {isBuffering && !error && (
          <motion.div
            key="spinner"
            className="pointer-events-none absolute inset-0 flex items-center justify-center bg-black/30"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.2 }}
            role="status"
            aria-label="Loading video"
          >
            <div className="h-14 w-14 animate-spin rounded-full border-4 border-white/25 border-t-white" />
          </motion.div>
        )}
      </AnimatePresence>

      {error && (
        <div className="absolute inset-0 flex items-center justify-center bg-black/60 px-6 text-center text-sm text-white/80">
          {error}
        </div>
      )}

      {onAction && (
        <div className="video--action">
          {/* Same spring slide-up entrance as the SHOP NOW button in HomeOverlay */}
          <motion.div
            initial={{ y: 100, opacity: 0 }}
            animate={{ y: 0, opacity: 1 }}
            transition={{
              type: "spring",
              damping: 7,
              stiffness: 30,
              restDelta: 0.001,
              duration: 0.6,
              delay: 0.2,
            }}
          >
            <button type="button" className="video--button" onClick={onAction}>
              {actionLabel} <AiOutlineArrowRight size="1.3em" />
            </button>
          </motion.div>
        </div>
      )}
    </div>
  );
};
