import { Link } from "react-router-dom";

export default function NotFound() {
  return (
    <div className="page">
      <div className="container" style={{ textAlign: "center" }}>
        <h1>404</h1>
        <p className="muted">That page doesn't exist.</p>
        <Link to="/" className="btn btn-primary">Back home</Link>
      </div>
    </div>
  );
}
