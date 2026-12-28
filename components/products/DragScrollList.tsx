"use client";

import {
  useImperativeHandle,
  useRef,
  type MouseEvent,
  type PointerEvent,
  type ReactNode,
  type Ref,
} from "react";

type DragScrollListProps = {
  /** The <ul> itself, e.g. to scroll it from arrow buttons. */
  ref?: Ref<HTMLUListElement>;
  className?: string;
  children: ReactNode;
};

// Moves under this many pixels still count as a click, not a drag.
const DRAG_THRESHOLD = 5;

// A horizontally scrolling <ul> that can also be scrolled sideways by clicking and dragging
// with a mouse. Up/down movement is left to the DragScrollArea around the page, which gets
// the same pointer events as they bubble up. Touch and pen keep the browser's own swipe
// scrolling. The items are passed in as children, so they can stay Server Components.
const DragScrollList = ({ ref, className, children }: DragScrollListProps) => {
  const listRef = useRef<HTMLUListElement>(null);
  useImperativeHandle(ref, () => listRef.current!, []);
  const drag = useRef({ active: false, moved: false, startX: 0, startScrollLeft: 0 });

  const handlePointerDown = (event: PointerEvent<HTMLUListElement>) => {
    if (event.pointerType !== "mouse" || event.button !== 0 || !listRef.current) return;
    drag.current = {
      active: true,
      moved: false,
      startX: event.clientX,
      startScrollLeft: listRef.current.scrollLeft,
    };
  };

  const handlePointerMove = (event: PointerEvent<HTMLUListElement>) => {
    const list = listRef.current;
    if (!drag.current.active || !list) return;

    const deltaX = event.clientX - drag.current.startX;
    if (!drag.current.moved) {
      if (Math.abs(deltaX) < DRAG_THRESHOLD) return;
      // Real sideways drag from here on: keep getting moves even outside the list, and
      // turn off scroll snapping so the list follows the mouse exactly.
      drag.current.moved = true;
      list.setPointerCapture(event.pointerId);
      list.classList.add("is-dragging");
    }
    list.scrollLeft = drag.current.startScrollLeft - deltaX;
  };

  const endDrag = (event: PointerEvent<HTMLUListElement>) => {
    const list = listRef.current;
    if (!drag.current.active || !list) return;
    drag.current.active = false;
    if (list.hasPointerCapture(event.pointerId)) list.releasePointerCapture(event.pointerId);
    list.classList.remove("is-dragging");
  };

  // A drag shouldn't also count as a click on a card (or a link inside one).
  const handleClickCapture = (event: MouseEvent<HTMLUListElement>) => {
    if (drag.current.moved) {
      event.preventDefault();
      event.stopPropagation();
      drag.current.moved = false;
    }
  };

  return (
    <ul
      ref={listRef}
      className={className}
      onPointerDown={handlePointerDown}
      onPointerMove={handlePointerMove}
      onPointerUp={endDrag}
      onPointerCancel={endDrag}
      onClickCapture={handleClickCapture}
      // Stop the browser's own image/link dragging from taking over the gesture.
      onDragStart={(event) => event.preventDefault()}
    >
      {children}
    </ul>
  );
};

export default DragScrollList;
