import Image from "next/image";

export function VytaLogo({ size = 32 }: { size?: number }) {
  return <Image src="/vyta-wellness-mark.png" alt="" width={size} height={size} className="vyta-mark" unoptimized />;
}
