"use client";

import * as THREE from "three";
import { useEffect, useMemo, useRef } from "react";
import { type GLTF } from "three-stdlib";
import { useFrame, useThree } from "@react-three/fiber";
import { Text3D, useFont, useGLTF } from "@react-three/drei";
import { useReducedMotion } from "framer-motion";
import { easing } from "maath";
import { useSnapshot } from "valtio";
import { state } from "@/lib/store/homeStore";
import { formatAmount } from "@/lib/utils/format";
import "./FloatingPrice.css";

// Built from public/svg/uae-dirham.svg by scripts/build-dirham-glb.mjs. 1 unit tall.
const DIRHAM_MODEL_URL = "/models/uae-dirham.glb";
// Digits are 1 unit tall at size 1, the same as the dirham sign.
const FONT_URL = "/fonts/helvetiker_bold.typeface.json";

type GLTFResult = GLTF & {
  materials: { Front: THREE.MeshStandardMaterial; Side: THREE.MeshStandardMaterial };
};

// Shape of the digits, in digit heights. Same as DEPTH and BEVEL in build-dirham-glb.mjs.
const DEPTH = 0.2;
const BEVEL = 0.008;
const SYMBOL_GAP = 0.28; // between the dirham sign and the first digit

// ---------------------------------------------------------------------------------
// Animation tuning. Times are in seconds, distances in digit heights.
// ---------------------------------------------------------------------------------
const APPEAR_DELAY = 0.35; // lets the camera start moving to the bottle first
const STAGGER = 0.07; // between one character and the next
const DROP_DURATION = 0.9;
const DROP_HEIGHT = 2.2;

const HOP_EVERY = 2.6; // a wave of hops runs through the characters this often
const HOP_DURATION = 0.55;
const HOP_HEIGHT = 0.35;

const FLOAT_HEIGHT = 0.12; // slow up and down of the whole price
const FLOAT_SPEED = 1.6;
const SWAY_ANGLE = 0.22; // radians the whole price turns to each side, to show its depth

// Falls and bounces to a stop, 0 -> 1.
const easeOutBounce = (t: number) => {
  const n = 7.5625;
  const d = 2.75;
  if (t < 1 / d) return n * t * t;
  if (t < 2 / d) return n * (t - 1.5 / d) ** 2 + 0.75;
  if (t < 2.5 / d) return n * (t - 2.25 / d) ** 2 + 0.9375;
  return n * (t - 2.625 / d) ** 2 + 0.984375;
};

type FloatingPriceProps = {
  amount: number;
  /** ISO 4217 code, for the number of decimals. The sign shown is always the dirham. */
  currency: string;
};

/** The price in 3D with the UAE dirham sign. Drops in when the shop view opens (state.intro is
 *  false), then keeps bouncing. Its place on the screen is set in FloatingPrice.css. */
