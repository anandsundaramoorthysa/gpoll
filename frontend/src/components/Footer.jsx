import { MailIcon, GithubIcon } from "./icons";

const CONTACT_EMAIL = "hello@example.com"; // placeholder — swap for the real address you want shown publicly

export default function Footer() {
  return (
    <footer style={{ borderTop: "1px solid var(--color-border)", marginTop: "auto" }}>
      <div
        className="container"
        style={{
          display: "flex",
          flexWrap: "wrap",
          gap: 12,
          alignItems: "center",
          justifyContent: "space-between",
          padding: "20px 0",
        }}
      >
        <span className="muted" style={{ fontSize: "0.85rem" }}>© {new Date().getFullYear()} GPoll</span>
        <div style={{ display: "flex", gap: 16, alignItems: "center" }}>
          <a
            href="https://github.com/anandsundaramoorthysa/gpoll"
            target="_blank"
            rel="noopener noreferrer"
            aria-label="GitHub repository"
            className="muted"
            style={{ display: "flex", alignItems: "center", gap: 6, color: "var(--color-text-muted)" }}
          >
            <GithubIcon width={16} height={16} />
            <span style={{ fontSize: "0.85rem" }}>GitHub</span>
          </a>
          <a
            href={`mailto:${CONTACT_EMAIL}`}
            aria-label="Contact"
            className="muted"
            style={{ display: "flex", alignItems: "center", gap: 6, color: "var(--color-text-muted)" }}
          >
            <MailIcon width={16} height={16} />
            <span style={{ fontSize: "0.85rem" }}>Contact</span>
          </a>
        </div>
      </div>
    </footer>
  );
}
