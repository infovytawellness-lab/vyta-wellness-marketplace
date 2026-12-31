import type { Metadata } from "next";
import { AuthGuard } from "@/components/guards/AuthGuard";

export const metadata: Metadata = {
  title: "Profile | Vyta",
};

// Under /products so it shares that layout: header, sidebar and the sign-in modal.
// TODO: the profile itself. Load it from the API in the browser with the session's access token:
// anything rendered here on the server is sent to signed-out visitors too, just not shown.
export default function ProfilePage() {
  return (
    <AuthGuard>
      <div className="products--page">
        <h1 className="products--title">Profile</h1>
      </div>
    </AuthGuard>
  );
}
