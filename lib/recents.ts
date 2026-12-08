export interface Recent {
  href: string;
  label: string;
  sub: string;
}

const KEY = "vyta_admin_recents";

export function loadRecents(): Recent[] {
  try {
    return JSON.parse(localStorage.getItem(KEY) ?? "[]") as Recent[];
  } catch {
    return [];
  }
}

export function pushRecent(r: Recent): Recent[] {
  const list = [r, ...loadRecents().filter((x) => x.href !== r.href)].slice(0, 5);
  localStorage.setItem(KEY, JSON.stringify(list));
  return list;
}
