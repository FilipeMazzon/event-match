"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useAuth } from "./AuthProvider";

export function NavBar() {
  const { user, logout } = useAuth();
  const pathname = usePathname();
  const router = useRouter();

  const links = user
    ? [
        { href: "/events", label: "Events" },
        { href: "/matches", label: "Matches" },
        { href: "/host", label: user.role === "user" ? "Become a host" : "Host" },
        ...(user.role === "admin" ? [{ href: "/admin", label: "Admin" }] : []),
        { href: "/profile", label: "Profile" },
      ]
    : [];

  return (
    <header className="nav">
      <div className="nav-inner">
        <Link href="/" className="brand">
          EventMatch
        </Link>
        <nav className="nav-links">
          {links.map((link) => (
            <Link
              key={link.href}
              href={link.href}
              className={`nav-link ${pathname?.startsWith(link.href) ? "active" : ""}`}
            >
              {link.label}
            </Link>
          ))}
        </nav>
        {user ? (
          <div className="nav-user">
            <span>{user.profile?.displayName ?? user.email}</span>
            <button
              className="btn"
              onClick={() => {
                logout();
                router.push("/login");
              }}
            >
              Log out
            </button>
          </div>
        ) : (
          <div className="nav-user">
            <Link href="/login" className="btn">
              Log in
            </Link>
            <Link href="/register" className="btn btn-primary">
              Sign up
            </Link>
          </div>
        )}
      </div>
    </header>
  );
}

