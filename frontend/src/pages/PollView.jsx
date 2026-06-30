import { useEffect, useRef, useState } from 'react';
import { useParams } from 'react-router-dom';
import { getPoll, vote, closePoll, streamResults } from '../api';

export default function PollView() {
  const { id } = useParams();
  const [poll, setPoll] = useState(null);
  const [votes, setVotes] = useState({});
  const [votedOption, setVotedOption] = useState(null);
  const [isOwner, setIsOwner] = useState(false);
  const [error, setError] = useState('');
  const [copied, setCopied] = useState(false);
  const [closed, setClosed] = useState(false);
  const votesRef = useRef({});

  // Mark local vote from localStorage so users see their own choice on reload.
  useEffect(() => {
    const stored = localStorage.getItem(`poll_voted:${id}`);
    if (stored) setVotedOption(stored);
    if (localStorage.getItem(`poll_owner:${id}`)) setIsOwner(true);
  }, [id]);

  // Load the poll, then open an SSE stream for live updates.
  useEffect(() => {
    let cleanup;
    let cancelled = false;

    async function init() {
      try {
        const data = await getPoll(id);
        if (cancelled) return;
        setPoll(data);
        setClosed(!data.is_active);

        const initial = {};
        data.options.forEach((opt) => {
          initial[opt.id] = opt.votes;
        });
        setVotes(initial);
        votesRef.current = initial;

        cleanup = streamResults(
          id,
          (event) => {
            setVotes((prev) => {
              const next = { ...prev, [event.option_id]: event.votes };
              votesRef.current = next;
              return next;
            });
          },
          () => setError('Live connection lost. Reconnecting…'),
        );
      } catch (err) {
        setError(err.message);
      }
    }

    init();
    return () => {
      cancelled = true;
      if (cleanup) cleanup();
    };
  }, [id]);

  const handleVote = async (optionId) => {
    if (votedOption || closed) return;
    setVotedOption(optionId);
    localStorage.setItem(`poll_voted:${id}`, optionId);

    try {
      await vote(id, optionId);
      // The SSE stream will push the updated count back.
    } catch (err) {
      setError(err.message);
      setVotedOption(null);
      localStorage.removeItem(`poll_voted:${id}`);
    }
  };

  const handleClose = async () => {
    const token = localStorage.getItem(`poll_owner:${id}`);
    if (!token) return;
    try {
      await closePoll(id, token);
      setClosed(true);
    } catch (err) {
      setError(err.message);
    }
  };

  const handleCopy = () => {
    navigator.clipboard.writeText(window.location.href);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const totalVotes = Object.values(votes).reduce((a, b) => a + b, 0);

  if (error && !poll) {
    return (
      <div className="card centered">
        <p className="error">{error}</p>
        <a href="/" className="btn btn-primary">← Back home</a>
      </div>
    );
  }

  if (!poll) {
    return (
      <div className="card centered">
        <div className="spinner" />
        <p>Loading poll…</p>
      </div>
    );
  }

  return (
    <div className="poll-view">
      <div className="card">
        <div className="poll-head">
          <div>
            <h1 className="poll-question">{poll.question}</h1>
            <span className={`status ${closed ? 'status-closed' : 'status-live'}`}>
              {closed ? 'Closed' : '● Live'}
            </span>
          </div>
          <button className="btn btn-ghost btn-share" onClick={handleCopy}>
            {copied ? '✓ Copied!' : '🔗 Share'}
          </button>
        </div>

        <div className="vote-count">
          <strong>{totalVotes}</strong> {totalVotes === 1 ? 'vote' : 'votes'}
        </div>

        <div className="options">
          {poll.options.map((opt) => {
            const count = votes[opt.id] ?? 0;
            const pct = totalVotes > 0 ? (count / totalVotes) * 100 : 0;
            const selected = votedOption === opt.id;
            return (
              <button
                key={opt.id}
                className={`option-bar ${selected ? 'selected' : ''}`}
                onClick={() => handleVote(opt.id)}
                disabled={votedOption !== null || closed}
              >
                <div className="option-fill" style={{ width: `${pct}%` }} />
                <div className="option-content">
                  <span className="option-text">
                    {selected && <span className="check">✓</span>}
                    {opt.text}
                  </span>
                  <span className="option-stats">
                    {count} · {pct.toFixed(1)}%
                  </span>
                </div>
              </button>
            );
          })}
        </div>

        {votedOption && !closed && (
          <p className="hint">Thanks for voting! Results update live. 👆</p>
        )}
        {!votedOption && !closed && (
          <p className="hint">Tap an option to vote.</p>
        )}
        {closed && <p className="hint">This poll is closed for voting.</p>}

        {error && <p className="error">{error}</p>}

        {isOwner && !closed && (
          <button className="btn btn-danger" onClick={handleClose}>
            Close poll
          </button>
        )}
      </div>
    </div>
  );
}
