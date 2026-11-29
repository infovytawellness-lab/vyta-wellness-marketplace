"use client";

import { useRef, type ComponentRef } from 'react';
import * as THREE from "three";
import { useFrame } from '@react-three/fiber';
import { 
    AccumulativeShadows, 
    RandomizedLight
} from '@react-three/drei';
import { easing } from "maath";
import { useSnapshot } from 'valtio';
import { state } from "@/lib/store/homeStore";

const HomeBackdrop = () => {
    const shadows = useRef<ComponentRef<typeof AccumulativeShadows>>(null!);
    const snap = useSnapshot(state);
    useFrame((_, delta) =>
        easing.dampC(
            shadows.current.getMesh().material.color as THREE.Color,
            snap.curBackdropColor,
            0.25,
            delta,
          ),
    );
  return (
    <AccumulativeShadows
      ref={shadows}
      temporal
      frames={60}
      alphaTest={0.85}
      scale={10}
      rotation={[Math.PI / 2, 0, 0]}
      position={[0, 0, -0.14]}
    >
      <RandomizedLight
        amount={4}
        radius={9}
        intensity={0.55 * Math.PI}
        ambient={0.25}
        position={[5, 5, -10]}
      />
      <RandomizedLight
        amount={4}
        radius={5}
        intensity={0.25 * Math.PI}
        ambient={0.55}
        position={[-5, 5, -9]}
      />
    </AccumulativeShadows>
  )
}

export default HomeBackdrop