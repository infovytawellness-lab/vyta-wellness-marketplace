"use client";

import * as THREE from "three";
import { type GLTF } from "three-stdlib";
import { type ThreeElements } from '@react-three/fiber'
import { 
    useGLTF
} from '@react-three/drei';
import { useEffect } from "react";
import { state } from "@/lib/store/homeStore";

// Served from /public/models
const vitaPeachBottleModel = "/models/LargeBottle_Peach.glb";

type GLTFResult = GLTF & {
  nodes: { Bottle_lowres: THREE.Mesh };
  materials: { M_Bottle: THREE.MeshStandardMaterial };
};

const VitaPeachBottle = (props: ThreeElements["mesh"]) => {

    const { nodes, materials } = useGLTF(vitaPeachBottleModel) as unknown as GLTFResult;

    // Tint the backdrop peach while this bottle is shown; restore on unmount
    useEffect(() => {
        const previous = state.curBackdropColor;
        state.curBackdropColor = "#dd936c";
        return () => {
            state.curBackdropColor = previous;
        };
    }, []);

  return (
    <mesh
        castShadow
        geometry={nodes.Bottle_lowres.geometry}
        material={materials.M_Bottle}
        material-roughness={1}
        scale={0.05}
        {...props}
        dispose={null}
        />
  )
}

export default VitaPeachBottle