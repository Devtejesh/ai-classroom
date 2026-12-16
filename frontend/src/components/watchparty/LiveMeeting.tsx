import { useCallback, useEffect, useRef, useState } from "react";
import { Room, RoomEvent, Track } from "livekit-client";
import type { Participant, TrackPublication } from "livekit-client";
import "./live-meeting.css";

type Member = { seat: number; name: string; host: boolean };
type Props = {
  apiBase: string; token: string; code: string; capacity: number; members: Member[]; you: number; isHost: boolean;
  connected: boolean; meetingMode: boolean; setMeetingMode: (value: boolean) => void;
  onRemove: (seat: number) => Promise<boolean>;
  groupStudy?: boolean;
};
type MediaLimits = { enabled: boolean; max_members: number };
type MediaToken = { url: string; token: string };

function MediaVideo({ publication, label }: { publication: TrackPublication | undefined; label: string }) {
  const element = useRef<HTMLVideoElement>(null);
  const track = publication?.track;
  useEffect(() => {
    const el = element.current;
    if (!track || !el) return;
    track.attach(el);
    // Video audio is rendered separately, so local tracks cannot echo.
    el.muted = true;
    return () => { track.detach(el); };
  }, [track]);
  return <video ref={element} autoPlay playsInline muted aria-label={label} />;
}
function MediaAudio({ publication }: { publication: TrackPublication }) {
  const element = useRef<HTMLAudioElement>(null);
  const track = publication.track;
  useEffect(() => {
    const el = element.current;
    if (!track || !el) return;
    track.attach(el);
    return () => { track.detach(el); };
  }, [track]);
  return <audio ref={element} autoPlay />;
}

