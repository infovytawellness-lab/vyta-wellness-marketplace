// Text that forms out of glowing dust: a waving ribbon of fine powder flows in from the product
// on the right and settles into the letters, line by line and from left to right. The letters
// glow while it lands, then a few sparkles float off.

/** Space around the text for the dust to fly in, in px. */
const PADDING = { left: 60, right: 300, top: 110, bottom: 110 };
/** ms before the first grains appear. */
const START = 150;
/** ms between the first and the last letters of a line. */
const SWEEP = 650;
/** ms between the top and the bottom of the text. */
const DROP = 600;
/** ms one grain flies. */
const FLIGHT = 1300;
/** ms a grain takes to fade once it has landed. */
const FADE = 400;
/** ms a sparkle floats after it leaves the letters. */
const FLOAT = 1300;
const MAX_GRAINS = 7000;
/** Height of the ribbon's waves in px, and how many there are across its length. */
const WAVE = { height: 38, count: 1.15 };

type Grain = {
  x: number;
  y: number;
  /** Distance from the middle of the ribbon. */
  offset: number;
  start: number;
  flight: number;
  size: number;
  /** Brighter, twinkles, and floats off instead of fading in place. */
  isSparkle: boolean;
  /** Has a faint cloud around it while flying, together they make the ribbon look soft. */
  isHazy: boolean;
  phase: number;
};

/** Draws the words of `element` on a canvas at the same place as on the page. */
function drawText(context: CanvasRenderingContext2D, element: HTMLElement, origin: DOMRect) {
  const walker = document.createTreeWalker(element, NodeFilter.SHOW_TEXT);
  const range = document.createRange();
  context.textBaseline = "alphabetic";
  while (walker.nextNode()) {
    const node = walker.currentNode as Text;
    const style = getComputedStyle(node.parentElement!);
    context.font = `${style.fontStyle} ${style.fontWeight} ${style.fontSize} ${style.fontFamily}`;
    if ("letterSpacing" in context) {
      context.letterSpacing = style.letterSpacing === "normal" ? "0px" : style.letterSpacing;
    }
    for (const { 0: word, index } of node.data.matchAll(/\S+/g)) {
      range.setStart(node, index);
      range.setEnd(node, index + word.length);
      const box = range.getBoundingClientRect();
      if (!box.width) continue; // Hidden on this screen size.
      const text = style.textTransform === "uppercase" ? word.toUpperCase() : word;
      const { fontBoundingBoxAscent: ascent, fontBoundingBoxDescent: descent } =
        context.measureText(text);
      const baseline = box.top + (box.height - ascent - descent) / 2 + ascent;
      context.fillText(text, box.left - origin.left, baseline - origin.top);
    }
  }
}

function createGrains(text: HTMLElement): Grain[] {
  const box = text.getBoundingClientRect();
  const width = Math.ceil(box.width);
  const height = Math.ceil(box.height);
  const context = document.createElement("canvas").getContext("2d", { willReadFrequently: true });
  if (!context || !width || !height) return [];
  context.canvas.width = width;
  context.canvas.height = height;
  drawText(context, text, box);

  const { data } = context.getImageData(0, 0, width, height);
  const pixels: number[] = [];
  for (let i = 0; i < width * height; i++) if (data[i * 4 + 3] > 110) pixels.push(i);

  const count = Math.min(MAX_GRAINS, pixels.length);
  return Array.from({ length: count }, () => {
    const pixel = pixels[Math.floor(Math.random() * pixels.length)];
    const x = pixel % width;
    const y = Math.floor(pixel / width);
    const isSparkle = Math.random() < 0.03;
    return {
      x,
      y,
      // Cubed: dense in the middle of the ribbon, a few stray grains around it.
      offset: (Math.random() * 2 - 1) ** 3 * 42,
      start: START + (x / width) * SWEEP + (y / height) * DROP + Math.random() * 160,
      flight: FLIGHT * (0.85 + Math.random() * 0.3),
      size: isSparkle ? 1 + Math.random() : 0.6 + Math.random() * 0.7,
      isSparkle,
      isHazy: Math.random() < 0.06,
      phase: Math.random() * Math.PI * 2,
    };
  });
}

/** A soft glowing dot, drawn once and reused. */
function createGlow(color: string, center: string) {
  const glow = document.createElement("canvas");
  glow.width = glow.height = 32;
  const context = glow.getContext("2d");
  if (context) {
    const gradient = context.createRadialGradient(16, 16, 0, 16, 16, 16);
    gradient.addColorStop(0, center);
    gradient.addColorStop(0.2, color);
    gradient.addColorStop(1, "transparent");
    context.fillStyle = gradient;
    context.fillRect(0, 0, 32, 32);
  }
  return glow;
}

/**
 * Plays the effect once. The lines in `text` have to be hidden by a mask in CSS until then;
 * `canvas` is placed over them. Returns a function that stops it.
 */
