import { Link } from "react-router-dom";

function LostLinkIllustration() {
  return (
    <svg width="96" height="72" viewBox="0 0 96 72" fill="none" style={{ margin: "0 auto 8px" }}>
      <path
        d="M22 50c-9 0-16-7-16-16s7-16 16-16h8"
        stroke="var(--color-primary)"
        strokeWidth="4"
        strokeLinecap="round"
      />
      <path
        d="M74 22c9 0 16 7 16 16s-7 16-16 16h-8"
        stroke="var(--color-accent)"
        strokeWidth="4"
        strokeLinecap="round"
      />
      <path d="M36 42 60 30" stroke="var(--color-border)" strokeWidth="4" strokeLinecap="round" strokeDasharray="2 6" />
      <circle cx="33" cy="44" r="5" fill="var(--color-primary)" />
      <circle cx="63" cy="28" r="5" fill="var(--color-accent)" />
    </svg>
  );
}

export default function NotFound() {
  return (
    <div className="page">
      <div className="container" style={{ textAlign: "center" }}>
        <LostLinkIllustration />
        <h1>404</h1>
        <p className="muted">That page doesn't exist.</p>
        <Link to="/" className="btn btn-primary">Back home</Link>
      </div>
    </div>
  );
}
