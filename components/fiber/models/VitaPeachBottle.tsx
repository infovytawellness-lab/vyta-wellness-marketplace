"use client";

import * as THREE from "three";
import { type GLTF } from "three-stdlib";
import { useFrame, type ThreeElements } from '@react-three/fiber'
import {
    useGLTF,
    useTexture,
} from '@react-three/drei';
import { useEffect, useRef, useState } from "react";
import { useSnapshot } from "valtio";
import { homeProduct, state } from "@/lib/store/homeStore";

// Model and label textures (one per flavour, in the same order) from the product data
const bottleModelUrl = homeProduct.modelUrl;
const flavourTextureUrls = homeProduct.flavors.map((flavor) => flavor.textureUrl);

// Shape of the bottle GLB: one mesh "Bottle_lowres" with one material "M_Bottle".
type GLTFResult = GLTF & {
  nodes: { Bottle_lowres: THREE.Mesh };
  materials: { M_Bottle: THREE.MeshStandardMaterial };
};

// ---------------------------------------------------------------------------------
// Spin animation tuning. Change these numbers to change the feel of the animation.
// ---------------------------------------------------------------------------------
const TWO_PI = Math.PI * 2; // one full turn in radians

// Phase 1 length (seconds): rotation speeds up while the bottle fades out.
const SPEED_UP_DURATION = 1.2;

// Phase 2 length (seconds): rotation slows down while the bottle fades back in.
const SLOW_DOWN_DURATION = SPEED_UP_DURATION / 2;

const SPEED_UP_TURNS = 2;  // full turns during phase 1
const SLOW_DOWN_TURNS = 1; // full turns during phase 2
// Total = 3 whole turns, so the bottle always ends facing exactly where it started.


// Starts slow and speeds up (t³): used for phase 1 "slow -> fast".
const easeInCubic = (t: number) => t * t * t;

// Starts fast and slows down to a stop: used for phase 2 "fast -> stop".
const easeOutCubic = (t: number) => 1 - Math.pow(1 - t, 3);

// Smooth 0 -> 1 transition while x goes from a to b (0 before a, 1 after b).
// Used for the opacity fade so it eases in and out instead of changing linearly.
// e.g. smoothstep(0.35, 1, t): the fade starts at 35% of phase 1 and completes at the end.
const smoothstep = (a: number, b: number, x: number) => {
  const t = THREE.MathUtils.clamp((x - a) / (b - a), 0, 1);
  return t * t * (3 - 2 * t);
};

// Picked the correct texture related to the current color
const targetFlavourIndex = () =>
  Math.max(0, homeProduct.flavors.findIndex((flavor) => flavor.color === state.curBackdropColor));

// Sets a material's opacity.
const setOpacity = (material: THREE.Material, opacity: number, transparent: boolean) => {
  if (material.transparent !== transparent) {
    material.transparent = transparent;
    material.needsUpdate = true;
  }
  material.opacity = opacity;
};