export function LiveMeeting({apiBase,token,code,capacity,members,you,isHost,connected,meetingMode,setMeetingMode,onRemove,groupStudy=false}: Props) {
  const [limits,setLimits] = useState<MediaLimits | null>(null);
  const [room,setRoom] = useState<Room | null>(null);
  const [version,setVersion] = useState(0);
  const [status,setStatus] = useState("Not connected to audio/video");
  const [error,setError] = useState("");
  const [busy,setBusy] = useState(false);
  const [consent,setConsent] = useState(false);
  const active = useRef<Room | null>(null);
  const generation = useRef(0);
  const mounted = useRef(true);
  const connecting = useRef(false);
  const mediaRequest = useRef<AbortController | null>(null);
  const refresh = useCallback(() => { if(mounted.current) setVersion(v=>v+1); },[]);
  const request = useCallback(async <T,>(path:string,method="GET",body?:unknown,signal?:AbortSignal):Promise<T>=>{
    const res=await fetch(`${apiBase.replace(/\/$/, "")}/${groupStudy?"banking":"watch-party"}${groupStudy?path.replace("/rooms/","/groups/").replace("/media/limits","/group-media/limits"):path}`,{method,signal,cache:"no-store",headers:{Authorization:`Bearer ${token}`,...(body===undefined?{}:{"Content-Type":"application/json"})},body:body===undefined?undefined:JSON.stringify(body)});
    const data=await res.json().catch(()=>null);
    if(!res.ok) throw new Error(data?.error || `Media request failed (${res.status})`);
    return data as T;
  },[apiBase,token,groupStudy]);
  const stop = useCallback(() => {
    generation.current++;
    connecting.current=false;
    mediaRequest.current?.abort(); mediaRequest.current=null;
    const current=active.current;active.current=null;
    if(current) void current.disconnect().catch(()=>{});
    if(mounted.current){setRoom(null);setBusy(false);setStatus("Not connected to audio/video");}
  },[]);
  useEffect(()=>{mounted.current=true;return()=>{mounted.current=false;stop();};},[code,token,stop]);
  useEffect(()=>{
    const abort=new AbortController();
    void request<MediaLimits>("/media/limits","GET",undefined,abort.signal).then(data=>{if(!abort.signal.aborted)setLimits(data);}).catch(()=>{if(!abort.signal.aborted)setLimits({enabled:false,max_members:8});});
    return()=>abort.abort();
  },[request]);
  // If playback membership cannot be verified for an extended period, leave media too.
  useEffect(()=>{if(connected)return;const timer=window.setTimeout(stop,35000);return()=>window.clearTimeout(timer);},[connected,stop]);
  useEffect(()=>{
    if(!room)return;
    const events=[RoomEvent.ParticipantConnected,RoomEvent.ParticipantDisconnected,RoomEvent.TrackSubscribed,RoomEvent.TrackUnsubscribed,RoomEvent.TrackPublished,RoomEvent.TrackUnpublished,RoomEvent.TrackMuted,RoomEvent.TrackUnmuted,RoomEvent.LocalTrackPublished,RoomEvent.LocalTrackUnpublished,RoomEvent.ActiveSpeakersChanged,RoomEvent.ConnectionStateChanged];
    for(const event of events) room.on(event,refresh);
    const disconnected=()=>{if(active.current===room){active.current=null;if(mounted.current){setRoom(null);setStatus("Call disconnected. You can rejoin.");}}};
    room.on(RoomEvent.Disconnected,disconnected);refresh();
    return()=>{for(const event of events)room.off(event,refresh);room.off(RoomEvent.Disconnected,disconnected);};
  },[room,refresh]);
  async function join(){
    if(!limits?.enabled||capacity>limits.max_members||!consent||connecting.current||active.current||!connected)return;
    connecting.current=true;const attempt=++generation.current;const controller=new AbortController();mediaRequest.current=controller;
    setBusy(true);setError("");setStatus("Connecting to private call…");
    let next:Room|null=null;
    try{
      const credentials=await request<MediaToken>(`/rooms/${code}/media-token`,"POST",undefined,controller.signal);
      if(!mounted.current||attempt!==generation.current)return;
      next=new Room({adaptiveStream:true,dynacast:true});active.current=next;
      await next.connect(credentials.url,credentials.token,{autoSubscribe:true});
      if(!mounted.current||attempt!==generation.current){await next.disconnect();return;}
      setRoom(next);setStatus("Audio/video connected · camera and microphone off");
      try{await next.startAudio();}catch{setError("Your browser blocked audio. Click Enable sound.");}
    }catch(e){if(next)void next.disconnect().catch(()=>{});if(active.current===next)active.current=null;if(mounted.current&&attempt===generation.current){setStatus("Call not connected");setError(e instanceof Error?e.message:"Could not connect to call.");}}
    finally{if(attempt===generation.current){connecting.current=false;mediaRequest.current=null;if(mounted.current)setBusy(false);}}
  }
  async function action(fn:()=>Promise<unknown>){if(!active.current||busy)return;setBusy(true);setError("");try{await fn();refresh();}catch(e){if(mounted.current)setError(e instanceof Error?e.message:"Media action failed. Check browser permissions.");}finally{if(mounted.current)setBusy(false);}}
  const participants = new Map<number,Participant>();
  if(room){participants.set(you,room.localParticipant);for(const p of room.remoteParticipants.values()){const seat=Number(p.identity.replace(/^seat-/,""));if(Number.isInteger(seat)&&seat>0)participants.set(seat,p);}}
  const local=room?.localParticipant;
  const microphone=!!local?.isMicrophoneEnabled,camera=!!local?.isCameraEnabled,sharing=!!local?.isScreenShareEnabled;
  const speaking=new Set(room?.activeSpeakers.map(p=>p.identity)||[]);
  // version triggers a re-render on SDK changes, even when participant objects retain identity.
  return <section className={`ac-live ${meetingMode?"ac-live-meeting":""}`} aria-label="Live voice and video call" data-media-version={version}>
    <header className="ac-live-header"><div><span className="wp-kicker">LIVE TOGETHER</span><h3>Friends in your room</h3><p>{status}</p></div>{!groupStudy&&<div className="wp-actions"><button type="button" aria-pressed={!meetingMode} onClick={()=>setMeetingMode(false)}>🎬 Theatre</button><button type="button" aria-pressed={meetingMode} onClick={()=>setMeetingMode(true)}>▦ Meeting</button></div>}</header>
    {error&&<p role="alert" className="wp-error">{error}</p>}
    {!limits?<p>Checking live call availability…</p>:!limits.enabled?<p className="ac-live-note">Live calls are disabled. Room synchronization and chat still work normally.</p>:capacity>limits.max_members?<p className="ac-live-note">This room has a {capacity}-person limit. For live calls, create a room with at most {limits.max_members} participants.</p>:!room?<div className="ac-live-consent"><label><input type="checkbox" checked={consent} onChange={e=>setConsent(e.target.checked)}/> I am joining a private call with people I know. I understand that my camera and microphone are shared only when I turn them on.</label><button type="button" className="wp-primary" disabled={!consent||busy||!connected} onClick={()=>void join()}>{busy?"Connecting…":"Join voice / video call"}</button><small>Private invite rooms only. No recording initiated by this feature. Use adult-only test rooms until age and safety controls are added.</small></div>:<div className="ac-live-controls">
      <button type="button" aria-pressed={microphone} disabled={busy} onClick={()=>void action(()=>room.localParticipant.setMicrophoneEnabled(!microphone))}>{microphone?"🎙 Mute microphone":"🎙 Turn microphone on"}</button>
      <button type="button" aria-pressed={camera} disabled={busy} onClick={()=>void action(()=>room.localParticipant.setCameraEnabled(!camera))}>{camera?"📷 Turn camera off":"📷 Turn camera on"}</button>
      {!groupStudy&&<button type="button" aria-pressed={sharing} disabled={busy} onClick={()=>void action(()=>room.localParticipant.setScreenShareEnabled(!sharing))}>{sharing?"Stop screen sharing":"▣ Share screen"}</button>}
      <button type="button" onClick={()=>void action(()=>room.startAudio())}>Enable sound</button><button type="button" className="ac-live-end" onClick={stop}>Leave call</button>
    </div>}
    <div className="ac-live-grid">{members.map(member=>{
      const p=participants.get(member.seat);const cam=p?.getTrackPublication(Track.Source.Camera);const screen=p?.getTrackPublication(Track.Source.ScreenShare);const mic=p?.getTrackPublication(Track.Source.Microphone);const isLocal=member.seat===you;const talking=!!p&&speaking.has(p.identity);
      return <article className={`ac-live-tile ${talking?"ac-live-speaking":""}`} key={member.seat}>
        <div className="ac-live-picture">{cam?.track&&!cam.isMuted?<MediaVideo publication={cam} label={`${member.name} camera`}/>:<div className="ac-live-avatar" aria-hidden="true">{(member.name||"?").slice(0,1).toUpperCase()}</div>}{talking&&<span className="ac-live-talking">Speaking</span>}</div>
        <div className="ac-live-caption"><strong>{member.name}{isLocal?" (you)":""}{member.host?" · Host":""}</strong><small>{p?`${mic&&!mic.isMuted?"Mic on":"Mic off"} · ${cam&&!cam.isMuted?"Camera on":"Camera off"}`:"In room · not on call"}</small></div>
        {screen?.track&&!screen.isMuted&&<div className="ac-live-screen"><span>Screen share</span><MediaVideo publication={screen} label={`${member.name} screen`}/></div>}
        {p&&!isLocal&&Array.from(p.audioTrackPublications.values()).map(pub=><MediaAudio key={pub.trackSid} publication={pub}/>)}
        {isHost&&!member.host&&<div className="ac-live-host-actions">{p&&mic?.trackSid&&!mic.isMuted&&<button type="button" onClick={()=>{setError("");void request(`/rooms/${code}/mute`,"POST",{seat:member.seat,track_sid:mic.trackSid}).catch(e=>setError(e.message));}}>Mute mic</button>}<button type="button" onClick={()=>{if(window.confirm(`Remove ${member.name} from this watch room?`))void onRemove(member.seat);}}>Remove</button></div>}
      </article>;
    })}</div>
    <p className="ac-live-note">{groupStudy?"Use headphones to reduce echo. Calls are available only during group study.":"YouTube playback and call media are separate. Keep your movie volume low or use headphones while talking. Screen sharing is for content you are allowed to share."}</p>
  </section>;
}
