"use client";

import { Canvas } from "@react-three/fiber";
import { Center, Environment } from "@react-three/drei";
import { HomeCameraRig } from "../camera/HomeCameraRig";
import HomeBackdrop from "../backdrop/HomeBackdrop";
import Shirt from "../models/Shirt";
import ShirtV2 from "../models/ShirtV2";
import VitaPeachBottle from "../models/VitaPeachBottle";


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
    </HomeCameraRig>
  </Canvas>
)

