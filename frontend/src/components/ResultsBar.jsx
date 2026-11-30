export default function ResultsBar({ label, count, total, highlighted }) {
  const pct = total > 0 ? Math.round((count / total) * 100) : 0;

  return (
    <div style={{ marginBottom: 14 }}>
      <div style={{ display: "flex", justifyContent: "space-between", marginBottom: 6, fontSize: "0.9rem" }}>
        <span style={{ fontWeight: highlighted ? 700 : 500 }}>
          {label} {highlighted && <span className="badge" style={{ marginLeft: 6 }}>Your vote</span>}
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
    </div>
  );
}
