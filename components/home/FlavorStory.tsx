"use client";

import { useEffect, useRef } from "react";
import { motion } from "framer-motion";
import type { VytaProductFlavor } from "@/lib/types/products";
import { playDustReveal } from "@/lib/utils/dustReveal";
import "./FlavorStory.css";

/**
 * Name and short text of a flavour, on the left of the home page, in the flavour's color.
 * Appears out of glowing dust that settles into the letters (see dustReveal.ts).
 */
export const FlavorStory = ({ flavor }: { flavor: VytaProductFlavor }) => {
  const textRef = useRef<HTMLDivElement>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    if (!textRef.current || !canvasRef.current) return;
    return playDustReveal(textRef.current, canvasRef.current, flavor.color);
  }, [flavor.color]);

  return (
    <motion.div
      className="flavor-story"
      style={{ color: flavor.color }}
      exit={{ opacity: 0, transition: { duration: 0.35 } }}
    >
      <div ref={textRef} className="flavor-story--text">
        <h2>{flavor.name}</h2>
        <p className="flavor-story--tagline">{flavor.tagline}</p>
        <p className="flavor-story--description">{flavor.description}</p>
      </div>
      <canvas ref={canvasRef} className="flavor-story--dust" aria-hidden />
    </motion.div>
  );
};
