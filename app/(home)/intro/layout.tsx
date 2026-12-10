import { IntroAccessGuard } from "@/components/guards/IntroAccessGuard";

export default function IntroLayout({ children }: LayoutProps<"/intro">) {
  return <IntroAccessGuard>{children}</IntroAccessGuard>;
}
