import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { api } from "../api/client";
import { TrashIcon } from "../components/icons";

function EmptyPollsIcon() {
  return (
    <svg width="56" height="56" viewBox="0 0 56 56" fill="none" style={{ margin: "0 auto 16px" }}>
      <rect x="6" y="8" width="44" height="40" rx="6" stroke="var(--color-border)" strokeWidth="3" />
      <path d="M16 36V28" stroke="var(--color-primary)" strokeWidth="4" strokeLinecap="round" />
      <path d="M28 36V22" stroke="var(--color-accent)" strokeWidth="4" strokeLinecap="round" />
      <path d="M40 36V30" stroke="var(--color-primary)" strokeWidth="4" strokeLinecap="round" />
    </svg>
  );
}

export default function Dashboard() {
  const [polls, setPolls] = useState(null);
  const [error, setError] = useState("");
  const [deletingId, setDeletingId] = useState(null);

  useEffect(() => {
    api
      .myPolls()
      .then(setPolls)
      .catch((err) => setError(err.message));
  }, []);

  async function handleDelete(e, poll) {
    e.preventDefault();
    e.stopPropagation();
    if (!window.confirm(`Delete "${poll.question}"? This permanently removes the poll and all its votes.`)) {
      return;
    }
    setError("");
    setDeletingId(poll.id);
    try {
      await api.deletePoll(poll.id);
      setPolls((prev) => prev.filter((p) => p.id !== poll.id));
    } catch (err) {
      setError(err.message);
    } finally {
      setDeletingId(null);
    }
  }

  return (
    <div className="page">
      <div className="container">
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 24 }}>
          <h1 style={{ margin: 0 }}>Your polls</h1>
          <Link to="/create" className="btn btn-primary">+ New poll</Link>
        </div>

        {error && <p className="error-text">{error}</p>}

        {polls && polls.length === 0 && (
          <div className="card" style={{ textAlign: "center" }}>
            <EmptyPollsIcon />
            <p className="muted">You haven't created a poll yet.</p>
            <Link to="/create" className="btn btn-primary">Create your first poll</Link>
          </div>
        )}

        <div style={{ display: "grid", gap: 16 }}>
          {polls?.map((poll) => (
            <Link
              key={poll.id}
              to={`/poll/${poll.id}`}
              className="card"
              style={{ display: "flex", justifyContent: "space-between", alignItems: "center", color: "var(--color-text)" }}
            >
              <div>
                <h3 style={{ margin: "0 0 4px" }}>{poll.question}</h3>
                <span className="muted" style={{ fontSize: "0.85rem" }}>{poll.options.length} options</span>
              </div>
              <div style={{ display: "flex", alignItems: "center", gap: 12 }}>
                <span className={`badge ${poll.is_closed ? "badge-closed" : ""}`}>
                  {poll.is_closed ? "Closed" : "Live"}
                </span>
                <button
                  type="button"
                  className="btn btn-ghost"
                  aria-label="Delete poll"
                  disabled={deletingId === poll.id}
                  onClick={(e) => handleDelete(e, poll)}
                >
                  <TrashIcon width={16} height={16} />
                </button>
              </div>
            </Link>
          ))}
        </div>
      </div>
    </div>
  );
}
