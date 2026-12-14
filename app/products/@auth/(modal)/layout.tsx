import AuthCard from "@/components/auth/AuthCard";
import AuthModal from "@/components/auth/AuthModal";

// Shared by the intercepted /sign-in and /sign-up, so the modal and card stay mounted
// when switching between them, which lets AuthCard slide instead of remounting.
export default function AuthModalLayout({ children }: { children: React.ReactNode }) {
  return (
    <AuthModal>
      <AuthCard />
      {children}
    </AuthModal>
  );
}
