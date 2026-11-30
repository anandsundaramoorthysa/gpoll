import { CheckCircleIcon } from "./icons";

export default function ResultsBar({ label, count, total, highlighted, onVote, disabled }) {
  const pct = total > 0 ? Math.round((count / total) * 100) : 0;
  const clickable = Boolean(onVote);

  const content = (
    <>
      <div style={{ display: "flex", justifyContent: "space-between", marginBottom: 6, fontSize: "0.9rem" }}>
        <span style={{ fontWeight: highlighted ? 700 : 500 }}>
          {label} {highlighted && (
            <span className="badge" style={{ marginLeft: 6, display: "inline-flex", alignItems: "center", gap: 4 }}>
              <CheckCircleIcon width={13} height={13} /> Your vote
            </span>
          )}
        </span>
        <span className="muted">{pct}% · {count} vote{count === 1 ? "" : "s"}</span>
      </div>
      <div style={{ height: 10, borderRadius: 999, background: "var(--color-primary-soft)", overflow: "hidden" }}>
        <div
          style={{
            height: "100%",
            width: "100%",
            borderRadius: 999,
            background: highlighted ? "var(--color-accent)" : "var(--color-primary)",
            transform: `scaleX(${pct / 100})`,
            transformOrigin: "left",
            transition: "transform 0.4s ease",
          }}
        />
      </div>
    </>
  );

  if (clickable) {
    return (
      <button
        onClick={onVote}
        disabled={disabled}
        className="btn-ghost"
        style={{
          display: "block",
          width: "100%",
          textAlign: "left",
          background: "transparent",
          border: "1px solid var(--color-border)",
          borderRadius: "var(--radius-sm)",
          padding: "10px 12px",
          marginBottom: 14,
          cursor: disabled ? "not-allowed" : "pointer",
        }}
      >
        {content}
      </button>
    );
  }

  return <div style={{ marginBottom: 14 }}>{content}</div>;
}
