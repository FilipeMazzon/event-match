"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { useAuth } from "@/components/AuthProvider";
import { homePath } from "@/lib/routes";

const FEATURES = [
  {
    icon: "🎟️",
    title: "Event first",
    text: "Say you're going to a show and swipe only the people who will actually be there.",
  },
  {
    icon: "💞",
    title: "Matches across events",
    text: "Liked someone at last week's gig? If they like you back at another event, it's still a match.",
  },
  {
    icon: "🔄",
    title: "Second chances",
    text: "Passed on someone? They come back to your pool after a month, at every event.",
  },
  {
    icon: "🏳️‍🌈",
    title: "Inclusive by design",
    text: "Men, women, trans men and trans women: match with exactly who you're into, for hobbies, friendship, dating or something serious.",
  },
];

export default function HomePage() {
  const { user, loading } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (!loading && user) router.replace(homePath(user));
  }, [loading, user, router]);

  return (
    <>
      <section className="hero">
        <span className="badge badge-live">Dating for people who go out</span>
        <h1>
          Meet the people <span className="gradient-text">at the events you love</span>
        </h1>
        <p className="muted lead">
          Join a concert, swipe the people who&apos;ll be there and match before the first song.
        </p>
        <div className="row center-row">
          <Link href="/register" className="btn btn-primary">
            Create your profile
          </Link>
          <Link href="/login" className="btn">
            I already have an account
          </Link>
        </div>
      </section>
      <section className="grid section">
        {FEATURES.map((feature) => (
          <div key={feature.title} className="card stack-sm">
            <span className="feature-icon">{feature.icon}</span>
            <h3>{feature.title}</h3>
            <p className="muted">{feature.text}</p>
          </div>
        ))}
      </section>
    </>
  );
}

