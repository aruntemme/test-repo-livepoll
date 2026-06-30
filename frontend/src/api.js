const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8080/api';

async function request(path, options = {}) {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || `Request failed with status ${res.status}`);
  }
  return data;
}

export function createPoll(question, options) {
  return request('/polls', {
    method: 'POST',
    body: JSON.stringify({ question, options }),
  });
}

export function getPoll(id) {
  return request(`/polls/${id}`);
}

export function vote(id, optionId) {
  return request(`/polls/${id}/vote`, {
    method: 'POST',
    body: JSON.stringify({ option_id: optionId }),
  });
}

export function closePoll(id, ownerToken) {
  return request(`/polls/${id}/close`, {
    method: 'POST',
    body: JSON.stringify({ owner_token: ownerToken }),
  });
}

// Open an SSE stream for live vote updates. Returns a cleanup function.
export function streamResults(id, onEvent, onError) {
  const url = `${API_BASE}/polls/${id}/stream`;
  const eventSource = new EventSource(url);

  eventSource.onmessage = (e) => {
    try {
      const data = JSON.parse(e.data);
      onEvent(data);
    } catch {
      // ignore malformed payloads
    }
  };

  if (onError) {
    eventSource.onerror = onError;
  }

  return () => eventSource.close();
}