const FloatingPrice = ({ amount, currency }: FloatingPriceProps) => {
  const snap = useSnapshot(state);
  const reduceMotion = useReducedMotion();
  const { scene, materials } = useGLTF(DIRHAM_MODEL_URL) as unknown as GLTFResult;
  const font = useFont(FONT_URL);

  const root = useRef<THREE.Group>(null!);
  const characters = useRef<(THREE.Group | null)[]>([]);
  // elapsed: seconds since the price started to appear. visibility: 0 hidden, 1 shown.
  const animation = useRef({ elapsed: 0, visibility: 0 });

  const canvas = useThree((s) => s.gl.domElement);
  const size = useThree((s) => s.size);
  const placement = useRef({ x: 0, y: 0, scale: 1, width: 0.3, height: 0.1 });

  // The variables can only change with the canvas size, like those in HomeCameraRig.
  useEffect(() => {
    const styles = getComputedStyle(canvas);
    const read = (name: string, fallback: number) => {
      const value = parseFloat(styles.getPropertyValue(name));
      return Number.isFinite(value) ? value : fallback;
    };
    placement.current = {
      x: read("--price-x", 0),
      y: read("--price-y", 0),
      scale: read("--price-scale", 1),
      width: read("--price-width", 0.3),
      height: read("--price-height", 0.1),
    };
    const color = styles.getPropertyValue("--price-color").trim();
    if (color) materials.Front.color.set(color);
  }, [canvas, materials, size.width, size.height]);

  // Each character is its own mesh so it can bounce by itself. x is its left edge.
  const text = formatAmount(amount, currency);
  const { digits, symbolWidth, totalWidth } = useMemo(() => {
    const { glyphs, resolution } = font.data;
    const symbolWidth = new THREE.Box3().setFromObject(scene).max.x;
    const digits: { character: string; x: number; width: number }[] = [];
    let x = symbolWidth + SYMBOL_GAP;
    for (const character of text) {
      const width = (glyphs[character] ?? glyphs["?"]).ha / resolution;
      digits.push({ character, x, width });
      x += width;
    }
    return { digits, symbolWidth, totalWidth: x };
  }, [font, scene, text]);

  useFrame(({ camera }, frameDelta) => {
    const group = root.current;
    const anim = animation.current;
    // A slow frame shouldn't skip part of the drop.
    const delta = Math.min(frameDelta, 1 / 20);

    easing.damp(anim, "visibility", snap.intro ? 0 : 1, snap.intro ? 0.12 : 0.01, delta);
    group.visible = anim.visibility > 0.01;
    if (!group.visible) {
      anim.elapsed = 0;
      return;
    }
    anim.elapsed += delta;

    // Size of the visible area at the bottle (z = 0), for the camera's current distance.
    const { fov, aspect, position } = camera as THREE.PerspectiveCamera;
    const visibleHeight = 2 * position.z * Math.tan(THREE.MathUtils.degToRad(fov / 2));
    const visibleWidth = visibleHeight * aspect;
    const { x, y, width, height, scale: sizeFactor } = placement.current;
    const fitScale = Math.min((visibleWidth * width) / totalWidth, visibleHeight * height);
    const scale = fitScale * sizeFactor;

    const time = anim.elapsed;
    const float = reduceMotion ? 0 : Math.sin(time * FLOAT_SPEED) * FLOAT_HEIGHT;
    group.position.set(visibleWidth * x, visibleHeight * y + float * scale, 0);
    group.rotation.y = reduceMotion ? 0 : Math.sin(time * FLOAT_SPEED * 0.6) * SWAY_ANGLE;
    group.scale.setScalar(scale * anim.visibility);

    characters.current.forEach((character, index) => {
      if (!character) return;
      if (reduceMotion) {
        character.position.y = 0;
        character.scale.setScalar(1);
        return;
      }
      const local = time - APPEAR_DELAY - index * STAGGER;
      const drop = THREE.MathUtils.clamp(local / DROP_DURATION, 0, 1);
      // First hop comes one full pause after the drop; each hop is a parabola.
      const sinceDrop = local - DROP_DURATION;
      const hop = sinceDrop > 0 ? (sinceDrop % HOP_EVERY) - (HOP_EVERY - HOP_DURATION) : 0;
      const hopProgress = Math.max(hop, 0) / HOP_DURATION;

      character.position.y =
        (1 - easeOutBounce(drop)) * DROP_HEIGHT + 4 * hopProgress * (1 - hopProgress) * HOP_HEIGHT;
      character.scale.setScalar(THREE.MathUtils.smoothstep(local, 0, 0.25));
    });

    // The sides take the color of the selected flavour, together with the backdrop.
    easing.dampC(materials.Side.color, snap.curBackdropColor, 0.25, delta);
  });

  return (
    <group ref={root} visible={false}>
      {/* Centered on the group's origin, so it sways and scales around its middle */}
      <group position={[-totalWidth / 2, -0.5, 0]}>
        <group ref={(group) => void (characters.current[0] = group)} position-x={symbolWidth / 2}>
          <primitive object={scene} position-x={-symbolWidth / 2} />
        </group>
        {digits.map(({ character, x, width }, index) => (
          <group
            key={index}
            ref={(group) => void (characters.current[index + 1] = group)}
            position-x={x + width / 2}
          >
            <Text3D
              font={FONT_URL}
              size={1}
              height={DEPTH - 2 * BEVEL}
              bevelEnabled
              bevelSize={BEVEL}
              bevelOffset={-BEVEL}
              bevelThickness={BEVEL}
              bevelSegments={2}
              curveSegments={10}
              position={[-width / 2, 0, BEVEL - DEPTH / 2]}
              material={[materials.Front, materials.Side]}
            >
              {character}
            </Text3D>
          </group>
        ))}
      </group>
    </group>
  );
};

export default FloatingPrice;
