const priceFormat = new Intl.NumberFormat("en-US", { style: "currency", currency: "USD" });

/** A US dollar amount as text, e.g. 41.36 -> "$41.36". */
export const formatPrice = (amount: number) => priceFormat.format(amount);
