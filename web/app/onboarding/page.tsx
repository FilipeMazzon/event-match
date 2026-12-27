"use client";

import { useRouter } from "next/navigation";
import { useAuth } from "@/components/AuthProvider";
import { ProfileForm } from "@/components/ProfileForm";
import { RequireAuth } from "@/components/RequireAuth";
import { api } from "@/lib/api";
import type { User } from "@/lib/types";

export default function OnboardingPage() {
  return <RequireAuth requireOnboarding={false}>{(user) => <Onboarding user={user} />}</RequireAuth>;
}

function Onboarding({ user }: { user: User }) {
  const { setUser } = useAuth();
  const router = useRouter();

  return (
    <>
      <div className="page-header">
        <h1>Let&apos;s set up your profile</h1>
        <p>This is what people at your events will see. You can change it any time.</p>
      </div>
      <ProfileForm
        initial={user.profile}
        submitLabel="Start matching"
        onSubmit={async (input) => {
          setUser(await api.saveProfile(input));
          router.push("/events");
        }}
      />
    </>
  );
}

