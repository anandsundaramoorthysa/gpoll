import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { api } from "../api/client";
import { PlusIcon, TrashIcon } from "../components/icons";

const MIN_OPTIONS = 2;
const MAX_OPTIONS = 10;

export default function CreatePoll() {
  const [question, setQuestion] = useState("");
  const [options, setOptions] = useState(["", ""]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();

  function updateOption(i, value) {
    setOptions((opts) => opts.map((o, idx) => (idx === i ? value : o)));
  }

  function addOption() {
    if (options.length >= MAX_OPTIONS) return;
    setOptions((opts) => [...opts, ""]);
  }

  function removeOption(i) {
    if (options.length <= MIN_OPTIONS) return;
    setOptions((opts) => opts.filter((_, idx) => idx !== i));
  }

  async function handleSubmit(e) {
    e.preventDefault();
    setError("");

    const cleaned = options.map((o) => o.trim()).filter(Boolean);
    if (question.trim().length < 3) {
      setError("Question must be at least 3 characters.");
      return;
    }
    if (cleaned.length < MIN_OPTIONS) {
      setError(`Add at least ${MIN_OPTIONS} options.`);
      return;
    }

    setLoading(true);
    try {
      const poll = await api.createPoll(question.trim(), cleaned);
      navigate(`/poll/${poll.id}`);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="page">
      <div className="container" style={{ maxWidth: 560 }}>
        <div className="card">
          <h1 style={{ marginTop: 0, fontSize: "1.5rem" }}>Create a poll</h1>
          <form onSubmit={handleSubmit}>
            <div className="field">
              <label htmlFor="question">Question</label>
              <input
                id="question"
                required
                maxLength={200}
                placeholder="What should we build next?"
                value={question}
                onChange={(e) => setQuestion(e.target.value)}
              />
            </div>

            <div className="field">
              <label>Options</label>
              {options.map((opt, i) => (
                <div key={i} style={{ display: "flex", gap: 8, marginBottom: 8 }}>
                  <input
                    required
                    maxLength={100}
                    placeholder={`Option ${i + 1}`}
                    value={opt}
                    onChange={(e) => updateOption(i, e.target.value)}
                  />
                  {options.length > MIN_OPTIONS && (
                    <button type="button" className="btn btn-ghost" onClick={() => removeOption(i)} aria-label="Remove option">
                      <TrashIcon width={16} height={16} />
                    </button>
                  )}
                </div>
              ))}
              {options.length < MAX_OPTIONS && (
                <button
                  type="button"
                  className="btn btn-ghost"
                  onClick={addOption}
                  style={{ display: "inline-flex", alignItems: "center", gap: 6 }}
                >
                  <PlusIcon width={16} height={16} /> Add option
                </button>
              )}
            </div>

            {error && <p className="error-text">{error}</p>}
            <button className="btn btn-primary btn-block" disabled={loading}>
              {loading ? "Creating…" : "Create poll"}
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}
