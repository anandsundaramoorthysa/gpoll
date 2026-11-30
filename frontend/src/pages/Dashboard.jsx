import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { api } from "../api/client";

export default function Dashboard() {
  const [polls, setPolls] = useState(null);
  const [error, setError] = useState("");

  useEffect(() => {
    api
      .myPolls()
      .then(setPolls)
      .catch((err) => setError(err.message));
  }, []);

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
              <span className={`badge ${poll.is_closed ? "badge-closed" : ""}`}>
                {poll.is_closed ? "Closed" : "Live"}
              </span>
            </Link>
          ))}
        </div>
      </div>
    </div>
  );
}
