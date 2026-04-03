interface StatusPillProps {
  active: boolean;
  label: string;
}

export function StatusPill({ active, label }: StatusPillProps) {
  return <span className={`status-pill ${active ? "active" : "idle"}`}>{label}</span>;
}
