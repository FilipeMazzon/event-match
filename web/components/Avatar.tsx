interface Props {
  name: string;
  photoUrl?: string;
  size?: number;
}

export function Avatar({ name, photoUrl, size = 56 }: Props) {
  const style = { width: size, height: size, fontSize: size / 2.6 };
  if (photoUrl) {
    return <img src={photoUrl} alt={name} className="avatar" style={style} />;
  }
  const initials = name
    .split(/\s+/)
    .map((part) => part.charAt(0))
    .join("")
    .slice(0, 2)
    .toUpperCase();
  return (
    <div className="avatar" style={style} aria-hidden>
      {initials}
    </div>
  );
}

