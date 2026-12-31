import ProductLayout from "../products/layout";

// Same header and sidebar as the products pages. No sign-in modal: signed-out visitors never
// stay here (see AuthGuard in page.tsx).
export default function ProfileLayout({ children, params }: LayoutProps<"/profile">) {
  return (
    <ProductLayout params={params} auth={null}>
      {children}
    </ProductLayout>
  );
}
