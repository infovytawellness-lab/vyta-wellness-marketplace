"use client";

import { useRef } from "react";
import * as THREE from "three";
import { type GLTF } from "three-stdlib";
import { useFrame, type ThreeElements } from "@react-three/fiber";
import {
  Decal,
  MeshTransmissionMaterial,
  useGLTF,
  useTexture,
} from "@react-three/drei";
import { easing } from "maath";
import { useSnapshot } from "valtio";
import { state } from "@/lib/store/homeStore";

// Served from /public/models
const shirtModel = "/models/shirt_baked_collapsed.glb";

type GLTFResult = GLTF & {
  nodes: { T_Shirt_male: THREE.Mesh };
  materials: { lambert1: THREE.MeshStandardMaterial };
};

// Glass version of the shirt: same geometry + decal as Shirt.tsx,
// but the model's own lambert1 material is replaced with a transmission (glass) material.
const ShirtV2 = (props: ThreeElements["mesh"]) => {
  const snap = useSnapshot(state);
  const texture = useTexture(snap.decal.src);
  const { nodes } = useGLTF(shirtModel) as unknown as GLTFResult;

  const meshRef = useRef<THREE.Mesh>(null);

  // Smoothly tint the glass toward the selected color
  useFrame((_, delta) => {
    const glass = meshRef.current?.material as THREE.MeshPhysicalMaterial | undefined;
    if (glass) {
      easing.dampC(glass.color, snap.color, 0.25, delta);
    }
  });

  return (
    <mesh
      castShadow
      geometry={nodes.T_Shirt_male.geometry}
      {...props}
      ref={meshRef}
      dispose={null}
    >
      <MeshTransmissionMaterial
        transmission={1} // fully see-through
        thickness={0.2} // how thick the glass "feels" (affects refraction)
        roughness={0.05} // 0 = clear glass, higher = frosted
        ior={1.5} // index of refraction of real glass
        chromaticAberration={0.04} // subtle rainbow edges
        anisotropicBlur={0.1}
        distortion={0}
        samples={6} // quality vs. performance
        resolution={512}
        backside // render inner side too, looks better on thin cloth geometry
        backsideThickness={0.1}
      />
      <Decal
        position={[0, 0.04, 0.15]}
        rotation={[0, 0, 0]}
        scale={0.15}
        map={texture}
      />
    </mesh>
  );
};

useGLTF.preload(shirtModel);

export default ShirtV2;
