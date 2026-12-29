/** An amount as text, e.g. (41.36, "AED") -> "AED 41.36". `currency` is an ISO 4217 code. */
export const formatPrice = (amount: number, currency: string) =>
  new Intl.NumberFormat("en-US", { style: "currency", currency }).format(amount);

/** Same as formatPrice without the currency, e.g. (41.36, "AED") -> "41.36". For showing the
 *  currency as an icon beside it. */
export const formatAmount = (amount: number, currency: string) =>
  new Intl.NumberFormat("en-US", { style: "currency", currency })
    .formatToParts(amount)
    .filter(({ type }) => type !== "currency")
    .map(({ value }) => value)
    .join("")
    .trim();
