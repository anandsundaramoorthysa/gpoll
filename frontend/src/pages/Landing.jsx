import { Link } from "react-router-dom";
import { useAuth } from "../hooks/useAuth";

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
        <div style={{ display: "flex", gap: 12, justifyContent: "center" }}>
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
