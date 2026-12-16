export type TranscriptSegment = { start: number; end: number; text: string };
export type InterviewPreferences = {
  role: string;
  experience: 'fresher' | 'intermediate' | 'experienced';
  difficulty: 'easy' | 'medium' | 'hard';
  max_questions: number;
  custom_role?: string;
  round?: "screening" | "technical" | "hr";
  company?: string;
  duration_minutes?: number;
  resume_text?: string;
};
export type AvatarRequest =
  | { mode: 'tutor'; learning_session_id: number; segments: TranscriptSegment[]; current_timestamp: number | null }
  | { mode: 'interview'; interview: InterviewPreferences };
export type JoinSession = { id: string; room: string; server_url: string; participant_token: string; expires_at: string };
export type InterviewReport = { role: string; status: string; answered_questions: number; overall_score: number | null; feedback: string[] };
export type SessionStatus = { id: string; mode: 'interview' | 'tutor'; status: 'active' | 'completed' | 'ended' | 'expired'; created_at: string; expires_at: string; report?: InterviewReport | null };

async function request<T>(base: string, token: string, path: string, options: RequestInit = {}): Promise<T> {
  const response = await fetch(`${base}/avatar/sessions${path}`, {
    ...options,
    cache: 'no-store',
    headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
  });
  if (!response.ok) {
    const data = await response.json().catch(() => null) as { error?: string } | null;
    throw new Error(data?.error || `Avatar request failed (${response.status})`);
  }
  if (response.status === 204) return undefined as T;
  return response.json() as Promise<T>;
}
export const createAvatarSession = (base: string, token: string, body: AvatarRequest) =>
  request<JoinSession>(base, token, '', { method: 'POST', body: JSON.stringify(body) });
export const getAvatarSession = (base: string, token: string, id: string) =>
  request<SessionStatus>(base, token, `/${encodeURIComponent(id)}`);
export const listAvatarSessions = (base: string, token: string) =>
  request<{ sessions: SessionStatus[] }>(base, token, '');
export const updateAvatarTimestamp = (base: string, token: string, id: string, timestamp: number | null) =>
  request<void>(base, token, `/${encodeURIComponent(id)}/context`, { method: 'PATCH', body: JSON.stringify({ current_timestamp: timestamp }) });
export const endAvatarSession = (base: string, token: string, id: string) =>
  request<{ status: string }>(base, token, `/${encodeURIComponent(id)}`, { method: 'DELETE', keepalive: true });
