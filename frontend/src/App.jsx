import { BrowserRouter, Routes, Route } from 'react-router-dom';
import Home from './pages/Home';
import PollView from './pages/PollView';
import './App.css';

export default function App() {
  return (
    <BrowserRouter>
      <div className="app">
        <header className="app-header">
          <a href="/" className="logo">
            <span className="logo-icon">⚡</span>
            <span className="logo-text">LivePoll</span>
          </a>
        </header>
        <main className="app-main">
          <Routes>
            <Route path="/" element={<Home />} />
            <Route path="/poll/:id" element={<PollView />} />
          </Routes>
        </main>
        <footer className="app-footer">
          <p>Built with React · Go (Gin) · MongoDB · Redis</p>
        </footer>
      </div>
    </BrowserRouter>
  );
}
