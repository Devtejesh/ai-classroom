import { useEffect, useRef, useState } from 'react';
import { Room, RoomEvent, Track } from 'livekit-client';
import { createAvatarSession, endAvatarSession, getAvatarSession, updateAvatarTimestamp } from './avatarApi';
import type { AvatarRequest, InterviewReport, JoinSession } from './avatarApi';

type RoomState = 'idle' | 'connecting' | 'connected' | 'ending' | 'ended';
type Props = {
  apiBase: string;
  token: string;
  mode: 'tutor' | 'interview';
  canStart: boolean;
  buildRequest: () => AvatarRequest;
  beforeStart?: () => void;
  readTimestamp?: () => number | null;
  onActiveChange?: (active: boolean) => void;
  onEnded?: () => void;
};
type TranscriptLine = { id: string; speaker: string; text: string };

export function ReportCard({ report }: { report: InterviewReport }) {
  return <section className="ac-avatar-report" aria-label="Interview report">
    <div className="ac-report-heading"><div><span className="ac-avatar-label">INTERVIEW RESULT</span><h3>{report.overall_score === null ? 'Not scored' : `${report.overall_score}/100`}</h3></div><span>{report.answered_questions} answered</span></div>
    {report.feedback.map((feedback, index) => <p key={index}><strong>Question {index + 1}: </strong>{feedback}</p>)}
    {!report.feedback.length && <p>No completed answers were available for evaluation.</p>}
    <small>AI-generated assessment for practice, not a hiring decision.</small>
  </section>;
}

