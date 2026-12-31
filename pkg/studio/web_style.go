package studio

const studioAppCSS = `:root{
  --ground:#262d30;--well:#1c2225;--raise:#323b3f;--line:#465257;--line-soft:#364044;
  --ink:#eef2f1;--soft:#cfd8d9;--mute:#a4b1b4;
  --dom:#14a8a6;--intl:#a07fe6;
  --ok:#6fcb8b;--warn:#e8b54d;--bad:#f47c69;
  --tint-ok:#6fcb8b22;--tint-bad:#f47c6922;
  --sans:"FNVazir",system-ui,"Segoe UI",sans-serif;--mono:"FNMono",ui-monospace,Menlo,Consolas,monospace;
  color-scheme:dark;
}
[data-theme="light"]{
  --ground:#e3e7e4;--well:#fbfcfb;--raise:#f4f6f4;--line:#b3bdb9;--line-soft:#cdd5d1;
  --ink:#1b2224;--soft:#333e41;--mute:#536167;
  --dom:#00908c;--intl:#7446c6;
  --ok:#1d7a40;--warn:#8a5a00;--bad:#be3120;
  --tint-ok:#1d7a401f;--tint-bad:#be31201a;
  color-scheme:light;
}
*,*::before,*::after{box-sizing:border-box}
[hidden]{display:none!important}
html{font-size:14px}
body{margin:0;background:var(--ground);color:var(--ink);font-family:var(--sans);line-height:1.75;-webkit-font-smoothing:antialiased}
[dir="ltr"] .tbl,[dir="ltr"] .trick em{font-variant-numeric:tabular-nums}
h1,h2,p,ul,dl,dd,figure,fieldset{margin:0;padding:0;border:0;min-width:0}
ul{list-style:none}
h1{font-size:1.86rem;font-weight:850;line-height:1.45;text-wrap:balance}
h2{font-size:1.14rem;font-weight:750;line-height:1.6}
a{color:inherit;text-underline-offset:3px}
bdi[dir="ltr"],pre,.mono{font-family:var(--mono);font-size:.92em}
:focus-visible{outline:2px solid var(--ink);outline-offset:2px}
.sr,.skip:not(:focus){position:absolute;width:1px;height:1px;overflow:hidden;clip-path:inset(50%);white-space:nowrap}
.skip:focus{position:fixed;z-index:9;top:8px;inset-inline-start:8px;background:var(--ink);color:var(--ground);padding:6px 12px;border-radius:6px}

.app{display:grid;grid-template-columns:204px minmax(0,1fr);min-height:100vh}
.side{position:sticky;top:0;height:100vh;padding:22px 14px 18px;display:flex;flex-direction:column;gap:26px;border-inline-end:1px solid var(--line-soft);overflow-y:auto}
.brand{display:flex;align-items:center;gap:10px;padding-inline:3px}
.brand-mark svg{display:block;width:32px;height:32px}
.brand-name{font-weight:800;font-size:1.14rem}
.nav{display:grid;gap:2px}
.nav button{display:flex;align-items:center;gap:11px;padding:9px 10px;border:0;border-radius:7px;background:none;color:var(--soft);font:inherit;font-weight:600;text-align:start;cursor:pointer}
.nav svg{width:18px;height:18px;flex:none;fill:none;stroke:currentColor;stroke-width:1.8;stroke-linecap:round;stroke-linejoin:round}
.nav button:hover{background:var(--raise)}
.nav [aria-current]{background:var(--ink);color:var(--ground)}
.nav [aria-current]:hover{background:var(--ink)}
.nav-flag{width:8px;height:8px;border-radius:50%;background:currentColor;margin-inline-start:auto}
.side-foot{margin-top:auto;display:grid;gap:8px}
.credit{font-size:.86rem;color:var(--mute);padding-inline:10px}

.main{padding:28px 36px 72px;max-width:1240px;width:100%;margin-inline:auto;outline:0}
.view{display:grid;gap:26px;grid-template-columns:minmax(0,1fr)}
.view section{display:grid;gap:12px;align-content:start;min-width:0;grid-template-columns:minmax(0,1fr)}
.page p,.note,.meta,small{color:var(--mute)}
.page p{max-width:70ch}
.head{display:flex;align-items:center;justify-content:space-between;gap:10px 18px;flex-wrap:wrap}
.row,.checks{display:flex;align-items:center;gap:8px 10px;flex-wrap:wrap}
.checks{gap:6px 22px}
.spacer{flex:1}
.cols{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:30px 44px}
.grid4{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:12px 14px;margin-bottom:4px}
#mode-api,#mode-ssh{display:grid;grid-template-columns:minmax(0,1fr);gap:14px}
.wide{grid-column:span 2}
.span{grid-column:1/-1}
.note{font-size:.93rem;max-width:80ch}

.btn{font:inherit;font-weight:650;line-height:1.5;padding:7px 15px;border-radius:7px;border:1px solid var(--line);background:none;color:var(--ink);cursor:pointer;white-space:nowrap}
.btn:hover:not(:disabled){background:var(--raise);border-color:var(--mute)}
.btn:disabled{opacity:.45;cursor:not-allowed}
.btn.primary{background:var(--ink);color:var(--ground);border-color:var(--ink)}
.btn.primary:hover:not(:disabled){background:var(--soft);border-color:var(--soft)}
.btn.quiet{border-color:transparent;color:var(--soft);padding-inline:10px}
.btn.danger{border-color:var(--bad);color:var(--bad)}
.seg{display:inline-flex;border:1px solid var(--line);border-radius:7px;padding:2px;gap:2px;flex-wrap:wrap}
.side .seg{display:grid;grid-template-columns:1fr 1fr}
.seg button{font:inherit;font-size:.93rem;font-weight:600;line-height:1.5;border:0;background:none;color:var(--mute);padding:4px 11px;border-radius:5px;cursor:pointer;white-space:nowrap}
.seg button:hover{color:var(--ink)}
.seg [aria-pressed="true"]{background:var(--raise);color:var(--ink)}
[data-theme="light"] .seg [aria-pressed="true"]{background:var(--well)}

.field{display:grid;gap:4px;align-content:start;min-width:0}
.field>span{font-weight:600;color:var(--soft);font-size:.93rem}
.field.inline{display:flex;align-items:center;gap:9px;max-width:100%}
.field.inline>span{white-space:nowrap}
.field small{font-size:.86rem;line-height:1.55}
input[type="text"],input[type="password"],input[type="number"],select,textarea{width:100%;font:inherit;line-height:1.5;color:var(--ink);background:var(--well);border:1px solid var(--line);border-radius:7px;padding:7px 11px;min-height:38px}
select{appearance:none;padding-inline-end:32px;text-overflow:ellipsis;background-image:linear-gradient(45deg,#0000 50%,var(--mute) 50%),linear-gradient(135deg,var(--mute) 50%,#0000 50%);background-size:5px 5px;background-repeat:no-repeat;background-position:right 17px center,right 12px center}
[dir="rtl"] select{background-position:left 12px center,left 17px center}
select option{background:var(--well);color:var(--ink)}
input[dir="ltr"],textarea{font-family:var(--mono);font-size:.93rem;text-align:left}
textarea{resize:vertical;line-height:1.6}
.field.inline select{width:auto;min-width:0;flex:0 1 auto}
::placeholder{color:var(--mute);opacity:.75}
.check{display:inline-flex;align-items:center;gap:8px;cursor:pointer}
.check input{width:16px;height:16px;margin:0;accent-color:var(--ink);flex:none}

.verdict{display:flex;justify-content:space-between;align-items:flex-end;gap:16px 40px}
.verdict-text{max-width:46rem;min-width:0}
.meta{font-size:.93rem}
.score{flex:none;display:grid;justify-items:center;line-height:1.3;color:var(--mute);white-space:nowrap}
.score strong{font-size:3.7rem;font-weight:850;line-height:1.05;color:var(--ink)}
.stage{background:var(--well);border-radius:12px;padding:20px 26px 14px;margin-inline:-8px}
.stations{position:relative;height:1.8rem}
.stations.bottom{height:5.5rem}
.stations>div{position:absolute;top:0;width:19%;text-align:center;transform:translateX(-50%);line-height:1.6}
.stations>.edge-l{transform:none;text-align:left}
.stations>.edge-r{transform:translateX(-100%);text-align:right}
.top b{font-weight:700}
.bottom strong{display:block;font-size:1.2rem;font-weight:750;line-height:1.55}
.bottom span{display:block;font-size:.93rem;color:var(--mute)}
#cable-svg{display:block;width:100%;height:250px;overflow:visible}
.strand{fill:none;stroke-width:2;stroke:var(--line)}
.strand.dom{stroke:var(--dom)}
.strand.intl{stroke:var(--intl)}
.hit{fill:none;stroke:transparent;stroke-width:9;pointer-events:stroke}
.clamp{fill:var(--raise);stroke:var(--line);stroke-width:1}
.brick{fill:var(--line)}
.end-rst{stroke:var(--bad);stroke-width:3;stroke-linecap:round}
.end-drop{fill:var(--well);stroke:var(--warn);stroke-width:2}
.cable.focus .strand,.cable.focus .end-rst,.cable.focus .end-drop{opacity:.22}
.cable.focus .on{opacity:1!important}
.cable.focus .strand.on{stroke-width:3}
.pulse{fill:none;stroke:var(--ink);stroke-width:2;stroke-linecap:round;stroke-dasharray:14 170;animation:run 1.5s linear infinite}
@keyframes run{from{stroke-dashoffset:184}to{stroke-dashoffset:0}}
.reveal .strand.intl{stroke-dasharray:var(--len);stroke-dashoffset:var(--len);animation:out .9s .15s ease-out forwards}
@keyframes out{to{stroke-dashoffset:0}}
.key{display:flex;gap:4px 24px;flex-wrap:wrap;font-size:.93rem;color:var(--mute);padding-top:8px;border-top:1px solid var(--line-soft)}
.key li{display:inline-flex;align-items:center;gap:8px}
.key i{width:16px;height:3px;border-radius:2px;background:var(--intl)}
.key .k-rst{width:3px;height:12px;background:var(--bad)}
.key .k-drop{width:9px;height:9px;border-radius:50%;background:none;border:2px solid var(--warn)}
.scanbar{display:flex;flex-wrap:wrap;gap:8px 10px;align-items:center}
.scan-line{color:var(--mute)}
.scan-line.err{color:var(--bad)}
progress{flex-basis:100%;width:100%;height:4px;appearance:none;border:0;border-radius:2px;overflow:hidden;background:var(--line-soft)}
progress::-webkit-progress-bar{background:var(--line-soft)}
progress::-webkit-progress-value{background:var(--ink);transition:width .4s}
progress::-moz-progress-bar{background:var(--ink)}
.opts{flex-basis:100%;display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:14px 18px;padding-top:6px}
.opts .checks{grid-column:1/-1}
#report-body{display:grid;gap:34px;grid-template-columns:minmax(0,1fr)}

.advice{display:grid}
.advice>div{display:grid;grid-template-columns:9.5rem minmax(0,1fr) auto;gap:10px;align-items:center;padding:8px 0;border-bottom:1px solid var(--line-soft)}
.advice dt{color:var(--mute)}
.advice dd{font-weight:650;overflow-wrap:anywhere}
.advice .btn{padding:2px 10px;font-size:.93rem}
.meters{display:grid;gap:13px}
.meter{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:3px 12px}
.meter b{font-weight:600}
.meter small{grid-column:1/-1;font-size:.86rem;line-height:1.5}
.meter .track{grid-column:1/-1;height:6px;border-radius:3px;background:var(--line-soft);overflow:hidden}
.meter .fill{height:100%;border-radius:0 3px 3px 0}
[dir="rtl"] .meter .fill{border-radius:3px 0 0 3px}

.tricks{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:22px 30px}
.tricks h3{margin:0;font-size:1rem;font-weight:700;line-height:1.5}
.tricks header p{color:var(--mute);font-size:.93rem;padding-bottom:7px;border-bottom:1px solid var(--line)}
.trick{display:grid;grid-template-columns:14px minmax(0,1fr) auto;gap:0 8px;align-items:center;padding:6px 0;border-bottom:1px solid var(--line-soft);line-height:1.5}
.trick small{grid-column:2/-1;font-size:.86rem;line-height:1.45}
.trick em{font-style:normal;font-size:.93rem;color:var(--mute);grid-column:3;grid-row:1;text-align:end;white-space:nowrap}
.trick.hot{background:var(--raise)}
.mark{width:14px;height:14px;fill:none;stroke-width:2.6;stroke-linecap:round;stroke-linejoin:round;flex:none}
.mark.ok{stroke:var(--ok)}.mark.bad{stroke:var(--bad)}.mark.warn{stroke:var(--warn)}.mark.none{stroke:var(--mute)}
.signs li{display:grid;grid-template-columns:14px minmax(0,1fr);gap:0 9px;align-items:center;padding:6px 0;border-bottom:1px solid var(--line-soft)}
.signs small{grid-column:2;font-size:.8rem;line-height:1.4;direction:ltr;text-align:end}
[dir="ltr"] .signs small{text-align:start}
.prose{display:grid;gap:8px;max-width:72ch}
.prose.split{display:block;columns:2;column-gap:44px;max-width:none}
.prose.split li{break-inside:avoid;margin-bottom:8px}
.prose li{padding-inline-start:14px;position:relative;color:var(--soft)}
.prose li::before{content:"";position:absolute;inset-inline-start:0;top:.78em;width:5px;height:5px;border-radius:50%;background:var(--line)}
.view .prose+h2,.meters+h2,.signs+h2{margin-top:18px}

.scroll{overflow-x:auto}
.tbl{width:100%;border-collapse:collapse}
.tbl th{font-weight:600;font-size:.93rem;color:var(--mute);text-align:start;border-bottom:1px solid var(--line);padding:5px 10px;white-space:nowrap}
.tbl td{padding:7px 10px;border-bottom:1px solid var(--line-soft);vertical-align:middle}
.tbl th:first-child,.tbl td:first-child{padding-inline-start:0}
.tbl th:last-child,.tbl td:last-child{padding-inline-end:0}
.tbl .n{white-space:nowrap}
.tbl .end{text-align:end;white-space:nowrap}
.tbl .check{display:flex}
.tbl .btn{padding:2px 10px;font-size:.93rem}
.tbl .clip{max-width:17rem;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.tbl tr.current td{background:var(--raise)}
.state{display:flex;align-items:center;gap:7px;white-space:nowrap}
.empty{color:var(--mute);padding:10px 0}

.ask{display:flex;gap:10px}
.ask input{font-size:1.14rem;padding:10px 14px}
.picks{display:flex;gap:7px;flex-wrap:wrap;margin-top:-14px}
.picks .btn{padding:2px 11px;font-size:.93rem;font-family:var(--mono);font-weight:400}
.sites{display:grid;gap:0}
.site{padding:18px 0;border-top:1px solid var(--line-soft);display:grid;grid-template-columns:minmax(0,1fr) minmax(300px,420px);gap:6px 36px;align-items:start}
.site h2{direction:ltr;unicode-bidi:isolate;justify-self:start;overflow-wrap:anywhere}
.site p{max-width:62ch}
.site .say{font-weight:650}
.site .why{color:var(--mute)}
.hops{display:grid;grid-template-columns:repeat(4,1fr);text-align:center;grid-row:span 3}
.hop{position:relative;padding-top:24px;font-size:.93rem;line-height:1.5}
.hop::before{content:"";position:absolute;top:8px;inset-inline:0;height:3px;background:var(--line-soft)}
.hop:first-child::before{inset-inline-start:50%}
.hop:last-child::before{inset-inline-end:50%}
.hop.ok::before,.hop.ok::before{background:var(--intl)}
.hop i{position:absolute;top:2px;left:50%;width:15px;height:15px;margin-left:-7.5px;border-radius:50%;background:var(--ground);border:3px solid var(--line)}
.hop.ok i{border-color:var(--intl);background:var(--intl)}
.hop.blocked i{border-color:var(--bad);border-radius:2px;background:var(--bad);width:5px;height:19px;top:0;margin-left:-2.5px}
.hop.failed i{border-color:var(--warn)}
.hop small{display:block;font-size:.86rem}
.site.wait{opacity:.6}
.site details{grid-column:1/-1;color:var(--soft)}
.site summary{cursor:pointer;color:var(--mute);width:fit-content}
.site .facts{display:grid;grid-template-columns:max-content minmax(0,1fr);gap:2px 18px;padding-top:6px}
.facts dt{color:var(--mute)}
.facts dd{overflow-wrap:anywhere}

.code{position:relative}
.code pre{margin:0;background:var(--well);border-radius:9px;padding:16px 18px;max-height:420px;overflow:auto;white-space:pre-wrap;overflow-wrap:anywhere;line-height:1.65;font-size:.9rem;text-align:left}
.code .btn{position:absolute;top:9px;right:14px;padding:2px 11px;background:var(--ground)}
.code .add{display:block;color:var(--ok);background:var(--tint-ok)}
.code .del{display:block;color:var(--bad);background:var(--tint-bad)}
.code .hdr{display:block;color:var(--mute)}
.changes{font-family:var(--mono);font-size:.9rem;color:var(--soft);text-align:left;max-height:10rem;overflow:auto}
.changes:empty{display:none}

.monitor{display:grid;grid-template-columns:minmax(0,1fr) auto auto;gap:10px 18px;align-items:center;background:var(--well);border-radius:12px;padding:16px 22px;margin-inline:-8px}
.monitor p{color:var(--mute)}
.events{grid-column:1/-1;display:grid}
.events:empty{display:none}
.events li{display:grid;grid-template-columns:9rem minmax(0,1fr);gap:2px 14px;padding:8px 0;border-top:1px solid var(--line-soft)}
.events time{color:var(--mute)}
figure{display:grid;gap:8px;align-content:start}
figcaption{font-weight:700}
.plot{position:relative;direction:ltr;min-height:210px}
.plot svg{display:block;width:100%;height:210px;overflow:visible}
.plot text{fill:var(--mute);font:12px var(--sans)}
.plot .g{stroke:var(--line-soft)}
.plot .ln{fill:none;stroke-width:2;stroke-linejoin:round;stroke-linecap:round}
.plot .dot{stroke:var(--ground);stroke-width:2}
.plot .cross{stroke:var(--mute)}
.legend{display:flex;gap:18px;font-size:.93rem;color:var(--mute)}
.legend i{display:inline-block;width:16px;height:3px;border-radius:2px;margin-inline-end:7px;vertical-align:middle}
.delta-up{color:var(--ok)}.delta-down{color:var(--bad)}

.tip{position:fixed;z-index:20;pointer-events:none;max-width:290px;background:var(--ink);color:var(--ground);border-radius:7px;padding:7px 12px;font-size:.93rem;line-height:1.6}
.tip b{display:block}
.tip i{display:inline-block;width:12px;height:3px;border-radius:2px;margin-inline-end:7px;vertical-align:middle}
.toast{position:fixed;z-index:30;bottom:22px;left:50%;transform:translate(-50%,16px);opacity:0;pointer-events:none;background:var(--ink);color:var(--ground);font-weight:600;padding:9px 18px;border-radius:8px;max-width:min(560px,90vw);transition:opacity .18s,transform .18s}
.toast.show{opacity:1;transform:translate(-50%,0)}
dialog{border:0;border-radius:12px;background:var(--ground);color:var(--ink);padding:24px 26px;max-width:min(480px,92vw);box-shadow:0 0 0 1px var(--line),0 24px 60px #0007}
dialog::backdrop{background:#0b0f11a8}
dialog form{display:grid;gap:14px}
dialog p{color:var(--soft);overflow-wrap:anywhere}
#qr-svg{background:#fff;border-radius:8px;width:min(340px,76vw);justify-self:center}
#qr-name{overflow-wrap:anywhere}

@media(max-width:1080px){
  .tricks{grid-template-columns:repeat(2,minmax(0,1fr))}
  .grid4{grid-template-columns:repeat(2,minmax(0,1fr))}
  .main{padding-inline:24px}
}
@media(max-width:820px){
  .app{grid-template-columns:minmax(0,1fr)}
  .side{position:static;height:auto;padding:12px 16px;gap:12px;border-inline-end:0;border-bottom:1px solid var(--line-soft)}
  .nav{grid-template-columns:repeat(5,minmax(0,1fr));margin-inline:-6px}
  .nav button{justify-content:center;padding:7px 4px}
  .side-foot{margin:0;display:flex;flex-wrap:wrap}
  #shortcut,.credit{display:none}
  .main{padding:18px 16px 56px}
  h1{font-size:1.45rem}
  .cols,.site,.opts{grid-template-columns:minmax(0,1fr)}
  .prose.split{columns:1}
  .hops{grid-row:auto}
  .monitor{grid-template-columns:minmax(0,1fr) auto}
  .monitor>div{grid-column:1/-1}
}
@media(max-width:560px){
  .nav button{flex-direction:column;gap:3px;font-size:.82rem;line-height:1.4;position:relative}
  .nav-flag{position:absolute;top:6px;inset-inline-end:6px}
  .verdict{gap:16px}
  .score strong{font-size:2.7rem}
  .stage{padding:14px 10px 10px}
  .stations.bottom{height:5rem}
  .bottom strong{font-size:1rem}
  #cable-svg{height:210px}
  .tricks,.grid4{grid-template-columns:minmax(0,1fr)}
  .wide{grid-column:auto}
  .advice>div{grid-template-columns:minmax(0,1fr) auto}
  .advice dt{grid-column:1/-1}
  .ask{flex-direction:column}
  .events li{grid-template-columns:minmax(0,1fr)}
}
@media(prefers-reduced-motion:reduce){
  *,*::before,*::after{animation:none!important;transition:none!important}
  .reveal .strand.intl{stroke-dashoffset:0}
  .pulse{display:none}
}
`
