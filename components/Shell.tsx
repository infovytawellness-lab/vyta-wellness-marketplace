"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState, type ReactNode } from "react";
import { api } from "@/lib/api";
import { initials } from "@/lib/format";
import { labelForPath, notifyHashChange } from "@/lib/nav";
import { loadRecents, pushRecent, type Recent } from "@/lib/recents";
import { useAuth } from "./AuthProvider";
import { CommandPalette } from "./CommandPalette";
import {
  IconBook, IconBox, IconChevronDown, IconChevronRight, IconChevronsUpDown, IconClock, IconHelp, IconLogout,
  IconOverview, IconPulse, IconSearch, IconSidebar, IconUser, IconUsers,
} from "./Icons";
import { Popover, Spinner } from "./ui";
import { VytaLogo } from "./VytaLogo";

type Group = { id: string; label: string; icon: ReactNode; items: { href: string; label: string }[] };

const GROUPS: Group[] = [
  { id: "catalog", label: "Catalog", icon: <IconBox />, items: [
    { href: "/products", label: "Products" },
    { href: "/products#add", label: "Add product" },
    { href: "/products#import", label: "Import / Export" },
  ] },
  { id: "accounts", label: "Accounts", icon: <IconUsers />, items: [
    { href: "/account", label: "My account" },
    { href: "/account#methods", label: "Sign-in methods" },
    { href: "/accounts/new", label: "Create account" },
  ] },
  { id: "system", label: "System", icon: <IconPulse />, items: [
    { href: "/system/health", label: "Health" },
    { href: "/system/api", label: "API reference" },
  ] },
];

