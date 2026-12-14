import { useCallback, useEffect, useRef, useState } from "react";
import type { FormEvent } from "react";
import "./watch-party.css";
import { LiveMeeting } from "./LiveMeeting";

type Member = { seat: number; name: string; host: boolean };
type Message = { id: number; seat: number; name: string; text: string; at: string };
type Room = { code: string; video_id: string; capacity: number; position: number; playing: boolean; revision: number; is_host: boolean; you: number; members: Member[]; messages: Message[]; expires_at: string };
type TimedRoom = { room: Room; receivedAt: number };
type Player = { getCurrentTime(): number; getDuration(): number; getPlayerState(): number; playVideo(): void; pauseVideo(): void; setVolume(value: number): void; seekTo(seconds: number, allowSeekAhead: boolean): void; destroy(): void };
type YT = { Player: new (element: HTMLElement, config: { events: { onReady: (event: {target: Player}) => void; onError: (event: {data: number}) => void; onAutoplayBlocked: () => void } }) => Player };
let apiPromise: Promise<YT> | null = null;
const ytWindow = window as Window & { YT?: YT };
function loadPlayerAPI(): Promise<YT> {
  if (ytWindow.YT?.Player) return Promise.resolve(ytWindow.YT);
  if (!apiPromise) apiPromise = new Promise<YT>((resolve, reject) => {
    if (!document.querySelector('script[src="https://www.youtube.com/iframe_api"]')) {
      const script = document.createElement("script"); script.src = "https://www.youtube.com/iframe_api"; script.async = true; document.head.appendChild(script);
    }
    let attempts = 0;
    const timer = window.setInterval(() => {
      if (ytWindow.YT?.Player) { window.clearInterval(timer); resolve(ytWindow.YT); }
      else if (++attempts >= 150) { window.clearInterval(timer); reject(new Error("YouTube player unavailable. Reload this page to try again.")); }
    }, 100);
  }).catch((error: unknown) => { apiPromise = null; throw error; });
  return apiPromise;
}
function videoID(value: string): string | null {
  value = value.trim();
  if (/^[A-Za-z0-9_-]{11}$/.test(value)) return value;
  try {
    const u = new URL(value);
    if (!["https:", "http:"].includes(u.protocol)) return null;
    const host = u.hostname.toLowerCase();
    let id = "";
    if (host === "youtu.be") id = u.pathname.split("/")[1] || "";
    else if (["youtube.com", "www.youtube.com", "m.youtube.com", "www.youtube-nocookie.com"].includes(host)) {
      const parts = u.pathname.split("/");
      if (u.pathname === "/watch") id = u.searchParams.get("v") || "";
      else if (["embed", "shorts"].includes(parts[1])) id = parts[2] || "";
    }
    return /^[A-Za-z0-9_-]{11}$/.test(id) ? id : null;
  } catch { return null; }
}
function roomCode(value: string): string {
  try { value = new URL(value).searchParams.get("watchParty") || value; } catch { /* room code */ }
  return value.trim().toLowerCase();
}
function targetPosition(current: TimedRoom): number {
  return Math.min(86400, current.room.position + (current.room.playing ? Math.max(0, performance.now() - current.receivedAt) / 1000 : 0));
}
function formatTime(value: number): string {
  const seconds = Math.max(0, Math.floor(value));
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
}
class APIError extends Error {
  status: number;
  constructor(status: number, message: string) { super(message); this.status = status; }
}
const sleep = (ms: number) => new Promise<void>((resolve) => window.setTimeout(resolve, ms));
const savedCodeKey = "ai_classroom_watch_party_room";
export function WatchParty({ apiBase, token }: { apiBase: string; token: string }) {
  const initialCode = new URLSearchParams(window.location.search).get("watchParty") || sessionStorage.getItem(savedCodeKey) || "";
  const [joinCode, setJoinCode] = useState(initialCode);
  const [video, setVideo] = useState("");
  const [capacity, setCapacity] = useState(4);
  const [mediaLimit, setMediaLimit] = useState<{enabled:boolean;max_members:number}|null>(null);
  const [meetingMode, setMeetingMode] = useState(false);
  const [volume, setVolume] = useState(65);
  const [maximum, setMaximum] = useState<number | null>(null);
  const [room, setRoom] = useState<Room | null>(null);
  const [error, setError] = useState("");
  const [connection, setConnection] = useState("Connecting…");
  const [busy, setBusy] = useState(false);
  const [playerReady, setPlayerReady] = useState(false);
  const [playerNotice, setPlayerNotice] = useState("");
  const [position, setPosition] = useState(0);
  const [seek, setSeek] = useState("");
  const [message, setMessage] = useState("");
  const [copyNotice, setCopyNotice] = useState("");
  const mount = useRef<HTMLDivElement>(null);
  const player = useRef<Player | null>(null);
  const ready = useRef(false);
  const latest = useRef<TimedRoom | null>(null);
  const alive = useRef(true);
  const active = useRef(false);
  const pollAbort = useRef<AbortController | null>(null);
  const lastSyncSeek = useRef(0);
  const request = useCallback(async <T,>(path: string, method = "GET", body?: unknown, signal?: AbortSignal): Promise<T> => {
    const response = await fetch(`${apiBase.replace(/\/$/, "")}/watch-party${path}`, {method, headers: {Authorization: `Bearer ${token}`, ...(body !== undefined ? {"Content-Type": "application/json"} : {})}, body: body === undefined ? undefined : JSON.stringify(body), cache: "no-store", signal});
    const data = await response.json().catch(() => null);
    if (!response.ok) throw new APIError(response.status, data?.error || `Watch Party request failed (${response.status}).`);
    return data as T;
  }, [apiBase, token]);
  useEffect(() => { alive.current = true; return () => { alive.current = false; pollAbort.current?.abort(); }; }, []);
  useEffect(() => {
    const controller = new AbortController();
    void request<{max_members: number}>("/limits", "GET", undefined, controller.signal).then((data) => {
      if (controller.signal.aborted) return;
      if (!Number.isInteger(data.max_members) || data.max_members < 2 || data.max_members > 100) throw new Error("Invalid room capacity configuration.");
      setMaximum(data.max_members); setCapacity((n) => Math.min(n, data.max_members));
    }).catch((e: unknown) => { if (!controller.signal.aborted) setError(e instanceof Error ? e.message : "Room limits unavailable."); });
    return () => controller.abort();
  }, [request]);
  useEffect(() => {
    const controller = new AbortController();
    void request<{enabled:boolean;max_members:number}>("/media/limits", "GET", undefined, controller.signal).then(data => { if (!controller.signal.aborted) setMediaLimit(data); }).catch(() => {});
    return () => controller.abort();
  }, [request]);
  useEffect(() => { if (playerReady) { try { player.current?.setVolume(volume); } catch { /* unavailable */ } } }, [volume, playerReady]);
  const accept = useCallback((next: Room) => {
    if (!alive.current || !active.current) return;
    const old = latest.current;
    if (old && (old.room.code !== next.code || old.room.revision > next.revision)) return;
    latest.current = {room: next, receivedAt: performance.now()}; setRoom(next); setPosition(next.position);
  }, []);
  const resetRoom = useCallback(() => {
    active.current = false; pollAbort.current?.abort(); latest.current = null; setRoom(null); setMeetingMode(false); sessionStorage.removeItem(savedCodeKey); setConnection("Disconnected");
  }, []);
  async function enter(path: string, body?: unknown) {
    setBusy(true); setError("");
    try {
      const result = await request<Room>(path, "POST", body);
      if (!alive.current) return;
      active.current = true; latest.current = null; accept(result); sessionStorage.setItem(savedCodeKey, result.code); setJoinCode(result.code); setConnection("Connected");
    } catch (e) { if (alive.current) setError(e instanceof Error ? e.message : "Could not enter room."); }
    finally { if (alive.current) setBusy(false); }
  }
  function create(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); const id = videoID(video);
    if (!id) { setError("Enter a valid YouTube video URL or video ID."); return; }
    if (maximum === null || !Number.isInteger(capacity) || capacity < 2 || capacity > maximum) { setError("Choose a valid participant limit."); return; }
    void enter("/rooms", {video_id: id, capacity});
  }
  function join(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); const code = roomCode(joinCode);
    if (!/^[a-f0-9]{16}$/.test(code)) { setError("Enter the full 16-character room code or invite link."); return; }
    void enter(`/rooms/${code}/join`);
  }
  const code = room?.code;
  useEffect(() => {
    if (!code) return;
    const controller = new AbortController(); pollAbort.current = controller;
    const loop = async () => {
      let failures = 0;
      while (!controller.signal.aborted) {
        try {
          const after = latest.current?.room.revision ?? 0;
          const attempt = new AbortController();
          const abort = () => attempt.abort(); controller.signal.addEventListener("abort", abort, {once: true});
          const timer = window.setTimeout(abort, 30000);
          let result: Room;
          try { result = await request<Room>(`/rooms/${code}?after=${after}&wait=1`, "GET", undefined, attempt.signal); }
          finally { window.clearTimeout(timer); controller.signal.removeEventListener("abort", abort); }
          if (controller.signal.aborted) break;
          accept(result); setConnection("Connected"); failures = 0;
          // Protection against a misconfigured server returning immediately forever.
          await sleep(150);
        } catch (e) {
          if (controller.signal.aborted) break;
          if (e instanceof APIError && [401, 403, 404].includes(e.status)) { resetRoom(); setError(e.message); break; }
          setConnection("Reconnecting…"); failures++; await sleep(Math.min(5000, 750 * failures));
        }
      }
    };
    void loop(); return () => { controller.abort(); if (pollAbort.current === controller) pollAbort.current = null; };
  }, [code, request, accept, resetRoom]);
  const synchronize = useCallback((force = false) => {
    const p = player.current, current = latest.current;
    if (!p || !ready.current || !current) return;
    try {
      const target = targetPosition(current); const duration = p.getDuration(); const bounded = duration > 0 ? Math.min(duration, target) : target;
      const state = p.getPlayerState(); const shouldPlay = current.room.playing && !(duration > 0 && target >= duration - 0.25);
      const drift = Math.abs(p.getCurrentTime() - bounded);
      if ((force || drift > (shouldPlay ? 1.7 : 0.65)) && (force || state !== 3 || !shouldPlay) && (force || performance.now() - lastSyncSeek.current > 2500)) { p.seekTo(bounded, true); lastSyncSeek.current = performance.now(); }
      if (shouldPlay && (force || (state !== 1 && state !== 3))) p.playVideo();
      else if (!shouldPlay && state !== 2 && state !== 0 && state !== -1 && state !== 5) p.pauseVideo();
    } catch { /* Player API not initialized or video restricted. */ }
  }, []);
  const id = room?.video_id;
  useEffect(() => {
    const container = mount.current; if (!id || !container) return;
    let disposed = false; let instance: Player | null = null; ready.current = false; setPlayerReady(false); setPlayerNotice("");
    const frame = document.createElement("iframe");
    frame.title = "Synchronized YouTube video";
    frame.src = `https://www.youtube-nocookie.com/embed/${encodeURIComponent(id)}?enablejsapi=1&controls=0&disablekb=1&playsinline=1&origin=${encodeURIComponent(window.location.origin)}`;
    frame.allow = "accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"; frame.allowFullscreen = true;
    container.replaceChildren(frame);
    void loadPlayerAPI().then((api) => {
      if (disposed) return;
      instance = new api.Player(frame, {events: {
        onReady: ({target}) => { if (disposed) return; player.current = target; ready.current = true; setPlayerReady(true); synchronize(true); },
        onError: ({data}) => { if (!disposed) setPlayerNotice(`Video playback unavailable (YouTube error ${data}). The video may not allow embedding.`); },
        onAutoplayBlocked: () => { if (!disposed) setPlayerNotice("Browser blocked automatic playback. Click Enable / resync playback."); },
      }});
    }).catch((e: unknown) => { if (!disposed) setPlayerNotice(e instanceof Error ? e.message : "Player unavailable."); });
    const interval = window.setInterval(() => { synchronize(); if (latest.current) setPosition(targetPosition(latest.current)); }, 1000);
    return () => { disposed = true; ready.current = false; window.clearInterval(interval); try { instance?.destroy(); } catch { /* cleanup */ } player.current = null; container.replaceChildren(); };
  }, [id, synchronize]);
  const revision = room?.revision;
  useEffect(() => { synchronize(); }, [revision, synchronize]);
  async function mutate(path: string, body: unknown) {
    setBusy(true); setError("");
    try { const next = await request<Room>(path, "POST", body); accept(next); if (path.endsWith("/control")) synchronize(true); return true; }
    catch (e) { if (alive.current) setError(e instanceof Error ? e.message : "Request failed."); return false; }
    finally { if (alive.current) setBusy(false); }
  }
  function control(action: "play" | "pause" | "seek", seconds?: number) {
    if (!room?.is_host || !latest.current) return;
    let target = seconds ?? targetPosition(latest.current);
    if (seconds === undefined && player.current && ready.current) { try { const t = player.current.getCurrentTime(); if (Number.isFinite(t) && t >= 0) target = t; } catch { /* server position */ } }
    if (!Number.isFinite(target) || target < 0 || target > 86400) { setError("Enter a position between 0 and 86400 seconds."); return; }
    // Direct user activation helps browsers permit host playback.
    if (action === "play") { try { player.current?.playVideo(); } catch { /* sync after response */ } }
    void mutate(`/rooms/${room.code}/control`, {action, position: target});
  }
  async function leave() {
    if (!room) return; setBusy(true); setError("");
    try { await request(`/rooms/${room.code}`, "DELETE"); resetRoom(); setCopyNotice(""); }
    catch (e) { if (e instanceof APIError && [403,404].includes(e.status)) resetRoom(); else setError(e instanceof Error ? e.message : "Could not leave room."); }
    finally { if (alive.current) setBusy(false); }
  }
  async function send(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); if (!room || !message.trim()) return;
    const sent = await mutate(`/rooms/${room.code}/chat`, {text: message.trim()}); if (sent) setMessage("");
  }
  async function copyInvite() {
    if (!room) return;
    const url = new URL("/", window.location.origin); url.searchParams.set("watchParty", room.code);
    try { await navigator.clipboard.writeText(url.toString()); setCopyNotice("Invite link copied."); }
    catch { setCopyNotice("Copy the room code below and send it to your friends."); }
  }
  return <section className="wp" aria-label="Watch Party">
    <div className="wp-intro"><span className="wp-kicker">STUDY TOGETHER</span><h2>One video. One room.</h2><p>Watch an embeddable YouTube video together, chat and optionally join a private voice/video call. The host keeps playback in sync.</p></div>
    {error && <p className="wp-error" role="alert">{error}</p>}
    {!room ? <div className="wp-lobby">
      <form className="wp-card" onSubmit={create}><h3>Create a room</h3><p>Choose how many people can join, including you.</p>
        <label>YouTube URL<input required value={video} onChange={(e) => setVideo(e.target.value)} placeholder="https://www.youtube.com/watch?v=…" maxLength={500}/></label>
        <label>Maximum participants {maximum !== null ? `(2–${maximum})` : "(loading…)"}<input type="number" required min={2} max={maximum ?? 50} step={1} value={capacity} onChange={(e) => setCapacity(Number(e.target.value))}/></label>
        {mediaLimit?.enabled && <p>Live calls: choose up to {mediaLimit.max_members} participants. Larger rooms support synchronized video and chat.</p>}
        <button className="wp-primary" disabled={busy || maximum === null}>Create Watch Party</button>
      </form>
      <form className="wp-card" onSubmit={join}><h3>Join a room</h3><p>Ask your friend for an invite link or room code. Sign-in is required.</p>
        <label>Invite link or code<input required value={joinCode} onChange={(e) => setJoinCode(e.target.value)} placeholder="16-character room code" maxLength={500}/></label>
        <button className="wp-primary" disabled={busy}>Join Watch Party</button>
      </form>
    </div> : <>
      <div className="wp-room-head wp-card"><div><span className="wp-kicker">{room.is_host ? "YOU ARE THE HOST" : "GUEST"}</span><h3>{room.members.length} / {room.capacity} participants</h3><p>{connection} · {room.playing ? "Playing" : "Paused"} · {formatTime(position)}</p></div><div className="wp-actions"><button onClick={() => void copyInvite()}>Copy invite</button><button disabled={busy} onClick={() => void leave()}>{room.is_host ? "End room" : "Leave room"}</button></div><div className="wp-code"><span>Room code</span><code>{room.code}</code><small aria-live="polite">{copyNotice}</small></div></div>
      <div className="wp-layout"><div className="wp-card"><div className="wp-video-stage" hidden={meetingMode}><div className="wp-player" ref={mount}/><div className="wp-actions wp-player-actions"><button disabled={!playerReady} onClick={() => {setPlayerNotice(""); synchronize(true);}}>Enable / resync playback</button><span>{formatTime(position)}</span></div><label className="wp-local-volume">My video volume <input type="range" min={0} max={100} value={volume} onChange={e=>setVolume(Number(e.target.value))}/><span>{volume}%</span></label>
      {playerNotice && <p role="status" className="wp-notice">{playerNotice}</p>}
      {room.is_host ? <div className="wp-host-controls"><div className="wp-actions"><button className="wp-primary" disabled={busy || !playerReady} onClick={() => control(room.playing ? "pause" : "play")}>{room.playing ? "Pause everyone" : "Play together"}</button><button disabled={busy || !playerReady} onClick={() => control("seek", Math.max(0, position - 10))}>−10s</button><button disabled={busy || !playerReady} onClick={() => control("seek", Math.min(86400, position + 10))}>+10s</button></div><form className="wp-actions" onSubmit={(e) => {e.preventDefault(); if (seek.trim()) control("seek", Number(seek));}}><label className="wp-inline">Seek to seconds<input aria-label="Seek position in seconds" type="number" min={0} max={86400} step={1} value={seek} onChange={(e) => setSeek(e.target.value)} required/></label><button disabled={busy || !playerReady}>Seek everyone</button></form></div> : <p>Playback is controlled by the host. Use resync if your browser gets behind.</p>}
      </div><LiveMeeting key={room.code} apiBase={apiBase} token={token} code={room.code} capacity={room.capacity} members={room.members} you={room.you} isHost={room.is_host} connected={connection === "Connected"} meetingMode={meetingMode} setMeetingMode={setMeetingMode} onRemove={async seat => { return await mutate(`/rooms/${room.code}/remove`, {seat}); }}/></div><aside className="wp-card wp-side"><h3>People <small>{room.members.length}/{room.capacity}</small></h3><div className="wp-members">{room.members.map((m) => <div key={m.seat}><span className="wp-dot"/><span>{m.name}{m.host ? " · Host" : ""} {m.seat === room.you ? "(you)" : ""}</span></div>)}</div><h3>Group chat</h3><div className="wp-chat" aria-live="polite">{room.messages.length === 0 && <p>No messages yet. Say hello!</p>}{room.messages.map((m) => <div className="wp-message" key={m.id}><strong>{m.seat === room.you ? "You" : m.name}</strong><p>{m.text}</p></div>)}</div><form onSubmit={(e) => void send(e)} className="wp-chat-form"><input aria-label="Chat message" value={message} onChange={(e) => setMessage(e.target.value)} maxLength={500} placeholder="Message your room…" required/><button className="wp-primary" disabled={busy || !message.trim()}>Send</button></form></aside></div>
      <p className="wp-footnote">Rooms are temporary. Keep this page open while hosting. Rejoin with the room code after a short disconnection. Ads, buffering and embedding restrictions can affect synchronization.</p>
    </>}
  </section>;
}
