// The home page, shown at "/" by a rewrite in next.config.ts. It has its own segment because of
// the sign-in modal: Next.js makes routes intercepted from "/" apply to every page of the site,
// which broke the modal under /products and the full /sign-in page.
export default function HomeLayout({ children, auth }: LayoutProps<"/home">) {
  return (
    <>
      {children}
      {/* Sign-in / sign-up modal: filled only when those routes are opened from here (see @auth). */}
      {auth}
    </>
  );
}
