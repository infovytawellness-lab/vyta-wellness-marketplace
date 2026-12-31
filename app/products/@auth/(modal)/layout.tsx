import AuthCard from "@/components/auth/AuthCard";
import AuthModal from "@/components/auth/AuthModal";
import { GuestOnlyGuard } from "@/components/guards/GuestOnlyGuard";

// Shared by the intercepted /sign-in and /sign-up, so the modal and card stay mounted
// when switching between them, which lets AuthCard slide instead of remounting.
// Signed-in users never see it: the guard closes it.
export default function AuthModalLayout({ children }: { children: React.ReactNode }) {
  return (
    <>
      <GuestOnlyGuard inModal>
        <AuthModal>
          <AuthCard />
        </AuthModal>
      </GuestOnlyGuard>
      {/* The pages are empty. Outside the guard, which renders nothing on the server: Next.js
          reports an error in development for a page that is never rendered. */}
      {children}
    </>
  );
}