export function AvatarRoom(props: Props) {
  const { apiBase, token, mode, canStart } = props;
  const [state, setState] = useState<RoomState>('idle');
  const [sessionId, setSessionId] = useState('');
  const [error, setError] = useState('');
  const [muted, setMuted] = useState(false);
  const [questionText, setQuestionText] = useState('');
const [sendingText, setSendingText] = useState(false);
const sendingTextRef = useRef(false);
  const [hasVideo, setHasVideo] = useState(false);
  const [lines, setLines] = useState<TranscriptLine[]>([]);
  const [report, setReport] = useState<InterviewReport | null>(null);
  const [expiresAt, setExpiresAt] = useState('');
  const [now, setNow] = useState(Date.now());
  const [audioBlocked, setAudioBlocked] = useState(false);
  const mediaRef = useRef<HTMLDivElement>(null);
  const roomRef = useRef<Room | null>(null);
  const joinRef = useRef<JoinSession | null>(null);
  const activeRef = useRef(false);
  const mountedRef = useRef(false);
  const operationRef = useRef(0);
  const propsRef = useRef(props);
  // Refresh callbacks without recreating the room or resetting its polling.
  useEffect(() => { propsRef.current = props; }, [props]);

  useEffect(() => {
    mountedRef.current = true;
    const cleanup = () => {
      ++operationRef.current;
      const room = roomRef.current;
      const join = joinRef.current;
      roomRef.current = null;
      joinRef.current = null;
      activeRef.current = false;
      if (room) void room.disconnect().catch(() => undefined);
      if (join) void endAvatarSession(apiBase, token, join.id).catch(() => undefined);
    };
    window.addEventListener('pagehide', cleanup);
    return () => { mountedRef.current = false; window.removeEventListener('pagehide', cleanup); cleanup(); };
  }, [apiBase, token]);

  function notifyActive(value: boolean) {
    activeRef.current = value;
    propsRef.current.onActiveChange?.(value);
  }

  async function start() {
    if (activeRef.current || !canStart || !token) return;
    const operation = ++operationRef.current;
    const current = () => mountedRef.current && operationRef.current === operation;
    let newJoin: JoinSession | null = null;
    let newRoom: Room | null = null;
    notifyActive(true);
    setState('connecting'); setError(''); setSessionId(''); setLines([]); setReport(null); setMuted(false); setAudioBlocked(false); setHasVideo(false);
    mediaRef.current?.replaceChildren();
    try {
      propsRef.current.beforeStart?.();
      if (!navigator.mediaDevices?.getUserMedia) throw new Error('Microphone requires localhost or a secure HTTPS connection.');
      // Ask for microphone permission before issuing a token or starting paid avatar time.
      const permissionStream = await navigator.mediaDevices.getUserMedia({ audio: true });
      permissionStream.getTracks().forEach((track) => track.stop());
      if (!current()) return;
      newJoin = await createAvatarSession(apiBase, token, propsRef.current.buildRequest());
      if (!current()) { await endAvatarSession(apiBase, token, newJoin.id).catch(() => undefined); return; }
      joinRef.current = newJoin;
      setSessionId(newJoin.id); setExpiresAt(newJoin.expires_at); setNow(Date.now());
      const room = new Room({ adaptiveStream: true, dynacast: true });
      newRoom = room;
      roomRef.current = room;
      const roomCurrent = () => current() && roomRef.current === room;
      room.on(RoomEvent.TrackSubscribed, (track) => {
        if (!roomCurrent() || !mediaRef.current) return;
        if (track.kind !== Track.Kind.Audio && track.kind !== Track.Kind.Video) return;
        const element = track.attach();
        element.autoplay = true;
        if (element instanceof HTMLVideoElement) { element.playsInline = true; setHasVideo(true); }
        mediaRef.current.appendChild(element);
      });
      room.on(RoomEvent.TrackUnsubscribed, (track) => {
        track.detach().forEach((element) => element.remove());
        if (roomCurrent()) setHasVideo(Boolean(mediaRef.current?.querySelector('video')));
      });
      room.on(RoomEvent.AudioPlaybackStatusChanged, () => { if (roomCurrent()) setAudioBlocked(!room.canPlaybackAudio); });
      room.on(RoomEvent.Reconnecting, () => { if (roomCurrent()) setState('connecting'); });
      room.on(RoomEvent.Reconnected, () => { if (roomCurrent()) setState('connected'); });
      room.on(RoomEvent.Disconnected, () => {
        if (!roomCurrent()) return;
        roomRef.current = null;
        mediaRef.current?.replaceChildren();
        setHasVideo(false); setState('ended'); notifyActive(false);
        propsRef.current.onEnded?.();
        // Backend/worker owns end status; poll for the persisted final score.
        const join = joinRef.current;
        if (join) void getAvatarSession(apiBase, token, join.id).then((result) => {
          if (current()) setReport(result.report ?? null);
        }).catch(() => undefined);
      });
      // Agents 1.x sends finalized transcriptions as text streams.
      room.registerTextStreamHandler('lk.transcription', async (reader, participantInfo) => {
        try {
          const text = (await reader.readAll()).trim();
          if (!roomCurrent() || !text || reader.info.attributes?.['lk.transcription_final'] === 'false') return;
          const id = `${participantInfo.identity}:${reader.info.attributes?.['lk.segment_id'] || reader.info.id}`;
          const speaker = participantInfo.identity === room.localParticipant.identity ? 'You' : mode === 'interview' ? 'Interviewer' : 'AI Tutor';
          setLines((previous) => [...previous.filter((line) => line.id !== id), { id, speaker, text }].slice(-120));
        } catch { /* A disconnected stream may end before it is fully received. */ }
      });
      await room.connect(newJoin.server_url, newJoin.participant_token);
      if (!current()) { await room.disconnect(); return; }
      await room.localParticipant.setMicrophoneEnabled(true);
      if (!roomCurrent()) return;
      try { await room.startAudio(); } catch { setAudioBlocked(true); }
      if (roomCurrent()) setState('connected');
    } catch (problem) {
      if (newRoom) await newRoom.disconnect().catch(() => undefined);
      if (newJoin) await endAvatarSession(apiBase, token, newJoin.id).catch(() => undefined);
      if (!current()) return;
      roomRef.current = null; joinRef.current = null;
      mediaRef.current?.replaceChildren(); setHasVideo(false);
      setState('ended'); setError(problem instanceof Error ? problem.message : 'Unable to start avatar'); notifyActive(false);
    }
  }

  async function end() {
    const operation = ++operationRef.current;
    const room = roomRef.current;
    const join = joinRef.current;
    roomRef.current = null;
    setState('ending'); setError('');
    if (room) await room.disconnect().catch(() => undefined);
    mediaRef.current?.replaceChildren(); setHasVideo(false);
    let failure = '';
    let latest: InterviewReport | null = null;
    if (join) {
      try { await endAvatarSession(apiBase, token, join.id); }
      catch (problem) { failure = problem instanceof Error ? problem.message : 'Room cleanup failed'; }
      try { latest = (await getAvatarSession(apiBase, token, join.id)).report ?? null; } catch { /* Report may not be available. */ }
    }
    if (!mountedRef.current || operation !== operationRef.current) return;
    if (!failure) joinRef.current = null;
    setReport((previous) => latest ?? previous); setError(failure); setState('ended'); notifyActive(false); propsRef.current.onEnded?.();
  }

  useEffect(() => {
    if (!sessionId) return;
    let stopped = false;
    let refreshing = false;
    const operation = operationRef.current;
    const refresh = async () => {
      if (stopped || refreshing || operation !== operationRef.current) return;
      refreshing = true;
      try {
        const result = await getAvatarSession(apiBase, token, sessionId);
        if (stopped || operation !== operationRef.current) return;
        if (result.report) setReport(result.report);
        if (result.status !== 'active') {
          const room = roomRef.current;
          roomRef.current = null;
          if (joinRef.current?.id === sessionId) joinRef.current = null;
          if (room) void room.disconnect().catch(() => undefined);
          mediaRef.current?.replaceChildren(); setHasVideo(false); setState('ended');
          activeRef.current = false; propsRef.current.onActiveChange?.(false); propsRef.current.onEnded?.();
          stopped = true; window.clearInterval(timer);
        }
      } catch { /* Worker watchdog and explicit End remain available. */ }
      finally { refreshing = false; }
    };
    const timer = window.setInterval(() => void refresh(), 3000);
    void refresh();
    return () => { stopped = true; window.clearInterval(timer); };
  }, [apiBase, token, sessionId]);

  useEffect(() => {
    if (!sessionId || mode !== 'tutor' || state !== 'connected') return;
    let busy = false;
    let stopped = false;
    const sync = async () => {
      if (stopped || busy) return;
      busy = true;
      try { await updateAvatarTimestamp(apiBase, token, sessionId, propsRef.current.readTimestamp?.() ?? null); }
      catch { /* Missing timestamps never fabricate a playback position. */ }
      finally { busy = false; }
    };
    const timer = window.setInterval(() => void sync(), 4000);
    void sync();
    return () => { stopped = true; window.clearInterval(timer); };
  }, [apiBase, token, mode, sessionId, state]);

  useEffect(() => {
    if (state !== 'connected' && state !== 'connecting') return;
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, [state]);

  async function sendTextQuestion() {
  const question = questionText.trim();
  const room = roomRef.current;

  if (
    !question ||
    !room ||
    state !== 'connected' ||
    sendingTextRef.current ||
    mode !== 'tutor'
  ) {
    return;
  }

  sendingTextRef.current = true;
  setSendingText(true);
  setError('');

  try {
    await room.localParticipant.sendText(question, {
      topic: 'lk.chat',
    });

    if (roomRef.current !== room) return;

    setLines((previous) => [
      ...previous,
      {
        id: crypto.randomUUID(),
        speaker: 'You (Text)',
        text: question,
      },
    ].slice(-120));

    setQuestionText('');

  } catch (problem) {
    setError(
      problem instanceof Error
        ? problem.message
        : 'Unable to send question.'
    );
  } finally {
    sendingTextRef.current = false;
    setSendingText(false);
  }
}
  async function toggleMic() {
    const room = roomRef.current;
    if (!room) return;
    try { await room.localParticipant.setMicrophoneEnabled(muted); if (roomRef.current === room) setMuted(!muted); }
    catch { setError('Unable to change microphone state. Check browser permissions.'); }
  }

  const active = state === 'connected' || state === 'connecting' || state === 'ending';
  const seconds = expiresAt ? Math.max(0, Math.ceil((Date.parse(expiresAt) - now) / 1000)) : 0;
  return <div className="ac-avatar-room">
    <div className="ac-avatar-room-top"><div><span className="ac-avatar-label">{mode === 'tutor' ? 'VIDEO LEARNING' : 'MOCK INTERVIEW'}</span><h3>{mode === 'tutor' ? 'AI Avatar Tutor' : 'AI Interviewer'}</h3></div><span className={`ac-room-state ${state === 'connected' ? 'is-connected' : ''}`}>{state === 'connected' ? 'Live' : state === 'connecting' ? 'Connecting' : state === 'ending' ? 'Ending' : state === 'ended' ? 'Ended' : 'Ready'}</span></div>
    <div className="ac-avatar-media-wrap">
      <div className="ac-avatar-media" ref={mediaRef} />
      {!hasVideo && <div className="ac-avatar-empty"><span aria-hidden="true">✧</span><strong>{active ? 'Connecting your AI avatar…' : 'Live avatar workspace'}</strong><small>{active ? 'Video will appear when the avatar joins.' : 'Start a session to connect.'}</small></div>}
      {active && expiresAt && <span className="ac-time-left">{Math.floor(seconds / 60)}:{String(seconds % 60).padStart(2, '0')} left</span>}
    </div>
    <div className="ac-avatar-actions">
      {!active ? <button type="button" className="primary-button" disabled={!canStart || !token} onClick={() => void start()}>{mode === 'tutor' ? 'Start avatar tutor' : 'Start interview'}</button> : <>
        <button type="button" className="secondary-button" disabled={state !== 'connected'} onClick={() => void toggleMic()}>{muted ? 'Unmute microphone' : 'Mute microphone'}</button>
        <button type="button" className="ac-end-button" disabled={state === 'ending'} onClick={() => void end()}>End session</button>
      </>}
      {audioBlocked && state === 'connected' && <button type="button" className="secondary-button" onClick={() => { void roomRef.current?.startAudio().then(() => setAudioBlocked(false)).catch(() => setError('Audio playback is blocked by the browser.')); }}>Enable audio</button>}
      {!active && error && joinRef.current && <button type="button" className="secondary-button" onClick={() => void end()}>Retry room cleanup</button>}
    </div>
    {error && <p className="ac-avatar-error" role="alert">{error}</p>}
    <p className="ac-avatar-hint">{mode === 'tutor' ? 'Speak in English. Pause the lesson before asking to avoid microphone echo.' : 'Answer aloud. Say “finish the interview” to request a score early. End session stops immediately and may not produce a report.'}</p>
    {(active || lines.length > 0) && <section className="ac-live-transcript" aria-label="Live conversation transcript"><h4>Conversation transcript</h4>{lines.length ? lines.map((line) => <p key={line.id}><strong>{line.speaker}:</strong> {line.text}</p>) : <p className="ac-avatar-hint">Waiting for speech…</p>}</section>}
    {mode === 'tutor' && (
  <form
    className="ac-avatar-text-form"
    onSubmit={(event) => {
      event.preventDefault();
      void sendTextQuestion();
    }}
  >
    <input
      type="text"
      value={questionText}
      onChange={(event) =>
        setQuestionText(event.target.value)
      }
      placeholder="Ask a question about this video..."
      aria-label="Question for avatar tutor"
      maxLength={1000}
      disabled={
        state !== 'connected' || sendingText
      }
      className="ac-avatar-text-input"
    />

    <button
      type="submit"
      className="ac-avatar-send-button"
      disabled={
        state !== 'connected' ||
        !questionText.trim() ||
        sendingText
      }
    >
      {sendingText ? 'Sending...' : 'Send'}
    </button>
  </form>
)}
    {report && <ReportCard report={report} />}
  </div>;
}
