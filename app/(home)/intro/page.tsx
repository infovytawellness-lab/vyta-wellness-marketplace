import { IntroPlayer } from "@/components/intro/IntroPlayer";

/**
 * The intro is gated client-side by IntroAccessGuard (see layout.tsx), which
 * renders nothing on the server. The page is therefore never part of the
 * prerendered UI and cannot be validated for instant navigation.
 */
export const instant = false;

export default function IntroPage() {
  return <IntroPlayer />;
}
