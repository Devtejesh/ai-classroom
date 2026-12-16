import "./opportunity-details.css";
export type Detail = {application_start?:string;application_end?:string;posted_at?:string;qualification?:string;experience?:string;salary?:string;location?:string;vacancies?:string;age_limit?:string;fee?:string;duration?:string;pdf_url?:string;apply_url?:string;detail_excerpt?:string};
export type Opportunity = {url:string;title:string;description?:string;eligibility?:string;deadline?:string;details?:Detail|null;detail_status?:string;first_seen_at?:string|null};
const safe=(v?:string)=>{try{const u=new URL(v||"");return u.protocol==="https:"&&!u.username&&!u.password?u.href:"";}catch{return "";}};
export const todayISO=()=>{const p=new Intl.DateTimeFormat("en-GB",{timeZone:"Asia/Kolkata",year:"numeric",month:"2-digit",day:"2-digit"}).formatToParts(new Date());const get=(t:string)=>p.find(x=>x.type===t)?.value||"";return `${get("year")}-${get("month")}-${get("day")}`;};
export function deadlineDay(n:Opportunity){const d=n.details?.application_end;return d&&/^\d{4}-\d{2}-\d{2}$/.test(d)?d:"";}
export function isUpcoming(n:Opportunity){
    const start=n.details?.application_start;
    return !!start && /^\d{4}-\d{2}-\d{2}$/.test(start)
      && start>todayISO();
}
export function isExpired(n:Opportunity){const d=deadlineDay(n);return !!d&&d<todayISO();}
export function isClosing(n:Opportunity){const d=deadlineDay(n);if(!d||isExpired(n))return false;const days=(Date.parse(d)-Date.parse(todayISO()))/86400000;return !isUpcoming(n)&&days>=0&&days<=7;}
export function isNew(n:Opportunity){const d=n.first_seen_at;return !!d&&Number.isFinite(Date.parse(d))&&Date.now()-Date.parse(d)<86400000&&Date.parse(d)<=Date.now();}
// V7.4: source-based, concise cards shared by every Career Hub category.
export function cleanCareerValue(value?: string | null): string {
 if (!value) return "";
 const s=value.trim();
 if (!s || /<\s*\/?[a-z][^>]*>|&(?:amp;)*lt;|\b(?:onclick|aria-label|tabindex|data-toggle|class)\s*=|navigation menu|skip to main content|screen reader access|accessibility options|innerpagebanners|asset publisher/i.test(s)) return "";
 return s.replace(/\s+/g," ").trim();
}
function dateLabel(value?:string){
 const s=cleanCareerValue(value);
 if(!/^\d{4}-\d{2}-\d{2}$/.test(s))return s;
 const t=new Date(s+"T00:00:00Z");
 return Number.isFinite(t.getTime())?t.toLocaleDateString("en-GB",{day:"2-digit",month:"short",year:"numeric",timeZone:"UTC"}):"";
}
export function OpportunityDetails({notice:n}:{notice:Opportunity}){
 const d=n.details||{};
 const original=safe(n.url);
 const pdf=safe(d.pdf_url)||(original&&/\.pdf(?:$|[?#])/i.test(original)?original:"");
 const apply=safe(d.apply_url);
 const fields:[string,string|undefined,boolean][]=[
  ["Total vacancies",d.vacancies,false],
  ["Application start",dateLabel(d.application_start),false],
  ["Last date to apply",dateLabel(d.application_end)||dateLabel(n.deadline),true],
  ["Qualification / eligibility",d.qualification,true],
  ["Age limit",d.age_limit,false],
  ["Experience",d.experience,false],
  ["Salary / stipend / funding",d.salary,false],
  ["Location",d.location,false],
  ["Duration",d.duration,false],
  ["Application fee",d.fee,false]
 ];
 const eligibility=cleanCareerValue(n.eligibility);
 const qualification=cleanCareerValue(d.qualification);
 return <div className="op-details op-v74">
  <div className="op-flags">{isUpcoming(n)&&!isExpired(n)&&<span>Applications opening soon</span>}{isNew(n)&&<span>New to portal</span>}{isClosing(n)&&<span>Closing within 7 days</span>}{isExpired(n)&&<span>Deadline passed</span>}</div>
  <dl>{fields.filter(([,v,required])=>required||cleanCareerValue(v)).map(([label,v])=><div key={label}><dt>{label}</dt><dd>{cleanCareerValue(v)||(label==="Qualification / eligibility"&&eligibility?eligibility.slice(0,400):"Not specified")}</dd></div>)}</dl>
  {eligibility&&qualification&&!eligibility.includes(qualification)&&<div className="op-v74-eligibility"><strong>Eligibility</strong><p>{eligibility.slice(0,400)}</p></div>}
  <div className="op-links">
   {apply&&!/\.pdf(?:$|[?#])/i.test(apply)&&!isExpired(n)&&<a href={apply} target="_blank" rel="noopener noreferrer">Apply Now ↗</a>}
   {pdf&&<a href={pdf} target="_blank" rel="noopener noreferrer">Official Notification ↗</a>}
   {original&&original!==pdf&&original!==apply&&<a href={original} target="_blank" rel="noopener noreferrer">View Official Posting ↗</a>}
  </div>
 </div>;
}