const VitaPeachBottle = (props: ThreeElements["mesh"]) => {

    // Load the bottle model ONCE (geometry + material with normal/roughness/AO maps).
    const { nodes, materials } = useGLTF(bottleModelUrl) as unknown as GLTFResult;

    // Load product all textures into an array
    const flavourTextures = useTexture(flavourTextureUrls, (textures) => {
      textures.forEach((texture) => {
        if (texture.flipY === false && texture.colorSpace === THREE.SRGBColorSpace) return; // already set up
        texture.flipY = false;
        texture.colorSpace = THREE.SRGBColorSpace;
        texture.needsUpdate = true;
      });
    });

    // Subscribe to the valtio store for read and write purpose
    const snap = useSnapshot(state);

    // Which flavour to show on the very first render (matches the initial backdrop color).
    // useState with a function runs it once.
    const [initialIndex] = useState(targetFlavourIndex);

    // Index of the flavour currently on screen. A ref (not state) because it changes inside
    // useFrame and must not trigger a re-render.
    const shownIndex = useRef(initialIndex);

    // once flavour changed only change the material map
    const [material] = useState(() => {
      const m = materials.M_Bottle.clone();
      m.roughness = 1;
      m.map = flavourTextures[initialIndex];
      return m;
    });
    // Free the cloned material's GPU resources when the component unmounts.
    useEffect(() => () => material.dispose(), [material]);

    // The opacity/transparency the material has in the GLB file.
    // We fade back in TO this value (instead of a hardcoded 1) and restore `transparent`
    // after the spin, so the bottle looks exactly as authored once the animation ends.
    const base = { opacity: materials.M_Bottle.opacity, transparent: materials.M_Bottle.transparent };

    const meshRef = useRef<THREE.Mesh>(null);

    // Animation state for the current spin (a ref, so updating it every frame never re-renders):
    //   elapsed    - seconds since the spin started, or null when no spin is running
    //   startAngle - the bottle's rotation.y when the spin started (it returns there at the end)
    //   swapped    - whether the texture swap for this spin has already happened
    const spin = useRef<{ elapsed: number | null; startAngle: number; swapped: boolean }>({
      elapsed: null,
      startAngle: 0,
      swapped: false,
    });

    // Begin a new spin from the bottle's current angle.
    const startSpin = () => {
      if (!meshRef.current) return;
      // If a spin is already running, don't restart it (that would make the rotation jump).
      // That's fine: the swap step reads the LATEST picked color, and the "done" step
      // starts another spin if the color changed after the swap.
      if (spin.current.elapsed !== null) return;
      spin.current = {
        elapsed: 0,
        // % TWO_PI keeps the angle in one turn so it doesn't grow forever across many spins
        startAngle: meshRef.current.rotation.y % TWO_PI,
        swapped: false,
      };
    };

    // HomeOverlay increments state.spinTrigger every time a DIFFERENT color is picked.
    // Watching a counter (instead of the color) means every real change triggers exactly
    // one spin. Skip 0: that's the initial value on page load, when nothing was clicked.
    useEffect(() => {
      if (snap.spinTrigger === 0) return;
      startSpin();
    }, [snap.spinTrigger]);

    // ---------------------------------------------------------------------------------
    // Per-frame animation. Runs on every rendered frame; `delta` = seconds since last frame.
    // Each frame it works out which phase we're in from `elapsed`, and sets the rotation
    // and opacity for that moment.
    // ---------------------------------------------------------------------------------
    useFrame((_, delta) => {
      const mesh = meshRef.current;
      const s = spin.current;
      // Nothing to do if the mesh isn't mounted yet or no spin is running.
      if (!mesh || s.elapsed === null) return;

      // Advance time. Using delta (not a fixed step per frame) keeps the animation the same
      // length on 60Hz, 120Hz or slow devices.
      s.elapsed += delta;


      const mat = mesh.material as THREE.MeshStandardMaterial;

      // ---- Phase 1: speed up (slow -> fast) + fade out --------------------------------
      if (s.elapsed < SPEED_UP_DURATION) {
        const t = s.elapsed / SPEED_UP_DURATION; // 0 -> 1 progress through phase 1

        // easeInCubic(t) goes 0 -> 1, slowly at first then faster, so the bottle covers
        mesh.rotation.y = s.startAngle + easeInCubic(t) * SPEED_UP_TURNS * TWO_PI;

        // Opacity stays at its base value for the first 35% of the phase, then smoothly
        // drops to 0 by the end of the phase (the fade lines up with the fastest spin).
        // transparent = true so opacity actually takes effect.
        setOpacity(mat, THREE.MathUtils.lerp(base.opacity, 0, smoothstep(0.35, 1, t)), true);
        return;
      }

      // ---- Swap: runs once, on the first frame after phase 1, while opacity is 0 -------
      if (!s.swapped) {
        s.swapped = true;

        // Read the LATEST picked color now (not the one at spin start), so if the user
        // clicked another color during phase 1 we jump straight to the final choice.
        const next = targetFlavourIndex();

        if (next !== shownIndex.current) {
          // Only the label changes: point the color map at the new flavour's texture.
          mat.map = flavourTextures[next];

          // Remember what's on screen now (used for the check at the end).
          shownIndex.current = next;
        }
        return;
      }

      // ---- Phase 2: slow down (fast -> stop) + fade back in ---------------------------
      if (s.elapsed < SPEED_UP_DURATION + SLOW_DOWN_DURATION) {
        const t = (s.elapsed - SPEED_UP_DURATION) / SLOW_DOWN_DURATION; // 0 -> 1 through phase 2

        // Continue from where phase 1 ended (SPEED_UP_TURNS turns) and add SLOW_DOWN_TURNS
        // more, starting fast and easing to a stop.
        mesh.rotation.y = s.startAngle + (SPEED_UP_TURNS + easeOutCubic(t) * SLOW_DOWN_TURNS) * TWO_PI;

        // Fade from 0 back up to the material's own opacity over the whole phase.
        setOpacity(mat, THREE.MathUtils.lerp(0, base.opacity, smoothstep(0, 1, t)), true);
        return;
      }

      // ---- Done --------------------------------------------------------------------------
      // 3 whole turns = back to the start angle. Set it exactly to avoid floating-point drift.
      mesh.rotation.y = s.startAngle;

      // Restore the material's own opacity AND transparent flag (turning transparency back
      // off when the GLB material is opaque avoids depth-sorting issues when idle).
      setOpacity(mat, base.opacity, base.transparent);

      // Mark the spin as finished so useFrame does nothing until the next click.
      s.elapsed = null;

      // If the user picked yet another color during phase 2 (after the swap had already
      // happened), the label on screen doesn't match the picked color, so spin again.
      if (targetFlavourIndex() !== shownIndex.current) startSpin();
    });

  return (
    <mesh
        ref={meshRef}
        castShadow
        geometry={nodes.Bottle_lowres.geometry}
        material={material}
        scale={0.05}
        {...props}
        // Don't let React dispose the shared GLB geometry when this mesh unmounts
        // (useGLTF caches it and other renders may reuse it).
        dispose={null}
        />
  )
}

// Start downloading the bottle model and all flavour textures as soon as this module loads,
// before the component renders.
useGLTF.preload(bottleModelUrl);
useTexture.preload(flavourTextureUrls);

export default VitaPeachBottle
