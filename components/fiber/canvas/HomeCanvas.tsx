"use client";

import { Suspense } from "react";
import { Canvas } from "@react-three/fiber";
import { Center, Environment } from "@react-three/drei";
import { HomeCameraRig } from "../camera/HomeCameraRig";
import HomeBackdrop from "../backdrop/HomeBackdrop";
import Shirt from "../models/Shirt";
import ShirtV2 from "../models/ShirtV2";
import VitaPeachBottle from "../models/VitaPeachBottle";
import FloatingPrice from "../models/FloatingPrice";
import { homeProduct } from "@/lib/store/homeStore";


export const HomeCanvas = ({
  position = [0, 0, 2.5],
  fov = 25,
}:{
  position?: [number, number, number];
  fov?: number;
})=>(
  <Canvas 
    className="home-camera"
    shadows
    camera={{position, fov}}
    gl={{preserveDrawingBuffer:true}}
    >
    <ambientLight intensity={0.1 * Math.PI} />
    <Environment files="/hdrs/potsdamer_platz_1k.hdr" />
    <HomeCameraRig>
      <HomeBackdrop />
      <Center>
        <VitaPeachBottle />
      </Center>
      {/* Own Suspense, so the bottle doesn't wait for the font and the dirham model */}
      <Suspense fallback={null}>
        <FloatingPrice amount={homeProduct.sizes[0].price} currency={homeProduct.currency} />
      </Suspense>
    </HomeCameraRig>
  </Canvas>
)

