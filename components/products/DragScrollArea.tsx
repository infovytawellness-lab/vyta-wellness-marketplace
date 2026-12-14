"use client";

import { useEffect, useRef, type MouseEvent, type PointerEvent, type ReactNode } from "react";

type DragScrollAreaProps = {
  className?: string;
  children: ReactNode;
};

// Moves under this many pixels still count as a click, not a drag.
const DRAG_THRESHOLD = 5;

// Places where a mouse drag means something else (typing, selecting text, sliders...).
const IGNORE_SELECTOR = "input, textarea, select, [contenteditable], [data-no-drag-scroll]";

// A vertically scrolling area that can also be scrolled by clicking and dragging with a
// mouse anywhere inside it. Touch and pen keep the browser's own swipe scrolling.
//
// Moves are followed on `window` rather than with pointer capture, so a DragScrollList
// inside it can still capture the same pointer for its own sideways scrolling: a drag that
// starts on a product row then scrolls the row sideways and the page up and down together.
const DragScrollArea = ({ className, children }: DragScrollAreaProps) => {
  const areaRef = useRef<HTMLDivElement>(null);
  const moved = useRef(false);
  const cleanup = useRef<(() => void) | null>(null);

  // Drop the window listeners if the area unmounts mid-drag.
  useEffect(() => () => cleanup.current?.(), []);

  const handlePointerDown = (event: PointerEvent<HTMLDivElement>) => {
    const area = areaRef.current;
    if (event.pointerType !== "mouse" || event.button !== 0 || !area) return;
    if ((event.target as Element).closest(IGNORE_SELECTOR)) return;

    cleanup.current?.();
    moved.current = false;
    const startY = event.clientY;
    const startScrollTop = area.scrollTop;

    const handleMove = (moveEvent: globalThis.PointerEvent) => {
      const deltaY = moveEvent.clientY - startY;
      if (!moved.current) {
        if (Math.abs(deltaY) < DRAG_THRESHOLD) return;
        moved.current = true;
        area.classList.add("is-dragging");
      }
      area.scrollTop = startScrollTop - deltaY;
    };

    const stop = () => {
      window.removeEventListener("pointermove", handleMove);
      window.removeEventListener("pointerup", stop);
      window.removeEventListener("pointercancel", stop);
      area.classList.remove("is-dragging");
      cleanup.current = null;
    };

    window.addEventListener("pointermove", handleMove);
    window.addEventListener("pointerup", stop);
    window.addEventListener("pointercancel", stop);
    cleanup.current = stop;
  };

  // A drag shouldn't also count as a click on whatever it started on (a card, a link...).
  const handleClickCapture = (event: MouseEvent<HTMLDivElement>) => {
    if (moved.current) {
      event.preventDefault();
      event.stopPropagation();
      moved.current = false;
    }
  };

  return (
    <div
      ref={areaRef}
      className={className}
      onPointerDown={handlePointerDown}
      onClickCapture={handleClickCapture}
      // Stop the browser's own image/link dragging from taking over the gesture.
      onDragStart={(event) => event.preventDefault()}
    >
      {children}
    </div>
  );
};

export default DragScrollArea;
