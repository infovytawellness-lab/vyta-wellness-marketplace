"use client";

// Shown in place of a products page that failed to load, e.g. when the API can't be reached.
export default function ProductsError({ retry }: { error: unknown; retry: () => void }) {
  return (
    <div className="products--page" role="alert">
      <h1 className="products--title">Something went wrong</h1>
      <p>We couldn&apos;t load the products. Please try again.</p>
      <button type="button" onClick={() => retry()} className="cursor-pointer underline">
        Try again
      </button>
    </div>
  );
}
