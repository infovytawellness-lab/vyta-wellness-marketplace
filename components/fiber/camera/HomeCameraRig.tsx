"use client";

import { ReactNode, useEffect, useRef } from "react";
import * as THREE from "three";
import { useFrame, useThree } from "@react-three/fiber";
import { easing } from "maath";
import { useSnapshot } from "valtio";
import { state } from "../../../lib/store/homeStore";
import "./HomeCameraRig.css";



export const HomeCameraRig = ({ children }: { children: ReactNode }) => {
  
  const group = useRef<THREE.Group>(null!);
  const snap = useSnapshot(state);

  const cameraPosition = useRef(new THREE.Vector3());
  const size = useThree((s) => s.size);
  const canvas = useThree((s) => s.gl.domElement);
  const config = useRef({ x: 0, y: 0, z: 2, introOffset: 0.25 });

  // Read the CSS variables (from the .home-camera class on <Canvas>) only when
  // the canvas size changes, since breakpoints can only change then.
  useEffect(() => {
    const styles = getComputedStyle(canvas);
    const read = (name: string, fallback: number) => {
      const value = parseFloat(styles.getPropertyValue(name));
      return Number.isFinite(value) ? value : fallback;
    };
    config.current = {
      x: read("--camera-x", 0),
      y: read("--camera-y", 0),
      z: read("--camera-z", 2),
      introOffset: read("--camera-intro-offset", 0.25),
    };
  }, [canvas, size.width, size.height]);

  useFrame((state, delta) => {
    const { x, y, z, introOffset } = config.current;

    // Visible width at the model (z = 0) when the camera sits at distance z.
    // state.viewport.width can't be used here: R3F only recalculates it on
    // resize, from wherever the camera happened to be at that moment.
    const camera = state.camera as THREE.PerspectiveCamera;
    const visibleWidth =
      2 * z * Math.tan(THREE.MathUtils.degToRad(camera.fov / 2)) * camera.aspect;

    cameraPosition.current.set(
      snap.intro ? x - visibleWidth * introOffset : x,
      y,
      z
    );

    easing.damp3(
      state.camera.position,
      cameraPosition.current,
      0.25,
      delta
    );

    easing.dampE(
      group.current.rotation,
      [state.pointer.y / 10, -state.pointer.x / 5, 0],
      0.25,
      delta
    );
  });

  return <group ref={group}>{children}</group>;
};