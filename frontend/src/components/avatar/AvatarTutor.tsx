import type { RefObject } from 'react';
import { AvatarRoom } from './AvatarRoom';
import type { LessonControls } from './LessonVideo';
import type { TranscriptSegment } from './avatarApi';

export function AvatarTutor({ apiBase, token, learningSessionId, segments, controls }: {
  apiBase: string; token: string; learningSessionId: number | null;
  segments: TranscriptSegment[]; controls: RefObject<LessonControls | null>;
}) {
  const ready = learningSessionId !== null && segments.length > 0;
  return <section className="chat-panel ac-avatar-tutor-panel" aria-label="AI Avatar Tutor">
    <header className="chat-header"><div><h2>AI Avatar Tutor</h2><span className="chat-online">Video-aware · English voice</span></div></header>
    {!ready && <p className="ac-avatar-hint ac-avatar-padding">Load a YouTube lesson and wait for its transcript before starting the avatar.</p>}
    <AvatarRoom key={learningSessionId ?? 'no-lesson'} apiBase={apiBase} token={token} mode="tutor" canStart={ready}
      beforeStart={() => controls.current?.pause()}
      readTimestamp={() => controls.current?.readTimestamp() ?? null}
      buildRequest={() => ({ mode: 'tutor', learning_session_id: learningSessionId!, segments, current_timestamp: controls.current?.readTimestamp() ?? null })} />
  </section>;
}
