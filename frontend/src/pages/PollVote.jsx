import { useEffect, useState } from "react";
import { useParams } from "react-router-dom";
import { api } from "../api/client";
import { useLiveResults } from "../hooks/useLiveResults";
import ResultsBar from "../components/ResultsBar";

export default function PollVote() {
  const { id } = useParams();
  const [poll, setPoll] = useState(null);
  const [votedOption, setVotedOption] = useState(null);
  const [error, setError] = useState("");
  const [voting, setVoting] = useState(false);
  const [copied, setCopied] = useState(false);

  const [initialCounts, setInitialCounts] = useState({});

  useEffect(() => {
    let cancelled = false;
    Promise.all([api.getPoll(id), api.getResults(id)])
      .then(([pollResp, resultsResp]) => {
        if (cancelled) return;
        setPoll(pollResp.poll);
        setInitialCounts(resultsResp.counts || {});
        if (pollResp.has_voted) setVotedOption(pollResp.your_option_id);
      })
      .catch((err) => !cancelled && setError(err.message));
    return () => {
      cancelled = true;
    };
  }, [id]);

  const { counts, connected } = useLiveResults(id, initialCounts);
  const total = Object.values(counts).reduce((sum, n) => sum + n, 0);
  const hasVoted = Boolean(votedOption);

  async function handleVote(optionId) {
    setError("");
    setVoting(true);
    try {
      await api.vote(id, optionId);
      setVotedOption(optionId);
    } catch (err) {
      setError(err.message);
    } finally {
      setVoting(false);
    }
  }

  function copyLink() {
    navigator.clipboard.writeText(window.location.href);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  if (error && !poll) {
    return (
      <div className="page">
        <div className="container" style={{ maxWidth: 560, textAlign: "center" }}>
          <p className="error-text">{error}</p>
        </div>
      </div>
    );
  }

  if (!poll) {
    return (
      <div className="page">
        <div className="container" style={{ maxWidth: 560 }}>
          <p className="muted">Loading poll…</p>
        </div>
      </div>
    );
  }

  return (
    <div className="page">
      <div className="container" style={{ maxWidth: 560 }}>
        <div className="card">
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", gap: 12 }}>
            <h1 style={{ marginTop: 0, fontSize: "1.4rem" }}>{poll.question}</h1>
            <span className={`badge ${poll.is_closed ? "badge-closed" : ""}`} style={{ flexShrink: 0 }}>
              {poll.is_closed ? "Closed" : connected ? "● Live" : "Connecting…"}
            </span>
          </div>

          {!hasVoted && !poll.is_closed && (
            <div style={{ display: "grid", gap: 10, margin: "20px 0" }}>
              {poll.options.map((opt) => (
                <button
                  key={opt.id}
                  className="btn btn-ghost btn-block"
                  style={{ justifyContent: "flex-start", textAlign: "left" }}
                  disabled={voting}
                  onClick={() => handleVote(opt.id)}
                >
                  {opt.text}
                </button>
              ))}
            </div>
          )}

          {(hasVoted || poll.is_closed) && (
            <div style={{ margin: "20px 0" }}>
              {poll.options.map((opt) => (
                <ResultsBar
                  key={opt.id}
                  label={opt.text}
                  count={counts[opt.id] || 0}
                  total={total}
                  highlighted={votedOption === opt.id}
                />
              ))}
              {poll.is_closed && !hasVoted && (
                <p className="muted" style={{ fontSize: "0.85rem" }}>This poll is closed — showing final results.</p>
              )}
            </div>
          )}

          {error && <p className="error-text">{error}</p>}

          <button className="btn btn-ghost" onClick={copyLink}>
            {copied ? "Link copied!" : "Share this poll"}
          </button>
        </div>
      </div>
    </div>
  );
}
