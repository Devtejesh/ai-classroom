import { useEffect, useRef, useState } from "react";
import type { FormEvent } from "react";
import "./youtube-discovery.css";

type Video = { id: string; title: string; channel: string; thumbnail: string; published: string; duration: string; views: string };
type Filters = { q: string; language: string; duration: string; order: string };
function durationLabel(value: string) {
  const m = /^PT(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?$/.exec(value);
  if (!m) return "";
  return (m[1] ? `${m[1]}:` : "") + (m[1] ? String(m[2] || 0).padStart(2, "0") : String(m[2] || 0)) + ":" + String(m[3] || 0).padStart(2, "0");
}
export function YouTubeDiscovery({ apiBase, token, disabled, onSelect }: { apiBase: string; token: string; disabled: boolean; onSelect: (url: string) => void }) {
  const [filters, setFilters] = useState<Filters>({ q: "", language: "", duration: "any", order: "relevance" });
  const [videos, setVideos] = useState<Video[]>([]);
  const [next, setNext] = useState("");
  const [submitted, setSubmitted] = useState<Filters | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [open, setOpen] = useState(true);
  const request = useRef<AbortController | null>(null);
  useEffect(() => () => request.current?.abort(), []);
  async function search(values: Filters, page = "") {
    if (!values.q.trim() || request.current || disabled) return;
    const controller = new AbortController(); request.current = controller;
    setBusy(true); setError("");
    if (!page) { setVideos([]); setNext(""); setSubmitted(values); }
    try {
      const params = new URLSearchParams({ ...values, q: values.q.trim(), pageToken: page });
      const response = await fetch(`${apiBase}/youtube/search?${params}`, { headers: { Authorization: `Bearer ${token}` }, signal: controller.signal });
      const data = await response.json();
      if (!response.ok) throw new Error(typeof data.error === "string" ? data.error : "Search failed.");
      if (!Array.isArray(data.videos)) throw new Error("Invalid search response.");
      if (controller.signal.aborted) return;
      setVideos(old => page ? [...old, ...data.videos.filter((v: Video) => !old.some(item => item.id === v.id))] : data.videos);
      setNext(typeof data.nextPageToken === "string" ? data.nextPageToken : "");
    } catch (e) { if (!controller.signal.aborted) setError(e instanceof Error ? e.message : "Search failed."); }
    finally { if (request.current === controller) { request.current = null; if (!controller.signal.aborted) setBusy(false); } }
  }
  function submit(event: FormEvent) { event.preventDefault(); void search(filters); }
  return <section className="ac-yt-discovery" aria-label="YouTube discovery">
    <div className="ac-yt-heading"><div><span className="ac-yt-kicker">YOUTUBE · LEARN WITH AI</span><h2>Discover your next lesson</h2></div><button type="button" onClick={() => setOpen(!open)} aria-expanded={open}>{open ? "Hide search" : "Find videos"}</button></div>
    {open && <><form onSubmit={submit} className="ac-yt-form">
      <div className="ac-yt-search"><input aria-label="Search YouTube" placeholder="Search any topic, course or tutorial" value={filters.q} maxLength={200} onChange={e => setFilters(f => ({ ...f, q: e.target.value }))} /><button type="submit" disabled={busy || disabled || !filters.q.trim()}>{busy ? "Searching…" : "Search"}</button></div>
      <div className="ac-yt-filters"><select aria-label="Video language preference" value={filters.language} onChange={e => setFilters(f => ({ ...f, language: e.target.value }))}><option value="">Any language</option><option value="en">English</option><option value="te">Telugu</option><option value="hi">Hindi</option><option value="ta">Tamil</option><option value="kn">Kannada</option><option value="ml">Malayalam</option></select><select aria-label="Duration" value={filters.duration} onChange={e => setFilters(f => ({ ...f, duration: e.target.value }))}><option value="any">Any duration</option><option value="short">Under 4 min</option><option value="medium">4–20 min</option><option value="long">Over 20 min</option></select><select aria-label="Sort results" value={filters.order} onChange={e => setFilters(f => ({ ...f, order: e.target.value }))}><option value="relevance">Relevance</option><option value="date">Newest</option><option value="viewCount">Most viewed</option><option value="rating">Rating</option></select></div>
    </form><div className="ac-yt-topics">{["Python", "Go programming", "Generative AI", "System design", "SQL"].map(q => <button key={q} type="button" disabled={busy || disabled} onClick={() => { const f = { ...filters, q }; setFilters(f); void search(f); }}>{q}</button>)}</div>
    <div aria-live="polite">{error && <p role="alert" className="ac-yt-error">{error}</p>}{busy && <p>Searching YouTube…</p>}{!busy && submitted && !videos.length && !error && <p>No matching videos found. Try a different keyword.</p>}</div>
    <div className="ac-yt-grid">{videos.map(v => <article key={v.id} className="ac-yt-card"><button type="button" disabled={disabled} onClick={() => { setOpen(false); onSelect(`https://www.youtube.com/watch?v=${v.id}`); }}><div className="ac-yt-thumb"><img src={v.thumbnail} alt="" loading="lazy" referrerPolicy="no-referrer" />{v.duration && <span>{durationLabel(v.duration)}</span>}</div><strong>{v.title}</strong><small>{v.channel}</small><small>{v.views ? `${Intl.NumberFormat(undefined, { notation: "compact" }).format(Number(v.views))} views` : ""}{v.published ? ` · ${v.published.slice(0, 10)}` : ""}</small><span className="ac-yt-action">Open in classroom →</span></button><a href={`https://www.youtube.com/watch?v=${v.id}`} target="_blank" rel="noreferrer">Watch on YouTube</a><button className="ac-yt-related" type="button" disabled={busy || disabled} onClick={() => { const f = { ...filters, q: v.title.slice(0, 200), order: "relevance" }; setFilters(f); void search(f); }}>Find similar lessons</button></article>)}</div>
    {next && submitted && <button className="ac-yt-more" type="button" disabled={busy || disabled} onClick={() => void search(submitted, next)}>Load more</button>}</>}
  </section>;
}
