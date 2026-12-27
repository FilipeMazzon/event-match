import type { Gender, Intention } from "./types";

export const GENDERS: { value: Gender; label: string }[] = [
  { value: "man", label: "Man" },
  { value: "woman", label: "Woman" },
  { value: "trans_man", label: "Trans man" },
  { value: "trans_woman", label: "Trans woman" },
];

export const INTENTIONS: { value: Intention; label: string; emoji: string }[] = [
  { value: "hobbies", label: "Hobby partners", emoji: "🎸" },
  { value: "friendship", label: "Friendship", emoji: "🤝" },
  { value: "dating", label: "Dating", emoji: "💘" },
  { value: "casual", label: "Something casual", emoji: "🔥" },
  { value: "serious_relationship", label: "Serious relationship", emoji: "💍" },
];

export function genderLabel(value: string): string {
  return GENDERS.find((g) => g.value === value)?.label ?? value;
}

export function intentionLabel(value: string): string {
  const intention = INTENTIONS.find((i) => i.value === value);
  return intention ? `${intention.emoji} ${intention.label}` : value;
}

