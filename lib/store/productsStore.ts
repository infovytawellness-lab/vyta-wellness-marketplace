import { proxy } from "valtio";

const productsState = proxy({
  // Sidebar is hidden by default; the header menu button toggles it.
  sidebarOpen: false,
});

export { productsState };
