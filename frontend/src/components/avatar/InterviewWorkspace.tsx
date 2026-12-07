import { useEffect, useState } from 'react';
import { AvatarRoom, ReportCard } from './AvatarRoom';
import { endAvatarSession, listAvatarSessions } from './avatarApi';
import type { InterviewPreferences, SessionStatus } from './avatarApi';

const roles = [
  ['go_backend_engineer', 'Go Backend Engineer'], ['python_backend_engineer', 'Python Backend Engineer'],
  ['java_fullstack_engineer', 'Java Full Stack Engineer'], ['ai_engineer', 'AI Engineer'],
  ['llm_engineer', 'LLM Engineer'], ['generative_ai_engineer', 'Generative AI Engineer'],
  ['machine_learning_engineer', 'Machine Learning Engineer'],
];

export function InterviewWorkspace({ apiBase, token }: { apiBase: string; token: string }) {
  const [role, setRole] = useState('');
  const [experience, setExperience] = useState<InterviewPreferences['experience'] | ''>('');
  const [difficulty, setDifficulty] = useState<InterviewPreferences['difficulty'] | ''>('');
  const [questionCount, setQuestionCount] = useState('');
  const [active, setActive] = useState(false);
  const [sessions, setSessions] = useState<SessionStatus[]>([]);
  const [historyError, setHistoryError] = useState('');
  const [revision, setRevision] = useState(0);
  const [endingId, setEndingId] = useState('');
  const count = Number(questionCount);
  const valid = Boolean(role && experience && difficulty && questionCount && Number.isInteger(count) && count >= 1 && count <= 30);
  useEffect(() => {
    if (!token) return;
    let disposed = false;
    void listAvatarSessions(apiBase, token).then((data) => { if (!disposed) { setSessions(data.sessions); setHistoryError(''); } })
      .catch((error: unknown) => { if (!disposed) setHistoryError(error instanceof Error ? error.message : 'Could not load history'); });
    return () => { disposed = true; };
  }, [apiBase, token, revision]);
  async function closeOld(id: string) {
    setEndingId(id); setHistoryError('');
    try { await endAvatarSession(apiBase, token, id); setRevision((value) => value + 1); }
    catch (error) { setHistoryError(error instanceof Error ? error.message : 'Could not end session'); }
    finally { setEndingId(''); }
  }
  return <div className="ac-interview-workspace">
    <div className="content-card ac-interview-config"><h3>Configure your interview</h3><p>Choose your target role, experience and difficulty. Questions are generated dynamically and adjusted to your answers.</p>
      <div className="ac-config-grid">
        <label>Job role<select disabled={active} value={role} onChange={(event) => setRole(event.target.value)}><option value="">Select a role</option>{roles.map(([id, label]) => <option key={id} value={id}>{label}</option>)}</select></label>
        <label>Experience<select disabled={active} value={experience} onChange={(event) => setExperience(event.target.value as typeof experience)}><option value="">Select experience</option><option value="fresher">Fresher</option><option value="intermediate">Intermediate</option><option value="experienced">Experienced</option></select></label>
        <label>Difficulty<select disabled={active} value={difficulty} onChange={(event) => setDifficulty(event.target.value as typeof difficulty)}><option value="">Select difficulty</option><option value="easy">Easy</option><option value="medium">Medium</option><option value="hard">Hard</option></select></label>
        <label>Questions<input type="number" min="1" max="30" step="1" disabled={active} placeholder="1–30" value={questionCount} onChange={(event) => setQuestionCount(event.target.value)} /></label>
      </div><p>Voice mode is English. The session time limit still applies, so choose a small count for your first test.</p></div>
    <div className="content-card"><AvatarRoom apiBase={apiBase} token={token} mode="interview" canStart={valid}
      onActiveChange={setActive} onEnded={() => setRevision((value) => value + 1)}
      buildRequest={() => ({ mode: 'interview', interview: { role, experience: experience as InterviewPreferences['experience'], difficulty: difficulty as InterviewPreferences['difficulty'], max_questions: count } })} /></div>
    <div className="content-card ac-avatar-history"><div className="ac-history-heading"><h3>Recent avatar sessions</h3><button type="button" className="secondary-button" onClick={() => setRevision((value) => value + 1)}>Refresh</button></div>
      {historyError && <p className="ac-avatar-error" role="alert">{historyError}</p>}
      {!sessions.length && !historyError && <p>No avatar sessions yet.</p>}
      {sessions.map((session) => <article className="ac-history-item" key={session.id}><div className="ac-history-heading"><div><strong>{session.mode === 'interview' ? 'Mock interview' : 'Video tutor'}</strong><p>{new Date(session.created_at).toLocaleString()} · {session.status}</p></div>{session.status === 'active' && !active && <button type="button" className="ac-end-button" disabled={Boolean(endingId)} onClick={() => void closeOld(session.id)}>End previous session</button>}</div>{session.report && <ReportCard report={session.report} />}</article>)}
    </div>
  </div>;
}
