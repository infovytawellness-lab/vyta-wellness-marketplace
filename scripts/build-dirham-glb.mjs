/**
 * Extrudes public/svg/uae-dirham.svg into public/models/uae-dirham.glb, the currency sign of the
 * 3D price on the home page. Run it again after changing the SVG:
 *
 *   node scripts/build-dirham-glb.mjs
 *
 * The model is 1 unit tall, with its bottom left corner at the origin and its depth centered on
 * z = 0. It has two materials: "Front" (the flat faces) and "Side" (the walls and bevel).
 */
import { readFileSync, writeFileSync } from "node:fs";
import * as THREE from "three";
import { GLTFExporter } from "three/examples/jsm/exporters/GLTFExporter.js";
import { SVGLoader } from "three/examples/jsm/loaders/SVGLoader.js";
import { mergeVertices } from "three/examples/jsm/utils/BufferGeometryUtils.js";

const SVG_FILE = new URL("../public/svg/uae-dirham.svg", import.meta.url);
const GLB_FILE = new URL("../public/models/uae-dirham.glb", import.meta.url);

// Same proportions as the digits, see DEPTH and BEVEL in components/fiber/models/FloatingPrice.tsx.
const DEPTH = 0.2;
const BEVEL = 0.008;
// Outline points closer than this are dropped. The SVG has many tiny curves, which would make the
// file huge and the bevel spiky.
const MIN_EDGE = 0.008;

// SVGLoader and GLTFExporter use these browser classes, which Node doesn't have. The icon is a
// single <path>, so the parser only has to hand that element over.
globalThis.DOMParser = class {
  parseFromString(text) {
    const paths = [...text.matchAll(/<path\b[^>]*?\sd="([^"]+)"/g)];
    if (paths.length !== 1) throw new Error(`Expected one <path>, found ${paths.length}`);
    const attributes = { d: paths[0][1], fill: "#000" };
    return {
      querySelectorAll: () => [], // looked up for gradients; there are none
      documentElement: {
        nodeType: 1,
        nodeName: "path",
        style: {},
        childNodes: [],
        hasAttribute: (name) => name in attributes,
        getAttribute: (name) => attributes[name] ?? null,
      },
    };
  }
};
globalThis.FileReader = class {
  async readAsArrayBuffer(blob) {
    this.result = await blob.arrayBuffer();
    this.onloadend();
  }
};

const { paths } = new SVGLoader().parse(readFileSync(SVG_FILE, "utf8"));
const outlines = paths
  .flatMap((path) => path.toShapes())
  .map((shape) => shape.extractPoints(6));

const bounds = new THREE.Box2().setFromPoints(outlines.flatMap(({ shape }) => shape));
const height = bounds.max.y - bounds.min.y;
// SVG's y axis points down, so flip it while scaling to 1 unit tall.
const toModel = ({ x, y }) =>
  new THREE.Vector2((x - bounds.min.x) / height, (bounds.max.y - y) / height);
const clean = (points) => {
  const kept = [];
  for (const point of points.map(toModel)) {
    if (!kept.length || point.distanceTo(kept.at(-1)) > MIN_EDGE) kept.push(point);
  }
  if (kept[0].distanceTo(kept.at(-1)) <= MIN_EDGE) kept.pop(); // the outline is closed
  return kept;
};

const shapes = outlines.map(({ shape, holes }) => {
  const result = new THREE.Shape(clean(shape));
  result.holes = holes.map((hole) => new THREE.Path(clean(hole)));
  return result;
});

const extruded = new THREE.ExtrudeGeometry(shapes, {
  depth: DEPTH - 2 * BEVEL,
  bevelThickness: BEVEL,
  bevelSize: BEVEL,
  bevelOffset: -BEVEL, // bevel inwards, so the outline keeps the SVG's exact size
  bevelSegments: 2,
});
extruded.translate(0, 0, BEVEL - DEPTH / 2);
extruded.deleteAttribute("uv");
const geometry = mergeVertices(extruded);

const mesh = new THREE.Mesh(geometry, [
  new THREE.MeshStandardMaterial({ name: "Front", color: "#111111", roughness: 0.4 }),
  new THREE.MeshStandardMaterial({ name: "Side", color: "#111111", roughness: 0.4 }),
]);
mesh.name = "UaeDirham";

const glb = await new GLTFExporter().parseAsync(mesh, { binary: true });
writeFileSync(GLB_FILE, Buffer.from(glb));

geometry.computeBoundingBox();
const { min, max } = geometry.boundingBox;
console.log(`uae-dirham.glb: ${(glb.byteLength / 1024).toFixed(0)} KB`, min.toArray(), max.toArray());
