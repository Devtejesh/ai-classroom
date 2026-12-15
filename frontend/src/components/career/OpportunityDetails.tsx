import "./opportunity-details.css";
export type Detail = {application_start?:string;application_end?:string;posted_at?:string;qualification?:string;experience?:string;salary?:string;location?:string;vacancies?:string;age_limit?:string;fee?:string;duration?:string;pdf_url?:string;apply_url?:string;detail_excerpt?:string};
export type Opportunity = {url:string;title:string;description?:string;eligibility?:string;deadline?:string;details?:Detail|null;detail_status?:string;first_seen_at?:string|null};
const safe=(v?:string)=>{try{const u=new URL(v||"");return u.protocol==="https:"&&!u.username&&!u.password?u.href:"";}catch{return "";}};
export const todayISO=()=>{const p=new Intl.DateTimeFormat("en-GB",{timeZone:"Asia/Kolkata",year:"numeric",month:"2-digit",day:"2-digit"}).formatToParts(new Date());const get=(t:string)=>p.find(x=>x.type===t)?.value||"";return `${get("year")}-${get("month")}-${get("day")}`;};
export function deadlineDay(n:Opportunity){const d=n.details?.application_end;return d&&/^\d{4}-\d{2}-\d{2}$/.test(d)?d:"";}
export function isUpcoming(n:Opportunity){
    const start=n.details?.application_start;
    return !!start && /^\\d{4}-\\d{2}-\\d{2}$/.test(start)
      && start>todayISO();
}
export function isExpired(n:Opportunity){const d=deadlineDay(n);return !!d&&d<todayISO();}
export function isClosing(n:Opportunity){const d=deadlineDay(n);if(!d||isExpired(n))return false;const days=(Date.parse(d)-Date.parse(todayISO()))/86400000;return !isUpcoming(n)&&days>=0&&days<=7;}
export function isNew(n:Opportunity){const d=n.first_seen_at;return !!d&&Number.isFinite(Date.parse(d))&&Date.now()-Date.parse(d)<86400000&&Date.parse(d)<=Date.now();}
export function OpportunityDetails({notice:n}:{notice:Opportunity}){const d=n.details||{};const pdf=safe(d.pdf_url)||(safe(n.url)&&/\.pdf(?:$|[?#])/i.test(n.url)?safe(n.url):"");const apply=safe(d.apply_url);const original=safe(n.url);const fields=[['Application start',d.application_start],['Application deadline',d.application_end||n.deadline],['Published date',d.posted_at],['Experience',d.experience],['Qualification',d.qualification],['Salary / stipend / funding',d.salary],['Location',d.location],['Vacancies',d.vacancies],['Age limit',d.age_limit],['Application fee',d.fee],['Duration',d.duration]];
 return <div className="op-details"><div className="op-flags">{isUpcoming(n)&&!isExpired(n)&&
        <span>Applications opening soon</span>}
        {isNew(n)&&<span>New to portal</span>}{isClosing(n)&&<span>Closing within 7 days</span>}{isExpired(n)&&<span>Deadline passed</span>}</div><dl>{fields.map(([label,value])=><div key={label}><dt>{label}</dt><dd>{value||(n.detail_status==="unavailable"
        ?"Source inaccessible"
        :!n.detail_status
        ?"Collection pending"
        :"Not confirmed from source")}</dd></div>)}</dl>{n.eligibility&&<details><summary>Eligibility — source excerpt</summary><p>{n.eligibility}</p></details>}{d.detail_excerpt&&<details><summary>Read source details</summary><p>{d.detail_excerpt}</p></details>}<small>{n.detail_status==="unavailable"?"Detail page inaccessible at last attempt; verify on official source.":!n.detail_status?"Detail collection pending.":"Details extracted from source; verify before applying."}</small><div className="op-links">{pdf&&<a href={pdf} target="_blank" rel="noopener noreferrer">Official notification PDF ↗</a>}{apply&&apply!==original&&<a href={apply} target="_blank" rel="noopener noreferrer">Official application link ↗</a>}{original&&original!==pdf&&<a href={original} target="_blank" rel="noopener noreferrer">Official posting / apply ↗</a>}{!apply&&pdf&&<small>Apply link not captured; see notification instructions.</small>}</div></div>;
}
