import { useEffect, useRef } from 'react';
import type { RefObject } from 'react';

export type LessonControls = { readTimestamp: () => number | null; pause: () => void };
type YouTubePlayer = { getCurrentTime: () => number; pauseVideo: () => void; destroy: () => void };
type YouTubeAPI = { Player: new (element: HTMLElement, options: { events: { onReady: (event: { target: YouTubePlayer }) => void } }) => YouTubePlayer };
const youtubeWindow = window as Window & { YT?: YouTubeAPI };
let apiPromise: Promise<YouTubeAPI> | null = null;

function loadYouTubeAPI() {
  if (youtubeWindow.YT?.Player) return Promise.resolve(youtubeWindow.YT);
  if (apiPromise) return apiPromise;
  apiPromise = new Promise<YouTubeAPI>((resolve, reject) => {
    if (!document.querySelector('script[src="https://www.youtube.com/iframe_api"]')) {
      const script = document.createElement('script');
      script.src = 'https://www.youtube.com/iframe_api';
      script.async = true;
      document.head.appendChild(script);
    }
    let tries = 0;
    const timer = window.setInterval(() => {
      if (youtubeWindow.YT?.Player) {
        window.clearInterval(timer);
        resolve(youtubeWindow.YT);
      } else if (++tries >= 100) {
        window.clearInterval(timer);
        reject(new Error('YouTube controls unavailable'));
      }
    }, 100);
  }).catch((error: unknown) => { apiPromise = null; throw error; });
  return apiPromise;
}

// The existing iframe remains usable if the optional YouTube API fails to load.
export function LessonVideo({ videoId, controls }: { videoId: string; controls: RefObject<LessonControls | null> }) {
  const host = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const container = host.current;
    if (!container) return;
    let disposed = false;
    let player: YouTubePlayer | null = null;
    controls.current = null;
    const frame = document.createElement('iframe');
    frame.className = 'youtube-frame';
    frame.src = `https://www.youtube-nocookie.com/embed/${encodeURIComponent(videoId)}?enablejsapi=1&origin=${encodeURIComponent(window.location.origin)}`;
    frame.title = 'YouTube learning video';
    frame.allow = 'accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share';
    frame.allowFullscreen = true;
    container.replaceChildren(frame);
    void loadYouTubeAPI().then((api) => {
      if (disposed) return;
      player = new api.Player(frame, { events: { onReady: ({ target }) => {
        if (disposed) return;
        controls.current = {
          readTimestamp: () => {
            try { const value = target.getCurrentTime(); return Number.isFinite(value) && value >= 0 ? value : null; }
            catch { return null; }
          },
          pause: () => { try { target.pauseVideo(); } catch { /* Player is not ready. */ } },
        };
      } } });
    }).catch(() => { /* Preserve the normal embedded player and manual controls. */ });
    return () => {
      disposed = true;
      controls.current = null;
      try { player?.destroy(); } catch { /* Optional API cleanup. */ }
      container.replaceChildren();
    };
  }, [videoId, controls]);
  return <div className="ac-lesson-video-host" ref={host} />;
}
