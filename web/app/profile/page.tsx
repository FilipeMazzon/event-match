"use client";

import { useState } from "react";
import { useAuth } from "@/components/AuthProvider";
import { ProfileForm } from "@/components/ProfileForm";
import { RequireAuth } from "@/components/RequireAuth";
import { api } from "@/lib/api";
import type { User } from "@/lib/types";

export default function ProfilePage() {
  return <RequireAuth>{(user) => <EditProfile user={user} />}</RequireAuth>;
}

function EditProfile({ user }: { user: User }) {
  const { setUser } = useAuth();
  const [saved, setSaved] = useState(false);

  return (
    <>
      <div className="page-header">
        <h1>Your profile</h1>
        <div className="row">
          <span className="muted">{user.email}</span>
          <span className={`badge badge-${user.role}`}>{user.role}</span>
        </div>
      </div>
      {saved && <div className="alert alert-success" style={{ marginBottom: 16 }}>Profile saved.</div>}
      <ProfileForm
        initial={user.profile}
        submitLabel="Save profile"
        onSubmit={async (input) => {
          setUser(await api.saveProfile(input));
          setSaved(true);
          window.scrollTo({ top: 0, behavior: "smooth" });
        }}
      />
    </>
  );
}

