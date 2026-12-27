// Types mirroring the Go API read models (internal/application/views.go).

export type Role = "user" | "host" | "admin";
export type Gender = "man" | "woman" | "trans_man" | "trans_woman";
export type Intention = "hobbies" | "friendship" | "dating" | "casual" | "serious_relationship";
export type Direction = "like" | "dislike";
export type EventPhase = "upcoming" | "live" | "closed";
export type HostApplicationStatus = "pending" | "approved" | "rejected";

export interface Profile {
  displayName: string;
  birthDate: string;
  age: number;
  bio: string;
  gender: Gender;
  interestedIn: Gender[];
  intentions: Intention[];
  hobbies: string[];
  photoUrl: string;
}

export interface User {
  id: string;
  email: string;
  role: Role;
  onboarded: boolean;
  profile?: Profile;
  createdAt: string;
}

export interface AuthResponse {
  token: string;
  expiresAt: string;
  user: User;
}

export interface EventSummary {
  id: string;
  title: string;
  description: string;
  band: string;
  startsAt: string;
  swipingClosesAt: string;
  venue: string;
  address: string;
  city: string;
  hostId: string;
  hostName: string;
  attendeeCount: number;
  attending: boolean;
  isHost: boolean;
  phase: EventPhase;
}

export interface Person {
  id: string;
  displayName: string;
  age: number;
  gender: Gender;
  bio: string;
  intentions: Intention[];
  hobbies: string[];
  photoUrl: string;
  sharedIntentions: Intention[];
  sharedHobbies: string[];
}

export interface Match {
  id: string;
  matchedAt: string;
  eventId: string;
  eventTitle: string;
  partner: Person;
}

export interface SwipeResult {
  direction: Direction;
  matched: boolean;
  match?: Match;
  returnsToPoolAt?: string;
}

export interface HostApplication {
  id: string;
  userId: string;
  applicantName: string;
  applicantEmail: string;
  motivation: string;
  status: HostApplicationStatus;
  reviewNote: string;
  submittedAt: string;
  reviewedAt?: string;
}

export interface ProfileInput {
  displayName: string;
  birthDate: string;
  bio: string;
  gender: Gender | "";
  interestedIn: Gender[];
  intentions: Intention[];
  hobbies: string[];
  photoUrl: string;
}

export interface CreateEventInput {
  title: string;
  description: string;
  band: string;
  startsAt: string;
  venue: string;
  address: string;
  city: string;
}

