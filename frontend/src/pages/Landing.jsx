import { Link } from "react-router-dom";
import { useAuth } from "../hooks/useAuth";

function LivePollIllustration() {
  return (
    <svg width="220" height="140" viewBox="0 0 220 140" fill="none" style={{ margin: "28px auto 8px", display: "block" }}>
      <rect x="10" y="10" width="200" height="120" rx="14" fill="var(--color-surface)" stroke="var(--color-border)" strokeWidth="2" />
      <rect x="34" y="88" width="24" height="30" rx="4" fill="var(--color-primary)" />
      <rect x="70" y="64" width="24" height="54" rx="4" fill="var(--color-accent)" />
      <rect x="106" y="40" width="24" height="78" rx="4" fill="var(--color-primary)" />
      <rect x="142" y="76" width="24" height="42" rx="4" fill="var(--color-accent)" />
      <circle cx="178" cy="28" r="6" fill="var(--color-primary)">
        <animate attributeName="opacity" values="1;0.25;1" dur="1.6s" repeatCount="indefinite" />
      </circle>
      <text x="190" y="32" fontSize="11" fill="var(--color-text)" fontFamily="var(--font-sans)">live</text>
    </svg>
  );
}

export default function Landing() {
  const { isAuthed } = useAuth();

  return (
    <div className="page">
      <div className="container" style={{ textAlign: "center", maxWidth: 640 }}>
        <span className="badge">Live polling, zero refresh</span>
        <h1 style={{ fontSize: "2.6rem", lineHeight: 1.15, margin: "20px 0 12px" }}>
          Ask a question.<br />Watch answers roll in <span style={{ color: "var(--color-primary)" }}>live</span>.
        </h1>
        <p className="muted" style={{ fontSize: "1.05rem", marginBottom: 32 }}>
          Create a poll, share one link, and watch the results update instantly for everyone watching —
          no refresh, no delay.
        </p>
        <LivePollIllustration />
        <div style={{ display: "flex", gap: 12, justifyContent: "center", marginTop: 32 }}>
          <Link to={isAuthed ? "/dashboard" : "/signup"} className="btn btn-primary">
            {isAuthed ? "Go to dashboard" : "Create your first poll"}
          </Link>
          {!isAuthed && (
            <Link to="/login" className="btn btn-ghost">
              Log in
            </Link>
          )}
        </div>
      </div>
    </div>
  );
}
