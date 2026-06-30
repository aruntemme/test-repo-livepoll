import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { createPoll } from '../api';

export default function Home() {
  const navigate = useNavigate();
  const [question, setQuestion] = useState('');
  const [options, setOptions] = useState(['', '']);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const updateOption = (index, value) => {
    const next = [...options];
    next[index] = value;
    setOptions(next);
  };

  const addOption = () => {
    if (options.length >= 10) return;
    setOptions([...options, '']);
  };

  const removeOption = (index) => {
    if (options.length <= 2) return;
    setOptions(options.filter((_, i) => i !== index));
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');

    const trimmedQuestion = question.trim();
    const trimmedOptions = options.map((o) => o.trim()).filter(Boolean);

    if (trimmedQuestion.length < 3) {
      setError('Please enter a question (at least 3 characters).');
      return;
    }
    if (trimmedOptions.length < 2) {
      setError('Please provide at least 2 options.');
      return;
    }
    const uniqueOptions = new Set(trimmedOptions.map((o) => o.toLowerCase()));
    if (uniqueOptions.size !== trimmedOptions.length) {
      setError('Options must be unique.');
      return;
    }

    setLoading(true);
    try {
      const data = await createPoll(trimmedQuestion, trimmedOptions);
      // Store the owner token so the creator can close the poll later.
      if (data.owner_token) {
        localStorage.setItem(`poll_owner:${data.id}`, data.owner_token);
      }
      navigate(`/poll/${data.id}`);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="home">
      <div className="hero">
        <h1>Create a live poll in seconds</h1>
        <p className="hero-sub">
          Share the link, watch the results stream in as people vote — no refresh needed.
        </p>
      </div>

      <form className="card create-form" onSubmit={handleSubmit}>
        <label className="field">
          <span className="field-label">Question</span>
          <input
            type="text"
            value={question}
            onChange={(e) => setQuestion(e.target.value)}
            placeholder="What's your favorite programming language?"
            maxLength={500}
            autoFocus
          />
        </label>

        <div className="field">
          <span className="field-label">Options</span>
          {options.map((opt, i) => (
            <div className="option-row" key={i}>
              <input
                type="text"
                value={opt}
                onChange={(e) => updateOption(i, e.target.value)}
                placeholder={`Option ${i + 1}`}
                maxLength={200}
              />
              {options.length > 2 && (
                <button
                  type="button"
                  className="btn-icon btn-remove"
                  onClick={() => removeOption(i)}
                  aria-label="Remove option"
                >
                  ✕
                </button>
              )}
            </div>
          ))}
        </div>

        {options.length < 10 && (
          <button type="button" className="btn btn-ghost" onClick={addOption}>
            + Add option
          </button>
        )}

        {error && <div className="error">{error}</div>}

        <button type="submit" className="btn btn-primary" disabled={loading}>
          {loading ? 'Creating…' : 'Create poll →'}
        </button>
      </form>
    </div>
  );
}
