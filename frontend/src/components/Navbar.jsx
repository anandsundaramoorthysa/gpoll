import { Link, useNavigate } from "react-router-dom";
import { useAuth } from "../hooks/useAuth";
import LogoMark from "./LogoMark";

export default function Navbar() {
  const { isAuthed, logout } = useAuth();
  const navigate = useNavigate();

  return (
    <header style={{ borderBottom: "1px solid var(--color-border)", background: "var(--color-surface)" }}>
      <div className="container" style={{ display: "flex", alignItems: "center", justifyContent: "space-between", height: 64 }}>
        <Link to="/" style={{ display: "flex", alignItems: "center", gap: 10, fontWeight: 800, fontSize: "1.2rem", color: "var(--color-text)" }}>
          <LogoMark size={30} />
          <span>
            <span style={{ color: "var(--color-primary)" }}>G</span>Poll
          </span>
        </Link>
        <nav style={{ display: "flex", gap: 12, alignItems: "center" }}>
          {isAuthed ? (
            <>
              <Link to="/dashboard" className="btn btn-ghost">Dashboard</Link>
              <button
                className="btn btn-primary"
                onClick={() => {
                  logout();
                  navigate("/");
                }}
              >
                Log out
              </button>
            </>
          ) : (
            <>
              <Link to="/login" className="btn btn-ghost">Log in</Link>
              <Link to="/signup" className="btn btn-primary">Sign up</Link>
            </>
          )}
        </nav>
      </div>
    </header>
  );
}
