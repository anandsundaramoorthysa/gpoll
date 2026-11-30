// A simple bold lettermark — an original rendering of "G" in our own type
// and color, not traced from any existing logo.
export default function LogoMark({ size = 32 }) {
  return (
    <svg width={size} height={size} viewBox="0 0 32 32" aria-hidden="true">
      <rect width="32" height="32" rx="9" fill="var(--color-primary)" />
      <text
        x="16"
        y="23"
        textAnchor="middle"
        fontFamily="'DM Sans', Arial, sans-serif"
        fontWeight="800"
        fontSize="20"
        fill="#ffffff"
      >
        G
      </text>
    </svg>
  );
}