export function playDustReveal(text: HTMLElement, canvas: HTMLCanvasElement, color: string) {
  let frame = 0;
  let isStopped = false;
  const lines = Array.from(text.children) as HTMLElement[];
  const animations: Animation[] = [];

  const play = () => {
    const context = canvas.getContext("2d");
    if (isStopped) return;
    if (!context || window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      lines.forEach((line) => (line.style.maskImage = "none"));
      return;
    }

    const grains = createGrains(text);
    const glow = createGlow(color, "#fff");
    const haze = createGlow(color, color);
    const scale = Math.min(window.devicePixelRatio, 2);
    const width = text.offsetWidth + PADDING.left + PADDING.right;
    const height = text.offsetHeight + PADDING.top + PADDING.bottom;
    canvas.width = width * scale;
    canvas.height = height * scale;
    Object.assign(canvas.style, {
      left: `${-PADDING.left}px`,
      top: `${-PADDING.top}px`,
      width: `${width}px`,
      height: `${height}px`,
    });

    // Each line of real text fades in from left to right while the grains land on it.
    for (const line of lines) {
      const delay = START + FLIGHT * 0.75 + (line.offsetTop / text.offsetHeight) * DROP;
      const reveal = line.animate(
        { maskPosition: ["100% 0", "0% 0"] },
        { delay, duration: SWEEP + FLIGHT * 0.45, fill: "both" },
      );
      // The mask also cuts off the text's shadow, so take it away when it's done.
      reveal.onfinish = () => (line.style.maskImage = "none");
      animations.push(reveal);
    }
    // The letters glow at first. Not on the lines themselves, their masks would cut it off.
    animations.push(
      text.animate(
        { filter: [`brightness(1.4) drop-shadow(0 0 12px ${color})`, "brightness(1) drop-shadow(0 0 0 transparent)"] },
        { delay: START + FLIGHT + SWEEP * 0.8, duration: 1300, easing: "ease-out", fill: "backwards" },
      ),
    );

    const ribbonStart = text.offsetWidth + PADDING.right - 20;
    const ribbonMiddle = Math.min(text.offsetHeight * 0.45, 90);

    const startedAt = performance.now();
    const draw = (now: number) => {
      const time = now - startedAt;
      let isMoving = false;
      context.setTransform(scale, 0, 0, scale, 0, 0);
      context.clearRect(0, 0, width, height);
      context.translate(PADDING.left, PADDING.top);
      context.globalCompositeOperation = "lighter";
      context.fillStyle = color;

      for (const grain of grains) {
        const elapsed = time - grain.start;
        const after = elapsed - grain.flight;
        const lifetime = grain.isSparkle ? FLOAT : FADE;
        if (after > lifetime) continue;
        isMoving = true;
        if (elapsed < 0) continue;

        let { x, y } = grain;
        let alpha = 1;
        if (after < 0) {
          const progress = elapsed / grain.flight;
          // Along the ribbon first, then out of it to the grain's place in the letters.
          x = ribbonStart + (x - ribbonStart) * (1 - (1 - progress) ** 2);
          const angle = (x / ribbonStart) * WAVE.count * Math.PI * 2 + time / 900;
          const ribbonY =
            ribbonMiddle +
            Math.sin(angle) * WAVE.height +
            grain.offset * (0.6 + 0.4 * Math.sin(grain.phase + progress * 5));
          const settle = Math.max(0, (progress - 0.55) / 0.45);
          y = ribbonY + (y - ribbonY) * settle * settle * (3 - 2 * settle);
          alpha = Math.min(1, progress * 4);

          if (grain.isHazy) {
            context.globalAlpha = alpha * (1 - settle) * 0.1;
            context.drawImage(haze, x - 22, y - 22, 44, 44);
          }
        } else {
          const fade = after / lifetime;
          alpha = 1 - fade;
          if (grain.isSparkle) {
            x += Math.sin(grain.phase + fade * 5) * 10 * fade;
            y -= fade * 55;
          }
        }

        if (grain.isSparkle) {
          const size = grain.size * 6;
          context.globalAlpha = alpha * (0.65 + 0.35 * Math.sin(grain.phase + time / 90));
          context.drawImage(glow, x - size / 2, y - size / 2, size, size);
        } else {
          context.globalAlpha = alpha * 0.75;
          context.fillRect(x - grain.size / 2, y - grain.size / 2, grain.size, grain.size);
        }
      }

      if (isMoving) frame = requestAnimationFrame(draw);
      else context.clearRect(-PADDING.left, -PADDING.top, width, height);
    };
    frame = requestAnimationFrame(draw);
  };

  // The grains are placed on the letters, so the font has to be there first.
  document.fonts.ready.then(play);

  return () => {
    isStopped = true;
    cancelAnimationFrame(frame);
    animations.forEach((animation) => animation.cancel());
  };
}
