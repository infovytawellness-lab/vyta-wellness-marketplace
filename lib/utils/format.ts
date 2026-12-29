/** An amount as text, e.g. (41.36, "AED") -> "AED 41.36". `currency` is an ISO 4217 code. */
export const formatPrice = (amount: number, currency: string) =>
  new Intl.NumberFormat("en-US", { style: "currency", currency }).format(amount);
