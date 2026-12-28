"use client";

import { useEffect, useRef } from "react";
import Image from "next/image";
import { AiOutlineClose } from "react-icons/ai";
import { CgArrowsExpandLeft } from "react-icons/cg";
import type { ProductImage, ProductVideo } from "@/lib/types/products";
import "./ProductGallery.css";

type ProductGalleryProps = {
  images: ProductImage[];
  /** Promotional video, shown as the last tile. */
  video?: ProductVideo;
};

// Rendered sizes, so next/image serves fitting files: the first image is twice as wide as the rest.
const LARGE_SIZES = "(max-width: 1280px) 100vw, 40vw";
const SMALL_SIZES = "(max-width: 1280px) 50vw, 20vw";

// One large image with the other images and the video in a 2x2 grid beside it. The video
// loops silently in its tile; clicking it or the expand button plays it full screen with sound and the
// browser's own controls.
const ProductGallery = ({ images, video }: ProductGalleryProps) => {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const previewRef = useRef<HTMLVideoElement>(null);
  const fullVideoRef = useRef<HTMLVideoElement>(null);

  // Started here rather than with `autoPlay`: React leaves `muted` out of the server HTML,
  // and browsers block autoplay of a video that isn't muted.
  useEffect(() => {
    const preview = previewRef.current;
    const dialog = dialogRef.current;
    const fullVideo = fullVideoRef.current;
    if (preview) {
      preview.muted = true;
      preview.play().catch(() => {}); // Blocked (e.g. battery saver): the expand button still plays it.
    }

    // Also runs when Next hides this page but keeps it mounted, so no sound is left playing.
    return () => {
      preview?.pause();
      fullVideo?.pause();
      dialog?.close();
    };
  }, []);

  const openFullScreen = () => {
    const fullVideo = fullVideoRef.current;
    if (!fullVideo) return;
    previewRef.current?.pause();
    dialogRef.current?.showModal();
    fullVideo.currentTime = 0;
    fullVideo.focus(); // Space and the arrow keys then control the video.
    fullVideo.play().catch(() => {}); // Blocked: the controls are there to start it.
  };

  // Runs for both the close button and Escape.
  const handleClose = () => {
    fullVideoRef.current?.pause();
    previewRef.current?.play().catch(() => {});
  };

  return (
    <div className="product-gallery">
      <ul className="product-gallery--grid">
        {images.map((image, index) => (
          // Keyed by position, so switching flavor swaps the picture in place instead of
          // flashing an empty tile while the new one loads.
          <li key={index} className="product-gallery--tile">
            <Image
              src={image.url}
              alt={image.alt}
              fill
              sizes={index === 0 ? LARGE_SIZES : SMALL_SIZES}
              preload={index === 0}
              className="product-gallery--image"
            />
          </li>
        ))}

        {video && (
          <li className="product-gallery--tile">
            <video
              ref={previewRef}
              src={video.url}
              muted
              loop
              playsInline
              preload="metadata"
              aria-label={video.label}
              onClick={openFullScreen}
              className="product-gallery--preview"
            />
            <button
              type="button"
              className="product-gallery--button product-gallery--expand"
              onClick={openFullScreen}
              aria-label="Play video full screen with sound"
            >
              <CgArrowsExpandLeft size={22} aria-hidden />
            </button>
          </li>
        )}
      </ul>

      {video && (
        <dialog
          ref={dialogRef}
          className="product-gallery--dialog"
          aria-label={video.label}
          onClose={handleClose}
          data-no-drag-scroll
        >
          <video
            ref={fullVideoRef}
            src={video.url}
            controls
            playsInline
            preload="none"
            className="product-gallery--full-video"
          />
          <button
            type="button"
            className="product-gallery--button product-gallery--close"
            onClick={() => dialogRef.current?.close()}
            aria-label="Close"
          >
            <AiOutlineClose size={20} aria-hidden />
          </button>
        </dialog>
      )}
    </div>
  );
};

export default ProductGallery;