export function Shell({ children }: { children: ReactNode }) {
  const { ready, session, user, signOut } = useAuth();
  const router = useRouter();
  const pathname = usePathname();
  const [palette, setPalette] = useState(false);
  const [collapsed, setCollapsed] = useState(false);
  const [mobileNav, setMobileNav] = useState(false);
  const [recents, setRecents] = useState<Recent[]>([]);
  const [open, setOpen] = useState<Record<string, boolean>>({ recents: true, catalog: true, accounts: false, system: false });
  const [apiUp, setApiUp] = useState<boolean | null>(null);
  const [hash, setHash] = useState("");

  useEffect(() => {
    if (ready && !session) router.replace("/login");
  }, [ready, session, router]);

  // Track recents + expand the group that holds the current page.
  useEffect(() => {
    const info = labelForPath(pathname);
    setRecents(info ? pushRecent({ href: pathname, ...info }) : loadRecents());
    const g = GROUPS.find((g) => g.items.some((i) => pathname === i.href.split("#")[0] || pathname.startsWith(i.href.split("#")[0] + "/")));
    if (g) setOpen((o) => ({ ...o, [g.id]: true }));
    setHash(window.location.hash);
    setMobileNav(false);
  }, [pathname]);

  useEffect(() => {
    const onHash = () => setHash(window.location.hash);
    window.addEventListener("hashchange", onHash);
    return () => window.removeEventListener("hashchange", onHash);
  }, []);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setPalette((p) => !p);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  useEffect(() => {
    let alive = true;
    const check = () => api.healthz().then((r) => alive && setApiUp(r.ok));
    check();
    const t = setInterval(check, 30000);
    return () => {
      alive = false;
      clearInterval(t);
    };
  }, []);

  if (!ready || !session || !user) {
    return <div className="full-center"><Spinner label="Checking your session…" /></div>;
  }

  const isActive = (href: string) => {
    const [path, h] = href.split("#");
    if (h) return pathname === path && hash === `#${h}`;
    if (path === "/") return pathname === "/";
    return (pathname === path || pathname.startsWith(path + "/")) && (hash === "" || !GROUPS.some((g) => g.items.some((i) => i.href === `${path}${hash}`)));
  };

  const displayName = `${user.first_name} ${user.last_name}`.trim() || user.username || user.email;

  return (
    <div className={`shell ${collapsed ? "is-collapsed" : ""} ${mobileNav ? "mobile-open" : ""}`}>
      {mobileNav && <div className="mobile-scrim" onClick={() => setMobileNav(false)} />}
      <aside className="sidebar">
        <div className="sidebar-top">
          <Popover
            width={240}
            trigger={(open, toggle) => (
              <button type="button" className="account-switch" onClick={toggle} aria-expanded={open}>
                <VytaLogo />
                <span className="account-brand">
                  <span className="account-name">Vyta Wellness</span>
                  <span className="account-caption">Marketplace Admin</span>
                </span>
                <IconChevronsUpDown size={14} className="muted" />
              </button>
            )}
          >
            {() => (
              <div className="menu">
                <div className="menu-label">Organisation</div>
                <div className="menu-item is-static"><VytaLogo size={18} /> Vyta Wellness Marketplace <span className="badge badge-neutral">admin</span></div>
              </div>
            )}
          </Popover>
        </div>

        <div className="sidebar-scroll">
          <button className="quick-search" onClick={() => setPalette(true)}>
            <IconSearch size={15} />
            <span>Quick search…</span>
            <kbd>Ctrl K</kbd>
          </button>

          <Link href="/system/api" className="back-link">
            <IconBook size={15} /> API reference
          </Link>

          <nav className="nav">
            <Link href="/" className={`nav-item ${isActive("/") ? "active" : ""}`} onClick={() => setMobileNav(false)}>
              <IconOverview /> <span>Overview</span>
            </Link>

            <button className="nav-item" onClick={() => setOpen((o) => ({ ...o, recents: !o.recents }))}>
              <IconClock /> <span>Recents</span>
              <IconChevronDown size={14} className={`chev ${open.recents ? "" : "rot"}`} />
            </button>
            {open.recents && (
              <div className="nav-sub recents">
                {recents.length === 0 && <div className="recent-empty">Pages you visit appear here</div>}
                {recents.map((r) => (
                  <Link key={r.href} href={r.href} className="recent">
                    <span>{r.label}</span>
                    <small>{r.sub}</small>
                  </Link>
                ))}
              </div>
            )}

            {GROUPS.map((g) => (
              <div key={g.id}>
                <button className="nav-item" onClick={() => setOpen((o) => ({ ...o, [g.id]: !o[g.id] }))}>
                  {g.icon} <span>{g.label}</span>
                  {open[g.id] ? <IconChevronDown size={14} className="chev" /> : <IconChevronRight size={14} className="chev" />}
                </button>
                {open[g.id] && (
                  <div className="nav-sub">
                    {g.items.map((i) => (
                      <Link key={i.href} href={i.href} className={`nav-subitem ${isActive(i.href) ? "active" : ""}`} onClick={() => { setHash(i.href.includes("#") ? "#" + i.href.split("#")[1] : ""); setMobileNav(false); notifyHashChange(i.href); }}>
                        {i.label}
                      </Link>
                    ))}
                  </div>
                )}
              </div>
            ))}
          </nav>
        </div>

        <div className="sidebar-foot">
          <button className="icon-btn" onClick={() => setCollapsed((c) => !c)} aria-label="Toggle sidebar" title="Toggle sidebar">
            <IconSidebar />
          </button>
        </div>
      </aside>

      {collapsed && (
        <button className="sidebar-reopen icon-btn" onClick={() => setCollapsed(false)} aria-label="Show sidebar">
          <IconSidebar />
        </button>
      )}

      <div className="main">
        <header className="topbar">
          <div className="crumb">
            <button className="icon-btn mobile-only" onClick={() => setMobileNav(true)} aria-label="Open navigation">
              <IconSidebar />
            </button>
            <span className="topbar-brand crumb-name"><VytaLogo size={22} /> Vyta Wellness</span>
            <span className="topbar-workspace crumb-name">Marketplace</span>
            <span className="pill">admin</span>
            <IconChevronsUpDown size={14} className="muted" />
          </div>
          <div className="topbar-right">
            <Link href="/system/health" className="top-link" title="GET /healthz">
              <span className={`dot ${apiUp === null ? "dot-gray" : apiUp ? "dot-green" : "dot-red"}`} />
              <span className="hide-sm">{apiUp === null ? "Checking API" : apiUp ? "API online" : "API offline"}</span>
            </Link>
            <Link href="/system/api" className="top-link">
              <IconHelp size={16} /> <span className="hide-sm">Support</span>
            </Link>
            <Popover
              align="right"
              width={250}
              trigger={(_, toggle) => (
                <button className="avatar-btn" onClick={toggle} aria-label="Account menu">
                  <span className="avatar">{initials(user.first_name, user.last_name, user.username ?? user.email)}</span>
                </button>
              )}
            >
              {(close) => (
                <div className="menu">
                  <div className="menu-user">
                    <strong>{displayName}</strong>
                    <span className="muted small">{user.email}</span>
                  </div>
                  <Link href="/account" className="menu-item" onClick={close}><IconUser size={15} /> My account</Link>
                  <button className="menu-item danger" onClick={async () => { close(); await signOut(); router.replace("/login"); }}>
                    <IconLogout size={15} /> Sign out
                  </button>
                </div>
              )}
            </Popover>
          </div>
        </header>
        <main className="content">{children}</main>
      </div>

      {palette && <CommandPalette onClose={() => setPalette(false)} />}
    </div>
  );
}
