import { theme } from "../theme";

export const Button = ({ label }: { label: string }) => (
  <button style={{ background: "var(--button-bg)", color: "var(--button-ink)", padding: theme.space.small }}>{label}</button>
);
