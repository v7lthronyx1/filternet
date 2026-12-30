package studio

import (
	"bytes"
	"html/template"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
)

type studioPageData struct {
	FontCSS     template.CSS
	LogoSVG     template.HTML
	FaviconURI  template.URL
	Token       string
	InitialLang string
	InitialDir  string
	Version     string
	Brand       string
	Author      string
	RepoURL     string
}

func renderStudioHTML(token, lang string) ([]byte, error) {
	if lang != "en" && lang != "fa" {
		lang = "fa"
	}
	dir := "rtl"
	if lang == "en" {
		dir = "ltr"
	}
	tpl, err := template.New("studio").Parse(studioHTMLTemplate)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	err = tpl.Execute(&buf, studioPageData{
		FontCSS:     filternet.EmbeddedFontCSS(),
		LogoSVG:     filternet.BrandLogoHTML(),
		FaviconURI:  filternet.BrandLogoDataURI(),
		Token:       token,
		InitialLang: lang,
		InitialDir:  dir,
		Version:     filternet.Version,
		Brand:       filternet.Brand,
		Author:      filternet.Author,
		RepoURL:     filternet.RepoURL,
	})
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

const studioHTMLTemplate = `<!DOCTYPE html>
<html lang="{{.InitialLang}}" dir="{{.InitialDir}}" data-theme="dark">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>FilterNet Studio v{{.Version}} — {{.Brand}}</title>
<link rel="icon" type="image/svg+xml" href="{{.FaviconURI}}">
<style>
{{.FontCSS}}
:root{
  --font-sans:"FNVazir",system-ui,-apple-system,"Segoe UI",sans-serif;
  --font-mono:"FNMono",ui-monospace,"SFMono-Regular",Menlo,monospace;
  --bg:#040814;
  --bg-grad:radial-gradient(circle at 50% 0%,#0E1B38 0%,#040814 58%,#03060E 100%);
  --mesh-line:rgba(148,163,184,0.065);
  --orb-1:radial-gradient(circle,rgba(34,211,238,0.52) 0%,rgba(14,165,233,0.22) 42%,transparent 72%);
  --orb-2:radial-gradient(circle,rgba(168,85,247,0.50) 0%,rgba(99,102,241,0.22) 46%,transparent 72%);
  --orb-3:radial-gradient(circle,rgba(79,70,229,0.44) 0%,rgba(56,189,248,0.18) 48%,transparent 74%);
  --orb-4:radial-gradient(circle,rgba(16,185,129,0.34) 0%,rgba(34,211,238,0.12) 46%,transparent 72%);
  --orb-opacity:0.92;
  --glass-bg:linear-gradient(145deg,rgba(20,33,64,0.50) 0%,rgba(9,16,34,0.36) 100%);
  --glass-sidebar:linear-gradient(165deg,rgba(18,30,58,0.56) 0%,rgba(7,13,29,0.42) 100%);
  --glass-blur:blur(26px) saturate(185%);
  --surface:rgba(16,28,54,0.46);
  --surface-solid:rgba(10,18,36,0.92);
  --surface-2:rgba(28,44,78,0.44);
  --surface-3:rgba(6,12,26,0.46);
  --sidebar-bg:rgba(10,18,36,0.48);
  --glass-disc:rgba(8,16,34,0.46);
  --border:rgba(255,255,255,0.13);
  --border-strong:rgba(255,255,255,0.24);
  --spec:rgba(255,255,255,0.22);
  --spec-soft:rgba(255,255,255,0.06);
  --text:#F8FAFC;
  --text-soft:#D6E0F0;
  --muted:#95A7C4;
  --cyan:#22D3EE;
  --sky:#38BDF8;
  --indigo:#818CF8;
  --violet:#C084FC;
  --emerald:#10B981;
  --emerald-fg:#34D399;
  --amber:#F59E0B;
  --amber-fg:#FBBF24;
  --rose:#F43F5E;
  --rose-fg:#FB7185;
  --chip-bg:rgba(255,255,255,0.08);
  --chip-bd:rgba(255,255,255,0.14);
  --diff-add-bg:rgba(16,185,129,0.16);
  --diff-del-bg:rgba(244,63,94,0.17);
  --ring-track:rgba(255,255,255,0.12);
  --shadow:0 22px 48px -18px rgba(0,0,0,0.72),0 4px 16px -6px rgba(0,0,0,0.42);
  --shadow-sm:0 10px 26px -12px rgba(0,0,0,0.52);
  --scroll:rgba(148,163,184,0.30);
}
[data-theme="light"]{
  --bg:#E3ECF9;
  --bg-grad:linear-gradient(135deg,#EDF4FF 0%,#DFEAFA 52%,#E9E7FD 100%);
  --mesh-line:rgba(30,64,175,0.055);
  --orb-1:radial-gradient(circle,rgba(56,189,248,0.58) 0%,rgba(14,165,233,0.22) 44%,transparent 72%);
  --orb-2:radial-gradient(circle,rgba(192,132,252,0.52) 0%,rgba(129,140,248,0.24) 48%,transparent 72%);
  --orb-3:radial-gradient(circle,rgba(99,102,241,0.38) 0%,rgba(56,189,248,0.18) 50%,transparent 74%);
  --orb-4:radial-gradient(circle,rgba(52,211,153,0.42) 0%,rgba(34,211,238,0.18) 48%,transparent 72%);
  --orb-opacity:0.86;
  --glass-bg:linear-gradient(145deg,rgba(255,255,255,0.62) 0%,rgba(241,247,255,0.42) 100%);
  --glass-sidebar:linear-gradient(165deg,rgba(255,255,255,0.68) 0%,rgba(238,245,255,0.48) 100%);
  --glass-blur:blur(26px) saturate(190%);
  --surface:rgba(255,255,255,0.56);
  --surface-solid:rgba(255,255,255,0.94);
  --surface-2:rgba(255,255,255,0.68);
  --surface-3:rgba(255,255,255,0.54);
  --sidebar-bg:rgba(255,255,255,0.60);
  --glass-disc:rgba(255,255,255,0.58);
  --border:rgba(255,255,255,0.78);
  --border-strong:rgba(100,116,139,0.34);
  --spec:rgba(255,255,255,0.96);
  --spec-soft:rgba(255,255,255,0.52);
  --text:#091124;
  --text-soft:#1E293B;
  --muted:#475569;
  --cyan:#0284C7;
  --sky:#0EA5E9;
  --indigo:#4F46E5;
  --violet:#7C3AED;
  --emerald:#059669;
  --emerald-fg:#047857;
  --amber:#D97706;
  --amber-fg:#B45309;
  --rose:#E11D48;
  --rose-fg:#BE123C;
  --chip-bg:rgba(15,23,42,0.065);
  --chip-bd:rgba(15,23,42,0.12);
  --diff-add-bg:rgba(16,185,129,0.14);
  --diff-del-bg:rgba(244,63,94,0.12);
  --ring-track:rgba(15,23,42,0.10);
  --shadow:0 18px 40px -16px rgba(30,58,138,0.16),0 4px 12px -4px rgba(15,23,42,0.06);
  --shadow-sm:0 8px 20px -10px rgba(30,58,138,0.14);
  --scroll:rgba(100,116,139,0.38);
}
*{box-sizing:border-box}
html,body{margin:0;padding:0;min-height:100%;font-family:var(--font-sans);background:var(--bg);color:var(--text);font-size:13.2px;line-height:1.58;-webkit-font-smoothing:antialiased;text-rendering:optimizeLegibility;overflow-x:hidden}
body{background-image:var(--bg-grad);background-attachment:fixed}
[dir="rtl"] body{line-height:1.68}
.aurora-stage{position:fixed;inset:0;z-index:0;pointer-events:none;overflow:hidden}
.aurora-mesh{
  position:absolute;inset:0;
  background-image:
    linear-gradient(to right,var(--mesh-line) 1px,transparent 1px),
    linear-gradient(to bottom,var(--mesh-line) 1px,transparent 1px);
  background-size:38px 38px;
  -webkit-mask-image:radial-gradient(ellipse 80% 70% at 50% 35%,#000 18%,transparent 85%);
  mask-image:radial-gradient(ellipse 80% 70% at 50% 35%,#000 18%,transparent 85%);
}
.orb{position:absolute;border-radius:50%;filter:blur(74px);opacity:var(--orb-opacity);will-change:transform}
.orb-1{width:580px;height:580px;top:-180px;right:-110px;background:var(--orb-1);animation:driftA 22s ease-in-out infinite alternate}
.orb-2{width:620px;height:620px;bottom:-220px;left:-140px;background:var(--orb-2);animation:driftB 26s ease-in-out infinite alternate}
.orb-3{width:460px;height:460px;top:24%;left:26%;background:var(--orb-3);animation:driftC 24s ease-in-out infinite alternate}
.orb-4{width:420px;height:420px;bottom:6%;right:14%;background:var(--orb-4);animation:driftA 28s ease-in-out infinite alternate-reverse}
@keyframes driftA{0%{transform:translate3d(0,0,0) scale(1)}100%{transform:translate3d(-34px,28px,0) scale(1.06)}}
@keyframes driftB{0%{transform:translate3d(0,0,0) scale(1)}100%{transform:translate3d(38px,-24px,0) scale(1.05)}}
@keyframes driftC{0%{transform:translate3d(0,0,0) scale(0.96)}100%{transform:translate3d(-26px,-32px,0) scale(1.08)}}
::-webkit-scrollbar{width:7px;height:7px}
::-webkit-scrollbar-track{background:transparent}
::-webkit-scrollbar-thumb{background:var(--scroll);border-radius:999px}
::-webkit-scrollbar-thumb:hover{background:var(--cyan)}
.mono,.ltr{font-family:var(--font-mono);direction:ltr;unicode-bidi:isolate;font-variant-numeric:tabular-nums}
.ltr-in{direction:ltr;text-align:left;font-family:var(--font-mono)!important}
.bidi-chip{
  display:inline;direction:ltr;unicode-bidi:isolate;font-family:var(--font-mono);font-size:0.86em;
  padding:1px 5px;margin:0 1px;border-radius:6px;background:var(--chip-bg);border:1px solid var(--chip-bd);
  font-variant-numeric:tabular-nums;word-break:break-word;
}
.app{position:relative;z-index:1;display:grid;grid-template-columns:292px minmax(0,1fr);min-height:100vh;gap:4px}
.sidebar{
  background:var(--glass-sidebar);backdrop-filter:var(--glass-blur);-webkit-backdrop-filter:var(--glass-blur);
  border:1px solid var(--border);border-radius:22px;display:flex;flex-direction:column;
  margin:14px;margin-inline-end:0;padding:20px 16px 16px;gap:15px;position:sticky;top:14px;
  height:calc(100vh - 28px);overflow-y:auto;z-index:20;
  box-shadow:var(--shadow),inset 0 1px 1px var(--spec),inset 0 -1px 0 var(--spec-soft);
}
.brand{display:flex;align-items:center;gap:12px;padding-bottom:14px;border-bottom:1px solid var(--border)}
.brand-mark{
  width:46px;height:46px;border-radius:14px;flex:none;display:grid;place-items:center;
  filter:drop-shadow(0 8px 18px rgba(34,211,238,0.34));transition:transform .2s ease;
}
.brand-mark:hover{transform:scale(1.04)}
.brand-mark svg{width:100%;height:100%;display:block}
.brand-info{min-width:0;flex:1}
.brand-name-row{display:flex;align-items:center;justify-content:space-between;gap:6px}
.brand-title{font-weight:900;font-size:15.5px;letter-spacing:-0.25px;color:var(--text);white-space:nowrap}
.brand-ver{
  font-family:var(--font-mono);font-size:10px;font-weight:700;padding:2px 7px;border-radius:999px;
  background:rgba(34,211,238,0.16);color:var(--cyan);border:1px solid rgba(34,211,238,0.42);direction:ltr;
  backdrop-filter:blur(8px);
}
.brand-state{display:flex;align-items:center;gap:6px;font-family:var(--font-mono);font-size:10.2px;color:var(--muted);margin-top:3px;direction:ltr;justify-content:flex-start}
[dir="rtl"] .brand-state{justify-content:flex-end}
.live-dot{width:7px;height:7px;border-radius:50%;background:var(--emerald);box-shadow:0 0 0 3px rgba(16,185,129,0.22),0 0 10px var(--emerald)}
.live-dot.busy{background:var(--amber);box-shadow:0 0 0 3px rgba(245,158,11,0.28);animation:pulse 1.2s infinite}
@keyframes pulse{0%,100%{opacity:1}50%{opacity:.4}}
.nav{display:flex;flex-direction:column;gap:7px}
.nav-btn{
  position:relative;display:flex;align-items:center;gap:11px;width:100%;border:1px solid transparent;
  background:transparent;color:var(--muted);padding:10px 11px;border-radius:14px;cursor:pointer;
  font-family:inherit;text-align:start;transition:all .18s ease;
}
.nav-btn:hover{background:var(--surface-2);color:var(--text);border-color:var(--border);box-shadow:inset 0 1px 0 var(--spec-soft)}
.nav-btn.active{
  background:linear-gradient(135deg,rgba(34,211,238,0.20),rgba(129,140,248,0.14));
  border-color:rgba(34,211,238,0.48);color:var(--text);
  box-shadow:inset 0 1px 1px var(--spec),0 10px 22px -12px rgba(34,211,238,0.52);
  backdrop-filter:blur(12px);
}
.nav-btn.active::before{
  content:"";position:absolute;inset-inline-start:-1px;top:10px;bottom:10px;width:3.5px;
  border-radius:999px;background:linear-gradient(180deg,var(--cyan),var(--violet));
  box-shadow:0 0 10px rgba(34,211,238,0.65);
}
.nav-ico{
  width:34px;height:34px;border-radius:11px;flex:none;display:grid;place-items:center;
  background:var(--surface-3);border:1px solid var(--border);color:var(--muted);transition:all .18s ease;
  box-shadow:inset 0 1px 0 var(--spec-soft);
}
.nav-btn.active .nav-ico{color:var(--cyan);border-color:rgba(34,211,238,0.48);background:rgba(34,211,238,0.14)}
.nav-txt{min-width:0;flex:1}
.nav-title{display:block;font-size:12.8px;font-weight:800;line-height:1.3}
.nav-sub{display:block;font-size:10.3px;color:var(--muted);line-height:1.3;margin-top:1px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.side-summary{
  background:var(--surface-3);border:1px solid var(--border);border-radius:15px;padding:12px 13px;
  box-shadow:inset 0 1px 1px var(--spec-soft);display:flex;flex-direction:column;gap:7px;
  backdrop-filter:blur(12px);
}
.ss-head{display:flex;align-items:center;justify-content:space-between;font-size:10.4px;font-weight:800;color:var(--muted)}
.ss-row{display:flex;align-items:center;justify-content:space-between;gap:8px;font-size:11px}
.ss-val{font-family:var(--font-mono);font-size:10.8px;font-weight:700;color:var(--text);direction:ltr;unicode-bidi:isolate;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;max-width:140px}
.side-controls{margin-top:auto;display:flex;flex-direction:column;gap:9px;border-top:1px solid var(--border);padding-top:12px}
.seg{display:grid;grid-template-columns:1fr 1fr;gap:5px;background:var(--surface-3);border:1px solid var(--border);border-radius:12px;padding:4px;box-shadow:inset 0 1px 0 var(--spec-soft)}
.seg .btn{border:none;background:transparent;padding:6px 8px;border-radius:8px;font-size:11.6px;display:inline-flex;align-items:center;justify-content:center;gap:5px;box-shadow:none}
.seg .btn:hover{background:var(--surface-2);color:var(--text)}
.side-meta{font-size:10.8px;color:var(--muted);line-height:1.5;display:flex;align-items:center;justify-content:space-between;gap:6px;flex-wrap:wrap}
.side-meta a{color:var(--cyan);text-decoration:none;font-weight:700}
.main{padding:20px 24px 40px;min-width:0;max-width:1320px;width:100%;margin:0 auto}
.view{display:none;animation:fadeUp .24s ease}
.view.active{display:block}
@keyframes fadeUp{from{opacity:0;transform:translateY(6px)}to{opacity:1;transform:translateY(0)}}
.page-head{display:flex;justify-content:space-between;align-items:flex-end;gap:14px;flex-wrap:wrap;margin-bottom:16px}
.eyebrow{display:inline-flex;align-items:center;gap:6px;font-family:var(--font-mono);font-size:10.2px;font-weight:700;letter-spacing:.7px;color:var(--cyan);text-transform:uppercase;margin-bottom:4px;direction:ltr}
.page-head h1{margin:0;font-size:23px;font-weight:900;line-height:1.28;letter-spacing:-0.3px}
.page-sub{margin:4px 0 0;color:var(--muted);font-size:12.4px}
.row-gap{display:flex;gap:8px;flex-wrap:wrap;align-items:center}
.card{
  position:relative;background:var(--glass-bg);backdrop-filter:var(--glass-blur);-webkit-backdrop-filter:var(--glass-blur);
  border:1px solid var(--border);border-radius:20px;padding:17px 19px;
  box-shadow:var(--shadow),inset 0 1px 1px var(--spec),inset 0 -1px 0 var(--spec-soft);
  margin-bottom:14px;min-width:0;overflow:hidden;
}
.card::after,.ring-box::after{
  content:"";position:absolute;inset:0;pointer-events:none;border-radius:inherit;
  background:linear-gradient(135deg,rgba(255,255,255,0.09) 0%,rgba(255,255,255,0.015) 36%,transparent 60%);
}
[data-theme="light"] .card::after,[data-theme="light"] .ring-box::after{
  background:linear-gradient(135deg,rgba(255,255,255,0.46) 0%,rgba(255,255,255,0.08) 38%,transparent 64%);
}
.card>*,.ring-box>*{position:relative;z-index:1}
.hero-watermark{
  position:absolute!important;inset-inline-end:-18px;top:-18px;width:142px;height:142px;
  opacity:0.08;pointer-events:none;z-index:0!important;filter:saturate(1.2);transform:rotate(-8deg);
}
[data-theme="light"] .hero-watermark{opacity:0.075}
.hero-watermark svg{width:100%;height:100%;display:block}
.card-hi::before{
  content:"";position:absolute;inset-inline:0;top:0;height:3px;z-index:2;
  background:linear-gradient(90deg,var(--cyan),var(--sky),var(--indigo),var(--violet));
}
.card-danger::before{
  content:"";position:absolute;inset-inline:0;top:0;height:3px;z-index:2;
  background:linear-gradient(90deg,var(--rose),var(--amber));
}
.card-warn::before{
  content:"";position:absolute;inset-inline:0;top:0;height:3px;z-index:2;
  background:linear-gradient(90deg,var(--amber),var(--cyan));
}
.card-ok::before{
  content:"";position:absolute;inset-inline:0;top:0;height:3px;z-index:2;
  background:linear-gradient(90deg,var(--emerald),var(--cyan));
}
.card-title{font-weight:800;font-size:13.4px;margin:0 0 11px;display:flex;align-items:center;justify-content:space-between;gap:10px;flex-wrap:wrap}
.title-grp{display:inline-flex;align-items:center;gap:8px;min-width:0}
.title-ico{width:26px;height:26px;border-radius:8px;display:grid;place-items:center;background:rgba(34,211,238,0.14);color:var(--cyan);border:1px solid rgba(34,211,238,0.34);flex:none;box-shadow:inset 0 1px 0 var(--spec-soft)}
.grid-2{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:13px}
.grid-3{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:12px}
.grid-4{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:11px}
.grid-hero{display:grid;grid-template-columns:228px minmax(0,1fr);gap:14px;align-items:stretch;margin-bottom:14px}
.field{display:flex;flex-direction:column;gap:5px;min-width:0}
.field label{font-size:11.1px;font-weight:700;color:var(--muted)}
input[type="text"],input[type="password"],input[type="number"],select,textarea{
  width:100%;background:var(--surface-3);color:var(--text);border:1px solid var(--border);
  border-radius:12px;padding:9px 11px;font-family:inherit;font-size:12.4px;outline:none;transition:all .16s ease;
  backdrop-filter:blur(10px);box-shadow:inset 0 1px 2px rgba(0,0,0,0.09);
}
textarea{font-family:var(--font-mono);direction:ltr;text-align:left;min-height:126px;resize:vertical;line-height:1.52;font-size:11.6px}
input:focus,select:focus,textarea:focus{border-color:var(--cyan);box-shadow:0 0 0 3px rgba(34,211,238,0.20)}
.check{
  display:inline-flex;align-items:center;gap:8px;font-size:11.9px;font-weight:600;color:var(--text-soft);
  cursor:pointer;user-select:none;padding:4px 7px;border-radius:10px;transition:background .15s;
}
.check:hover{background:var(--surface-2);color:var(--text)}
.check input[type="checkbox"]{
  appearance:none;-webkit-appearance:none;width:34px;height:19px;border-radius:999px;margin:0;flex:none;
  background:var(--surface-3);border:1px solid var(--border-strong);position:relative;cursor:pointer;transition:all .18s ease;
  box-shadow:inset 0 1px 2px rgba(0,0,0,0.18);
}
.check input[type="checkbox"]::after{
  content:"";position:absolute;top:2px;left:2px;width:13px;height:13px;border-radius:50%;
  background:var(--muted);transition:all .18s ease;
}
.check input[type="checkbox"]:checked{
  background:linear-gradient(135deg,var(--cyan),var(--indigo));border-color:transparent;
  box-shadow:0 0 10px rgba(34,211,238,0.42);
}
.check input[type="checkbox"]:checked::after{
  transform:translateX(15px);background:#FFFFFF;box-shadow:0 1px 3px rgba(0,0,0,0.35);
}
.btn{
  border:1px solid var(--border-strong);background:var(--surface-2);color:var(--text);
  border-radius:11px;padding:8px 13px;font-family:inherit;font-size:12.1px;font-weight:700;cursor:pointer;
  transition:all .16s ease;white-space:nowrap;display:inline-flex;align-items:center;justify-content:center;gap:6px;
  backdrop-filter:blur(12px);box-shadow:inset 0 1px 1px var(--spec-soft),0 6px 14px -10px rgba(0,0,0,0.35);
}
.btn:hover{border-color:var(--cyan);color:var(--cyan);transform:translateY(-1px);box-shadow:0 10px 20px -10px rgba(34,211,238,0.36),inset 0 1px 1px var(--spec)}
.btn:active{transform:translateY(0)}
.btn:disabled{opacity:.5;cursor:not-allowed;transform:none}
.btn-primary{
  background:linear-gradient(135deg,var(--cyan),var(--sky) 52%,var(--indigo));color:#04101B;
  border-color:rgba(255,255,255,0.28);font-weight:800;
  box-shadow:0 10px 24px -8px rgba(34,211,238,0.58),inset 0 1px 1px rgba(255,255,255,0.62);
}
.btn-primary:hover{filter:brightness(1.08);color:#04101B;border-color:rgba(255,255,255,0.45)}
.btn-ok{background:rgba(16,185,129,0.18);border-color:rgba(16,185,129,0.48);color:var(--emerald-fg)}
.btn-danger{background:rgba(244,63,94,0.16);border-color:rgba(244,63,94,0.45);color:var(--rose-fg)}
.btn-danger:hover{border-color:var(--rose);color:var(--rose-fg);background:rgba(244,63,94,0.26)}
.btn-sm{padding:5.5px 10px;font-size:11.3px;border-radius:9px}
.progress-wrap{background:var(--surface-3);border:1px solid var(--border);border-radius:999px;height:10px;overflow:hidden;margin:12px 0 6px}
.progress-bar{
  height:100%;width:0%;border-radius:999px;transition:width .28s ease;
  background:linear-gradient(90deg,var(--cyan),var(--indigo),var(--emerald),var(--cyan));
  background-size:200% 100%;
}
.progress-bar.active{animation:shimmer 1.8s linear infinite}
@keyframes shimmer{0%{background-position:0 0}100%{background-position:200% 0}}
.status-bar{
  display:flex;align-items:center;justify-content:space-between;gap:10px;flex-wrap:wrap;
  background:var(--surface-3);border:1px solid var(--border);border-radius:11px;padding:6px 11px;
  backdrop-filter:blur(10px);
}
.status-line{font-family:var(--font-mono);font-size:11.1px;color:var(--text-soft);direction:ltr;text-align:left}
.ring-box{
  position:relative;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:8px;
  background:var(--glass-bg);backdrop-filter:var(--glass-blur);-webkit-backdrop-filter:var(--glass-blur);
  border:1px solid var(--border);border-radius:20px;padding:16px 14px;
  box-shadow:var(--shadow),inset 0 1px 1px var(--spec),inset 0 -1px 0 var(--spec-soft);overflow:hidden;
}
#score-arc{filter:drop-shadow(0 0 8px rgba(34,211,238,0.46))}
.ring-label{font-size:11px;font-weight:800;color:var(--muted);letter-spacing:.2px}
.badge{
  display:inline-flex;align-items:center;gap:4px;padding:2.5px 9px;border-radius:999px;
  font-family:var(--font-mono);font-size:10.3px;font-weight:700;direction:ltr;unicode-bidi:isolate;
  border:1px solid var(--border);background:var(--surface-2);color:var(--text-soft);white-space:nowrap;
  backdrop-filter:blur(8px);
}
.b-ok{color:var(--emerald-fg);border-color:rgba(16,185,129,0.46);background:rgba(16,185,129,0.16)}
.b-warn{color:var(--amber-fg);border-color:rgba(245,158,11,0.46);background:rgba(245,158,11,0.16)}
.b-err{color:var(--rose-fg);border-color:rgba(244,63,94,0.46);background:rgba(244,63,94,0.16)}
.b-cyan{color:var(--cyan);border-color:rgba(34,211,238,0.46);background:rgba(34,211,238,0.14)}
.b-violet{color:var(--violet);border-color:rgba(168,85,247,0.46);background:rgba(168,85,247,0.15)}
.meta-strip{display:flex;flex-wrap:wrap;gap:6px;margin-bottom:9px}
.chips{display:flex;flex-wrap:wrap;gap:6px;margin-top:6px}
.tier-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:10px;margin-top:10px}
.tier-card{
  background:var(--surface-3);border:1px solid var(--border);border-radius:14px;padding:11px 12px;
  display:flex;flex-direction:column;gap:4px;min-width:0;backdrop-filter:blur(10px);
  box-shadow:inset 0 1px 0 var(--spec-soft);
}
.tier-top{display:flex;align-items:center;justify-content:space-between;gap:6px;font-size:11px;font-weight:800;color:var(--muted)}
.tier-main{font-family:var(--font-mono);font-size:15px;font-weight:800;direction:ltr;unicode-bidi:isolate;color:var(--text)}
.tier-sub{font-family:var(--font-mono);font-size:10.1px;color:var(--muted);direction:ltr;unicode-bidi:isolate;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.speed-bars{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px}
.spd-card{background:var(--surface-3);border:1px solid var(--border);border-radius:14px;padding:13px 14px;min-width:0;backdrop-filter:blur(10px);box-shadow:inset 0 1px 0 var(--spec-soft)}
.spd-top{display:flex;justify-content:space-between;align-items:baseline;gap:8px;margin-bottom:7px}
.spd-name{font-size:11.6px;font-weight:800;color:var(--text-soft)}
.spd-num{font-family:var(--font-mono);font-size:19px;font-weight:800;direction:ltr;unicode-bidi:isolate}
.spd-track{height:8px;background:var(--surface-2);border-radius:999px;overflow:hidden;border:1px solid var(--border)}
.spd-fill{height:100%;border-radius:999px;transition:width .35s ease}
.spd-meta{font-family:var(--font-mono);font-size:10.2px;color:var(--muted);margin-top:6px;direction:ltr;text-align:left;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.layer-item{
  background:var(--surface-3);border:1px solid var(--border);border-radius:13px;padding:10px 12px;
  display:flex;flex-direction:column;gap:7px;transition:border-color .15s,transform .15s;
  backdrop-filter:blur(10px);box-shadow:inset 0 1px 0 var(--spec-soft);
}
.layer-item:hover{border-color:var(--border-strong);transform:translateY(-1px)}
.layer-top{display:flex;justify-content:space-between;align-items:center;font-size:11.8px;font-weight:700;gap:6px}
.layer-track{height:7px;background:var(--surface-2);border-radius:999px;overflow:hidden}
.layer-fill{height:100%;border-radius:999px;transition:width .35s ease}
.dpi-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(224px,1fr));gap:9px}
.dpi-cell{
  position:relative;background:var(--surface-3);border:1px solid var(--border);border-radius:12px;
  padding:8.5px 10px 8.5px 13px;font-size:11px;direction:ltr;min-width:0;overflow:hidden;
  transition:transform .14s,border-color .15s;backdrop-filter:blur(10px);box-shadow:inset 0 1px 0 var(--spec-soft);
}
.dpi-cell:hover{transform:translateY(-1px);border-color:var(--border-strong)}
.dpi-cell::before{content:"";position:absolute;left:0;top:0;bottom:0;width:3.5px}
.dpi-cell.ok{border-color:rgba(16,185,129,0.42)}
.dpi-cell.ok::before{background:var(--emerald)}
.dpi-cell.rst{border-color:rgba(244,63,94,0.42)}
.dpi-cell.rst::before{background:var(--rose)}
.dpi-cell.drop{border-color:rgba(245,158,11,0.42)}
.dpi-cell.drop::before{background:var(--amber)}
.dpi-cell-top{display:flex;justify-content:space-between;align-items:center;gap:6px;font-family:var(--font-mono);font-weight:700;font-size:10.5px;min-width:0}
.dpi-cell-top>span:first-child{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.dpi-cell-top .badge{flex:none;padding:1px 6.5px;font-size:9.5px}
.dpi-cell-sub{font-family:var(--font-mono);font-size:9.9px;color:var(--muted);margin-top:4px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.filter-pills{display:flex;gap:5px;flex-wrap:wrap}
.fpill{
  border:1px solid var(--border);background:var(--surface-3);color:var(--muted);border-radius:999px;
  padding:3.5px 10.5px;font-family:var(--font-mono);font-size:10.4px;font-weight:700;cursor:pointer;transition:.15s;direction:ltr;
  backdrop-filter:blur(8px);
}
.fpill:hover{border-color:var(--cyan);color:var(--text)}
.fpill.active{background:rgba(34,211,238,0.18);border-color:var(--cyan);color:var(--cyan);box-shadow:0 0 12px -4px rgba(34,211,238,0.6)}
.panel-tiles{display:grid;grid-template-columns:repeat(auto-fill,minmax(138px,1fr));gap:9px;margin-bottom:13px}
.ptile{
  display:flex;flex-direction:column;align-items:flex-start;gap:3px;padding:10px 12px;border-radius:13px;
  background:var(--surface-3);border:1px solid var(--border);color:var(--text-soft);cursor:pointer;
  font-family:inherit;text-align:start;transition:all .16s ease;backdrop-filter:blur(10px);
  box-shadow:inset 0 1px 0 var(--spec-soft);
}
[dir="rtl"] .ptile{align-items:flex-end}
.ptile:hover{border-color:var(--border-strong);color:var(--text);transform:translateY(-1px)}
.ptile.active{
  border-color:var(--cyan);background:linear-gradient(135deg,rgba(34,211,238,0.20),rgba(129,140,248,0.14));
  color:var(--text);box-shadow:0 8px 20px -8px rgba(34,211,238,0.52),inset 0 1px 1px var(--spec);
}
.ptile-name{font-size:12px;font-weight:800;line-height:1.25}
.ptile-sub{font-family:var(--font-mono);font-size:9.8px;color:var(--muted);direction:ltr}
.tabs{display:inline-flex;gap:4px;flex-wrap:wrap;background:var(--surface-3);border:1px solid var(--border);border-radius:13px;padding:4px;margin-bottom:13px;backdrop-filter:blur(12px)}
.tab-btn{
  border:none;background:transparent;color:var(--muted);padding:6.5px 13px;border-radius:9px;
  cursor:pointer;font-family:inherit;font-size:11.8px;font-weight:700;transition:all .15s;
}
.tab-btn:hover{color:var(--text)}
.tab-btn.active{background:linear-gradient(135deg,rgba(34,211,238,0.22),rgba(129,140,248,0.16));color:var(--cyan);box-shadow:inset 0 0 0 1px rgba(34,211,238,0.44)}
.term-wrap{border:1px solid var(--border);border-radius:14px;overflow:hidden;background:var(--surface-3);backdrop-filter:blur(14px);box-shadow:inset 0 1px 0 var(--spec-soft)}
.term-bar{
  display:flex;align-items:center;justify-content:space-between;gap:10px;padding:8px 13px;
  background:var(--surface-2);border-bottom:1px solid var(--border);direction:ltr;
}
.term-dots{display:flex;gap:5px;align-items:center}
.term-dots i{width:9px;height:9px;border-radius:50%;display:block}
.term-title{font-family:var(--font-mono);font-size:10.6px;color:var(--muted);font-weight:700}
.code-box{
  padding:12px 13px;font-family:var(--font-mono);font-size:11.3px;line-height:1.58;direction:ltr;text-align:left;
  white-space:pre-wrap;word-break:break-word;max-height:330px;overflow:auto;color:var(--text);background:transparent;
}
.diff-line{display:block;padding:0 6px;margin:0 -6px;border-radius:4px}
.diff-add{color:var(--emerald-fg);background:var(--diff-add-bg)}
.diff-del{color:var(--rose-fg);background:var(--diff-del-bg)}
.diff-hdr{color:var(--cyan);font-weight:700;margin-top:3px}
.plan-list{margin:8px 0 0;padding-inline-start:18px;font-size:12px;color:var(--text-soft)}
.plan-list li{margin-bottom:4px}
.finding-list{margin:4px 0 0;padding-inline-start:18px;font-size:12px;color:var(--text-soft)}
.finding-list li{margin-bottom:5px}
.delta-grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:10px;margin-bottom:12px}
.delta-card{background:var(--surface-3);border:1px solid var(--border);border-radius:14px;padding:11px 13px;backdrop-filter:blur(10px);box-shadow:inset 0 1px 0 var(--spec-soft)}
.delta-lbl{font-size:10.8px;color:var(--muted);font-weight:700}
.delta-val{font-family:var(--font-mono);font-size:17px;font-weight:800;margin-top:3px;direction:ltr;unicode-bidi:isolate}
.tbl{width:100%;border-collapse:collapse;font-size:11.6px}
.tbl th,.tbl td{padding:8px 9px;border-bottom:1px solid var(--border);text-align:start;vertical-align:middle}
.tbl th{color:var(--muted);font-size:10.6px;font-weight:800;background:var(--surface-3)}
.tbl tbody tr:hover{background:var(--surface-2)}
.tbl tbody tr:last-child td{border-bottom:none}
.toast{
  position:fixed;bottom:20px;inset-inline-end:20px;background:var(--surface-solid);
  backdrop-filter:var(--glass-blur);-webkit-backdrop-filter:var(--glass-blur);
  border:1px solid var(--cyan);color:var(--text);padding:10px 16px;border-radius:13px;
  box-shadow:var(--shadow),0 0 0 3px rgba(34,211,238,0.16);font-size:12px;font-weight:700;
  opacity:0;transform:translateY(8px);pointer-events:none;transition:all .2s ease;z-index:99;max-width:360px;
}
.toast.show{opacity:1;transform:translateY(0)}
.hidden{display:none!important}
@media(max-width:1020px){
  .app{grid-template-columns:1fr;gap:0}
  .sidebar{position:static;height:auto;margin:12px 14px 0;gap:12px;border-radius:20px}
  .nav{flex-direction:row;flex-wrap:wrap}
  .nav-btn{width:auto;flex:1 1 160px}
  .nav-btn.active::before{inset-inline-start:12px;inset-inline-end:12px;top:-1px;bottom:auto;width:auto;height:3px}
  .side-summary{display:none}
  .grid-hero{grid-template-columns:1fr}
  .grid-4,.delta-grid{grid-template-columns:repeat(2,minmax(0,1fr))}
  .grid-3,.tier-grid{grid-template-columns:repeat(3,minmax(0,1fr))}
}
@media(max-width:680px){
  .grid-2,.grid-3,.grid-4,.tier-grid,.speed-bars,.delta-grid{grid-template-columns:1fr}
  .main{padding:14px}
}
</style>
</head>
<body>
<div class="aurora-stage" aria-hidden="true">
  <span class="orb orb-1"></span>
  <span class="orb orb-2"></span>
  <span class="orb orb-3"></span>
  <span class="orb orb-4"></span>
  <div class="aurora-mesh"></div>
</div>
<div class="app">
  <aside class="sidebar">
    <div class="brand">
      <div class="brand-mark" aria-hidden="true">{{.LogoSVG}}</div>
      <div class="brand-info">
        <div class="brand-name-row">
          <div class="brand-title">FilterNet Studio</div>
          <span class="brand-ver">v{{.Version}}</span>
        </div>
        <div class="brand-state"><span class="live-dot" id="live-dot"></span><span id="live-dot-lbl">READY</span></div>
      </div>
    </div>

    <nav class="nav">
      <button class="nav-btn active" data-view="scanner">
        <span class="nav-ico"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12h4l3-7 4 14 3-7h4"/></svg></span>
        <span class="nav-txt"><span class="nav-title" data-i18n="nav_scanner">اسکن و داشبورد</span><span class="nav-sub" data-i18n="nav_scanner_sub">تشخیص زنده + ۲۴ پروب DPI</span></span>
      </button>
      <button class="nav-btn" data-view="panel">
        <span class="nav-ico"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="6" rx="2"/><rect x="3" y="14" width="18" height="6" rx="2"/><line x1="7" y1="7" x2="7.01" y2="7"/><line x1="7" y1="17" x2="7.01" y2="17"/></svg></span>
        <span class="nav-txt"><span class="nav-title" data-i18n="nav_panel">پنل و سرور خودکار</span><span class="nav-sub" data-i18n="nav_panel_sub">سنایی، مرزبان، هیدیفای، SSH</span></span>
      </button>
      <button class="nav-btn" data-view="optimizer">
        <span class="nav-ico"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg></span>
        <span class="nav-txt"><span class="nav-title" data-i18n="nav_optimizer">بهینه‌ساز لینک</span><span class="nav-sub" data-i18n="nav_optimizer_sub">سابسکریپشن و کانفیگ کلاینت</span></span>
      </button>
      <button class="nav-btn" data-view="diff">
        <span class="nav-ico"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="18" cy="18" r="3"/><circle cx="6" cy="6" r="3"/><path d="M13 6h3a2 2 0 0 1 2 2v7"/><line x1="6" y1="9" x2="6" y2="21"/></svg></span>
        <span class="nav-txt"><span class="nav-title" data-i18n="nav_diff">مقایسه گزارش‌ها</span><span class="nav-sub" data-i18n="nav_diff_sub">روند تغییر ممیزی‌ها</span></span>
      </button>
    </nav>

    <div class="side-summary">
      <div class="ss-head"><span data-i18n="ss_title">پروفایل فعال</span><span class="badge b-cyan" id="ss-score">--/100</span></div>
      <div class="ss-row"><span style="color:var(--muted)">ID</span><span class="ss-val" id="ss-id">--</span></div>
      <div class="ss-row"><span style="color:var(--muted)">SNI</span><span class="ss-val" id="ss-sni">--</span></div>
      <div class="ss-row"><span style="color:var(--muted)">Frag</span><span class="ss-val" id="ss-frag">--</span></div>
    </div>

    <div class="side-controls">
      <div class="seg">
        <button class="btn" id="lang-btn">English</button>
        <button class="btn" id="theme-btn">Light</button>
      </div>
      <button class="btn btn-sm" id="shortcut-btn">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="3" width="20" height="14" rx="2"/><line x1="8" y1="21" x2="16" y2="21"/><line x1="12" y1="17" x2="12" y2="21"/></svg>
        <span data-i18n="btn_shortcut">ساخت میانبر دسکتاپ</span>
      </button>
      <div class="side-meta">
        <span id="sys-meta" class="mono">Pure Go Studio</span>
        <span>{{.Author}} · <a href="{{.RepoURL}}" target="_blank" rel="noopener">{{.Brand}}</a></span>
      </div>
    </div>
  </aside>

  <main class="main">
    <section id="view-scanner" class="view active">
      <div class="page-head">
        <div>
          <span class="eyebrow">REAL-TIME FORENSICS · ZERO CDN</span>
          <h1 data-i18n="scan_title">اسکنر زنده و داشبورد جرم‌شناسی</h1>
          <p class="page-sub" data-i18n="scan_sub">تحلیل مستقیم وضعیت اینترنت، ۲۴ پروب DPI، استخر Reality SNI و تولید خودکار پلن بهینه‌سازی سرور و کانفیگ</p>
        </div>
        <div class="row-gap">
          <button class="btn btn-sm" id="btn-copy-summary" data-i18n="btn_copy_summary">کپی خلاصه</button>
          <button class="btn btn-sm" id="btn-open-html" data-i18n="btn_open_html">باز کردن گزارش HTML</button>
          <button class="btn btn-sm" id="btn-dl-html" data-i18n="btn_dl_html">دانلود HTML</button>
          <button class="btn btn-sm btn-ok" id="btn-send-panel" data-i18n="btn_send_panel">ارسال به تنظیم پنل ←</button>
        </div>
      </div>

      <div class="card card-hi">
        <div class="grid-4" style="margin-bottom:11px">
          <div class="field">
            <label data-i18n="lbl_region">پروفایل منطقه</label>
            <select id="scan-region">
              <option value="ir">ir — Iran</option>
              <option value="global">global — Global</option>
              <option value="cn">cn — China</option>
              <option value="ru">ru — Russia</option>
              <option value="tr">tr — Turkey</option>
              <option value="af">af — Afghanistan</option>
              <option value="id">id — Indonesia</option>
              <option value="br">br — Brazil</option>
            </select>
          </div>
          <div class="field">
            <label data-i18n="lbl_iface">کارت شبکه / IP مبدا</label>
            <select id="scan-iface"><option value="">default</option></select>
          </div>
          <div class="field">
            <label data-i18n="lbl_operator">برچسب اپراتور (اختیاری)</label>
            <input type="text" id="scan-operator" placeholder="MCI / Irancell / Fiber">
          </div>
          <div class="field">
            <label data-i18n="lbl_preset">بارگذاری پریست اپراتور</label>
            <select id="preset-select"><option value="">--</option></select>
          </div>
        </div>
        <div class="row-gap" style="justify-content:space-between">
          <div class="row-gap">
            <label class="check"><input type="checkbox" id="scan-quick"> <span data-i18n="lbl_quick">اسکن سریع</span></label>
            <label class="check"><input type="checkbox" id="scan-nospeed"> <span data-i18n="lbl_nospeed">بدون تست سرعت</span></label>
            <label class="check"><input type="checkbox" id="scan-redact" checked> <span data-i18n="lbl_redact">مخفی‌سازی IP</span></label>
            <label class="btn btn-sm" style="cursor:pointer">
              <span data-i18n="btn_import_json">وارد کردن JSON</span>
              <input type="file" id="import-json-file" accept=".json" class="hidden">
            </label>
          </div>
          <div class="row-gap">
            <button class="btn btn-primary" id="btn-start-scan">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor"><polygon points="6,4 20,12 6,20"/></svg>
              <span data-i18n="btn_start_scan">شروع اسکن زنده</span>
            </button>
            <button class="btn btn-danger hidden" id="btn-stop-scan" data-i18n="btn_stop_scan">توقف</button>
          </div>
        </div>
        <div class="progress-wrap"><div class="progress-bar" id="scan-bar"></div></div>
        <div class="status-bar">
          <div class="status-line" id="scan-status">Ready — idle</div>
          <span class="badge b-cyan" id="scan-pct">0%</span>
        </div>
      </div>

      <div id="scan-results">
        <div class="grid-hero">
          <div class="ring-box" id="score-card">
            <span class="ring-label" data-i18n="lbl_health_score">امتیاز سلامت مسیر</span>
            <svg width="132" height="132" viewBox="0 0 120 120" style="direction:ltr">
              <defs>
                <linearGradient id="scoreGrad" x1="0%" y1="0%" x2="100%" y2="100%">
                  <stop id="grad-a" offset="0%" stop-color="#22D3EE"/>
                  <stop id="grad-b" offset="100%" stop-color="#818CF8"/>
                </linearGradient>
              </defs>
              <circle cx="60" cy="60" r="46" stroke="var(--ring-track)" stroke-width="10.5" fill="none"></circle>
              <circle cx="60" cy="60" r="37.5" fill="var(--glass-disc)" stroke="var(--border)" stroke-width="1"></circle>
              <circle id="score-arc" cx="60" cy="60" r="46" stroke="url(#scoreGrad)" stroke-width="10.5" fill="none" stroke-linecap="round" stroke-dasharray="289" stroke-dashoffset="289" transform="rotate(-90 60 60)"></circle>
              <text id="score-num" x="60" y="60" text-anchor="middle" fill="var(--text)" font-family="FNMono,monospace" font-size="29" font-weight="700">--</text>
              <text x="60" y="79" text-anchor="middle" fill="var(--muted)" font-family="FNMono,monospace" font-size="10">/ 100</text>
            </svg>
            <span id="severity-badge" class="badge">NO DATA</span>
          </div>

          <div class="card" id="verdict-card" style="margin-bottom:0;display:flex;flex-direction:column;justify-content:space-between">
            <div class="hero-watermark" aria-hidden="true">{{.LogoSVG}}</div>
            <div>
              <div class="card-title" style="margin-bottom:8px">
                <span id="verdict-headline" style="font-size:15.2px;font-weight:900" data-i18n="no_report_yet">هنوز گزارشی بارگذاری نشده است — اسکن زنده را شروع کنید یا فایل JSON وارد کنید.</span>
                <span id="dpi-profile-badge" class="badge b-cyan">--</span>
              </div>
              <div class="meta-strip" id="report-meta-strip"></div>
              <div id="fp-chips" class="chips"></div>
            </div>
            <div class="tier-grid" id="tier-grid">
              <div class="tier-card"><div class="tier-top"><span data-i18n="tier1_lbl">لایه ۱ · مودم/آنتن</span><span class="badge" id="t1-badge">--</span></div><div class="tier-main" id="t1-val">--</div><div class="tier-sub" id="t1-sub">--</div></div>
              <div class="tier-card"><div class="tier-top"><span data-i18n="tier2_lbl">لایه ۲ · شبکه داخلی</span><span class="badge" id="t2-badge">--</span></div><div class="tier-main" id="t2-val">--</div><div class="tier-sub" id="t2-sub">--</div></div>
              <div class="tier-card"><div class="tier-top"><span data-i18n="tier3_lbl">لایه ۳ · بین‌الملل/DPI</span><span class="badge" id="t3-badge">--</span></div><div class="tier-main" id="t3-val">--</div><div class="tier-sub" id="t3-sub">--</div></div>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="card-title">
            <span class="title-grp"><span class="title-ico"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M13 2L3 14h9l-1 8 10-12h-9l1-8z"/></svg></span><span data-i18n="lbl_speed_cmp">مقایسه پهنای باند داخلی در برابر بین‌الملل</span></span>
            <span class="badge b-violet" id="m-rec-sni">--</span>
          </div>
          <div class="speed-bars">
            <div class="spd-card">
              <div class="spd-top"><span class="spd-name" data-i18n="lbl_dom_speed">سرعت داخل کشور</span><span class="spd-num" id="m-dom-spd" style="color:var(--cyan)">--</span></div>
              <div class="spd-track"><div class="spd-fill" id="dom-bar" style="width:0%;background:linear-gradient(90deg,var(--cyan),var(--emerald))"></div></div>
              <div class="spd-meta" id="m-dom-meta">--</div>
            </div>
            <div class="spd-card">
              <div class="spd-top"><span class="spd-name" data-i18n="lbl_intl_speed">سرعت بین‌الملل</span><span class="spd-num" id="m-intl-spd" style="color:var(--indigo)">--</span></div>
              <div class="spd-track"><div class="spd-fill" id="intl-bar" style="width:0%;background:linear-gradient(90deg,var(--indigo),var(--violet))"></div></div>
              <div class="spd-meta" id="m-intl-meta">--</div>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="card-title">
            <span class="title-grp"><span class="title-ico"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M12 2L2 7l10 5 10-5-10-5z"/><path d="M2 17l10 5 10-5"/><path d="M2 12l10 5 10-5"/></svg></span><span data-i18n="lbl_layers">امتیاز لایه‌های شش‌گانه سلامت</span></span>
          </div>
          <div class="grid-3" id="layer-grid"></div>
        </div>

        <div class="card">
          <div class="card-title">
            <span class="title-grp"><span class="title-ico"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg></span><span data-i18n="lbl_dpi_matrix">ماتریس زنده بایپس DPI (۲۴ پروب)</span></span>
            <div class="row-gap">
              <div class="filter-pills" id="dpi-filters">
                <button class="fpill active" data-dpif="all">ALL</button>
                <button class="fpill" data-dpif="ok">PASS</button>
                <button class="fpill" data-dpif="rst">RST</button>
                <button class="fpill" data-dpif="drop">DROP</button>
              </div>
              <span class="badge b-ok" id="working-ev-count">0</span>
            </div>
          </div>
          <div class="dpi-grid" id="dpi-grid"></div>
        </div>

        <div class="grid-2">
          <div class="card">
            <div class="card-title"><span data-i18n="lbl_sni_pool">استخر سلامت Reality SNI</span></div>
            <div id="sni-pool" class="chips" style="margin-bottom:10px"></div>
            <div style="border-top:1px solid var(--border);padding-top:9px;margin-top:6px">
              <div style="font-size:11px;font-weight:800;color:var(--muted);margin-bottom:4px" data-i18n="lbl_key_findings">یافته‌های کلیدی تشخیص</div>
              <ul class="finding-list" id="findings-list"></ul>
            </div>
          </div>
          <div class="card">
            <div class="card-title"><span data-i18n="lbl_history">تاریخچه اسکن‌های ذخیره‌شده</span></div>
            <div id="history-box" style="max-height:220px;overflow:auto"></div>
          </div>
        </div>
      </div>
    </section>

    <section id="view-panel" class="view">
      <div class="page-head">
        <div>
          <span class="eyebrow">AUTO-TUNE · BACKUP · ROLLBACK</span>
          <h1 data-i18n="panel_title">اعمال خودکار تنظیمات روی سرور و پنل‌ها</h1>
          <p class="page-sub" data-i18n="panel_sub">پشتیبانی از سنایی (3x-ui)، مرزبان، مرزنشین، پاسارگاد، هیدیفای پنل، فایل خام Xray/Sing-box و اسکریپت SSH با بکاپ و Rollback</p>
        </div>
      </div>

      <div class="card card-hi">
        <div class="card-title">
          <span class="title-grp"><span class="title-ico"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/></svg></span><span data-i18n="plan_title">پلن تنظیم خودکار (TunePlan) — قابل ویرایش پیش از اعمال</span></span>
          <span class="badge b-cyan" id="plan-source-badge">PRESET</span>
        </div>
        <div class="grid-4" style="margin-bottom:10px">
          <div class="field"><label>Reality SNI</label><input type="text" class="ltr-in" id="plan-sni"></div>
          <div class="field"><label>Fragment Length</label><input type="text" class="ltr-in" id="plan-frag-len"></div>
          <div class="field"><label>Fragment Interval</label><input type="text" class="ltr-in" id="plan-frag-int"></div>
          <div class="field"><label>Primary Bare-IP DoH</label><input type="text" class="ltr-in" id="plan-doh"></div>
        </div>
        <div class="row-gap" style="margin-bottom:8px">
          <label class="check"><input type="checkbox" id="plan-frag-en"> <span>TLS Fragment</span></label>
          <label class="check"><input type="checkbox" id="plan-mux-en"> <span>Loss-Resilient Mux</span></label>
          <label class="check"><input type="checkbox" id="plan-no-udp"> <span data-i18n="lbl_demote_udp">اولویت پایین برای UDP/QUIC</span></label>
          <label class="check"><input type="checkbox" id="plan-force-443"> <span data-i18n="lbl_force_443">ترجیح پورت 443</span></label>
          <label class="check"><input type="checkbox" id="plan-bbr" checked> <span>Linux BBR + TFO</span></label>
        </div>
        <ul class="plan-list" id="plan-actions"></ul>
      </div>

      <div class="tabs">
        <button class="tab-btn active" data-ptab="api" data-i18n="ptab_api">اتصال مستقیم API پنل</button>
        <button class="tab-btn" data-ptab="ssh" data-i18n="ptab_ssh">SSH و اسکریپت خودکار VPS</button>
      </div>

      <div id="ptab-api">
        <div class="card">
          <div class="panel-tiles" id="panel-tiles">
            <button type="button" class="ptile active" data-ptype="3x-ui"><span class="ptile-name">3x-ui / x-ui</span><span class="ptile-sub">Sanaei REST API</span></button>
            <button type="button" class="ptile" data-ptype="marzban"><span class="ptile-name">Marzban</span><span class="ptile-sub">OAuth2 Core API</span></button>
            <button type="button" class="ptile" data-ptype="marzneshin"><span class="ptile-name">Marzneshin</span><span class="ptile-sub">Backends API</span></button>
            <button type="button" class="ptile" data-ptype="pasarguard"><span class="ptile-name">PasarGuard</span><span class="ptile-sub">Core Config API</span></button>
            <button type="button" class="ptile" data-ptype="hiddify"><span class="ptile-name">Hiddify Panel</span><span class="ptile-sub">API-Key + CLI</span></button>
            <button type="button" class="ptile" data-ptype="xray"><span class="ptile-name">Xray JSON</span><span class="ptile-sub">Local Patch</span></button>
            <button type="button" class="ptile" data-ptype="singbox"><span class="ptile-name">Sing-box JSON</span><span class="ptile-sub">Local Patch</span></button>
          </div>
          <div style="display:flex;gap:12px;flex-wrap:wrap;margin-bottom:10px">
            <div class="field" style="flex:1 1 210px">
              <label data-i18n="lbl_panel_type">نوع پنل</label>
              <select id="panel-type">
                <option value="3x-ui">3x-ui / x-ui (سنایی)</option>
                <option value="marzban">Marzban (مرزبان)</option>
                <option value="marzneshin">Marzneshin (مرزنشین)</option>
                <option value="pasarguard">PasarGuard (پاسارگاد)</option>
                <option value="hiddify">Hiddify Panel (هیدیفای)</option>
                <option value="xray">Raw Xray JSON</option>
                <option value="singbox">Raw Sing-box JSON</option>
              </select>
            </div>
            <div class="field" id="f-panel-url" style="flex:2 1 320px">
              <label data-i18n="lbl_panel_url">آدرس پنل (Base URL)</label>
              <input type="text" class="ltr-in" id="panel-url" placeholder="https://panel.example.com:2053">
            </div>
            <div class="field" id="f-panel-backend" style="flex:1 1 170px">
              <label data-i18n="lbl_backend">نام Backend (اختیاری - مرزنشین)</label>
              <input type="text" class="ltr-in" id="panel-backend" placeholder="xray">
            </div>
          </div>
          <div class="grid-4" id="panel-creds-row" style="margin-bottom:11px">
            <div class="field"><label data-i18n="lbl_user">نام کاربری</label><input type="text" class="ltr-in" id="panel-user" placeholder="admin"></div>
            <div class="field"><label data-i18n="lbl_pass">رمز عبور</label><input type="password" class="ltr-in" id="panel-pass"></div>
            <div class="field"><label data-i18n="lbl_token">API Key / Token / Cookie</label><input type="password" class="ltr-in" id="panel-token"></div>
            <div class="field"><label>2FA Code</label><input type="text" class="ltr-in" id="panel-2fa" placeholder="optional"></div>
          </div>
          <div class="field hidden" id="panel-raw-wrap" style="margin-bottom:11px">
            <label>Raw Xray / Sing-box JSON</label>
            <textarea id="panel-raw-json" placeholder='{"inbounds":[],"outbounds":[]}'></textarea>
          </div>
          <div class="row-gap" style="justify-content:space-between">
            <div class="row-gap">
              <label class="check"><input type="checkbox" id="panel-insecure"> <span data-i18n="lbl_insecure">نادیده‌گرفتن خطای SSL</span></label>
              <label class="check"><input type="checkbox" id="panel-rebind443"> <span data-i18n="lbl_rebind443">تغییر پورت اولین Reality به 443</span></label>
            </div>
            <div class="row-gap">
              <button class="btn" id="btn-panel-preview" data-i18n="btn_preview_diff">تست اتصال و پیش‌نمایش Diff</button>
              <button class="btn btn-primary" id="btn-panel-apply" data-i18n="btn_backup_apply">بکاپ و اعمال خودکار</button>
            </div>
          </div>
        </div>

        <div class="card" id="panel-out-card">
          <div class="card-title">
            <span data-i18n="lbl_diff_out">خروجی پیش‌نمایش و Diff</span>
            <div class="row-gap">
              <button class="btn btn-sm" id="btn-copy-diff" data-i18n="btn_copy">کپی</button>
              <button class="btn btn-sm" id="btn-copy-after" data-i18n="btn_copy_json">کپی JSON نهایی</button>
            </div>
          </div>
          <ul class="plan-list mono" id="panel-changes-list" style="margin-bottom:10px;direction:ltr;text-align:left;font-size:11.2px"></ul>
          <div class="term-wrap">
            <div class="term-bar">
              <div class="term-dots"><i style="background:#F43F5E"></i><i style="background:#F59E0B"></i><i style="background:#10B981"></i></div>
              <span class="term-title" id="panel-term-title">unified-diff.patch</span>
              <span class="badge b-cyan" id="panel-change-count">0 changes</span>
            </div>
            <div class="code-box" id="panel-diff-box">Run Preview &amp; Diff to inspect exact server changes before applying.</div>
          </div>
        </div>

        <div class="card">
          <div class="card-title"><span data-i18n="lbl_backups">بکاپ‌های محلی و بازگردانی (Rollback)</span></div>
          <div id="backups-box"></div>
        </div>
      </div>

      <div id="ptab-ssh" class="hidden">
        <div class="card">
          <div class="grid-4" style="margin-bottom:11px">
            <div class="field"><label>SSH Host / IP</label><input type="text" class="ltr-in" id="ssh-host" placeholder="203.0.113.10"></div>
            <div class="field"><label>SSH User</label><input type="text" class="ltr-in" id="ssh-user" value="root"></div>
            <div class="field"><label>SSH Port</label><input type="number" class="ltr-in" id="ssh-port" value="22"></div>
            <div class="field"><label>Key Path (optional)</label><input type="text" class="ltr-in" id="ssh-key" placeholder="~/.ssh/id_ed25519"></div>
          </div>
          <div class="row-gap" style="margin-bottom:11px">
            <label class="check"><input type="checkbox" id="vps-sysctl" checked> <span>BBR + fq + TFO</span></label>
            <label class="check"><input type="checkbox" id="vps-panels" checked> <span>Auto-patch Hiddify / Marzban / 3x-ui / Xray / Sing-box</span></label>
            <label class="check"><input type="checkbox" id="vps-restart" checked> <span>Restart Panels</span></label>
            <label class="check"><input type="checkbox" id="vps-fastly"> <span>Pin Healthy Fastly POP</span></label>
          </div>
          <div class="row-gap">
            <button class="btn" id="btn-vps-gen" data-i18n="btn_vps_gen">تولید اسکریپت VPS</button>
            <button class="btn" id="btn-vps-dry" data-i18n="btn_vps_dry">تست SSH (Dry-Run)</button>
            <button class="btn btn-primary" id="btn-vps-run" data-i18n="btn_vps_run">اعمال از طریق SSH</button>
            <button class="btn btn-sm" id="btn-vps-copy" data-i18n="btn_copy">کپی اسکریپت</button>
            <button class="btn btn-sm" id="btn-vps-dl" data-i18n="btn_dl_sh">دانلود .sh</button>
          </div>
        </div>
        <div class="card">
          <div class="term-wrap">
            <div class="term-bar">
              <div class="term-dots"><i style="background:#F43F5E"></i><i style="background:#F59E0B"></i><i style="background:#10B981"></i></div>
              <span class="term-title">filternet-vps-tune.sh / ssh-console</span>
              <span class="badge b-ok">BASH</span>
            </div>
            <div class="code-box" id="vps-out-box">Generate script or run Dry-Run SSH inspection.</div>
          </div>
        </div>
      </div>
    </section>

    <section id="view-optimizer" class="view">
      <div class="page-head">
        <div>
          <span class="eyebrow">CLIENT &amp; SUBSCRIPTION ENGINE</span>
          <h1 data-i18n="opt_title">بهینه‌ساز سابسکریپشن، لینک و کانفیگ کلاینت</h1>
          <p class="page-sub" data-i18n="opt_sub">بدون نیاز به دسترسی سرور: لینک‌های vless / vmess / trojan / hy2، سابسکریپشن Base64 یا URL و فایل WireGuard را با نتایج فیلترنت تیون کنید</p>
        </div>
        <div class="chips" style="margin:0">
          <span class="badge b-cyan">VLESS</span>
          <span class="badge b-violet">VMess</span>
          <span class="badge b-ok">Trojan</span>
          <span class="badge b-warn">Hy2 / TUIC</span>
          <span class="badge">WireGuard</span>
        </div>
      </div>
      <div class="card card-hi">
        <div class="field" style="margin-bottom:10px">
          <label data-i18n="lbl_opt_in">ورودی (لینک‌ها، Base64، آدرس سابسکریپشن، WireGuard .conf یا Xray/Sing-box JSON)</label>
          <textarea id="opt-input" placeholder="vless://uuid@example.com:443?security=reality&amp;sni=dns.google&amp;type=tcp#demo"></textarea>
        </div>
        <div class="row-gap" style="justify-content:space-between">
          <label class="check"><input type="checkbox" id="opt-insecure"> <span data-i18n="lbl_insecure">نادیده‌گرفتن خطای SSL</span></label>
          <div class="row-gap">
            <button class="btn btn-primary" id="btn-opt-run" data-i18n="btn_opt_run">بهینه‌سازی خودکار</button>
            <button class="btn btn-sm" id="btn-opt-copy" data-i18n="btn_copy">کپی خروجی فعال</button>
          </div>
        </div>
      </div>
      <div class="card">
        <div class="card-title">
          <span class="badge b-cyan" id="opt-meta">Ready</span>
          <div class="tabs" style="margin:0">
            <button class="tab-btn active" data-otab="text">Links / Config</button>
            <button class="tab-btn" data-otab="b64">Base64 Sub</button>
            <button class="tab-btn" data-otab="singbox">Hiddify / Sing-box</button>
            <button class="tab-btn" data-otab="xray">Xray Client</button>
          </div>
        </div>
        <ul class="plan-list mono" id="opt-changes" style="margin-bottom:10px;direction:ltr;text-align:left;font-size:11.2px"></ul>
        <div class="term-wrap">
          <div class="term-bar">
            <div class="term-dots"><i style="background:#F43F5E"></i><i style="background:#F59E0B"></i><i style="background:#10B981"></i></div>
            <span class="term-title" id="opt-term-title">optimized-output.txt</span>
            <span class="badge b-ok">TUNED</span>
          </div>
          <div class="code-box" id="opt-output">Optimized output will appear here.</div>
        </div>
      </div>
    </section>

    <section id="view-diff" class="view">
      <div class="page-head">
        <div>
          <span class="eyebrow">LONGITUDINAL AUDIT COMPARE</span>
          <h1 data-i18n="diff_title">مقایسه دو گزارش جرم‌شناسی (Diff)</h1>
          <p class="page-sub" data-i18n="diff_sub">مقایسه تغییر امتیاز، سرعت داخلی/بین‌المللی، تگ‌های DPI و روش‌های دورزدن بین دو تاریخ مختلف</p>
        </div>
      </div>
      <div class="grid-2">
        <div class="card">
          <div class="card-title"><span data-i18n="lbl_old_rep">گزارش قدیمی (JSON)</span></div>
          <textarea id="diff-old"></textarea>
        </div>
        <div class="card">
          <div class="card-title"><span data-i18n="lbl_new_rep">گزارش جدید (JSON)</span></div>
          <textarea id="diff-new"></textarea>
        </div>
      </div>
      <div class="row-gap" style="margin-bottom:12px">
        <button class="btn btn-primary" id="btn-run-diff" data-i18n="btn_run_diff">مقایسه گزارش‌ها</button>
        <button class="btn btn-sm" id="btn-diff-copy" data-i18n="btn_copy">کپی</button>
      </div>
      <div class="delta-grid hidden" id="diff-deltas">
        <div class="delta-card"><div class="delta-lbl" data-i18n="d_score">تغییر امتیاز</div><div class="delta-val" id="d-score">--</div></div>
        <div class="delta-card"><div class="delta-lbl" data-i18n="d_dom">تغییر سرعت داخل</div><div class="delta-val" id="d-dom">--</div></div>
        <div class="delta-card"><div class="delta-lbl" data-i18n="d_intl">تغییر سرعت بین‌الملل</div><div class="delta-val" id="d-intl">--</div></div>
        <div class="delta-card"><div class="delta-lbl" data-i18n="d_tags">تگ‌های جدید / رفع‌شده</div><div class="delta-val" id="d-tags">--</div></div>
      </div>
      <div class="card">
        <div class="chips" id="diff-chips" style="margin-bottom:10px"></div>
        <div class="term-wrap">
          <div class="term-bar">
            <div class="term-dots"><i style="background:#F43F5E"></i><i style="background:#F59E0B"></i><i style="background:#10B981"></i></div>
            <span class="term-title">audit-comparison.txt</span>
            <span class="badge b-violet">DIFF</span>
          </div>
          <div class="code-box" id="diff-output">Paste two FilterNet JSON reports to compare.</div>
        </div>
      </div>
    </section>
  </main>
</div>
<div class="toast" id="toast"></div>
<script>
const FN_TOKEN = "{{.Token}}";
let LANG = "{{.InitialLang}}";
let STATE = {report: null, plan: null, backups: [], history: [], presets: []};
let ACTIVE_EV = null;
let LAST_PREVIEW = null;
let LAST_OPT = null;
let ACTIVE_OTAB = "text";
let DPI_FILTER = "all";

const I18N = {
  fa: {
    nav_scanner: "اسکن و داشبورد",
    nav_scanner_sub: "تشخیص زنده + ۲۴ پروب DPI",
    nav_panel: "پنل و سرور خودکار",
    nav_panel_sub: "سنایی، مرزبان، هیدیفای، SSH",
    nav_optimizer: "بهینه‌ساز لینک",
    nav_optimizer_sub: "سابسکریپشن و کانفیگ کلاینت",
    nav_diff: "مقایسه گزارش‌ها",
    nav_diff_sub: "روند تغییر ممیزی‌ها",
    ss_title: "پروفایل فعال",
    btn_shortcut: "ساخت میانبر دسکتاپ",
    scan_title: "اسکنر زنده و داشبورد جرم‌شناسی",
    scan_sub: "تحلیل مستقیم وضعیت اینترنت، ۲۴ پروب DPI، استخر Reality SNI و تولید خودکار پلن بهینه‌سازی سرور و کانفیگ",
    btn_copy_summary: "کپی خلاصه",
    btn_open_html: "باز کردن گزارش HTML",
    btn_dl_html: "دانلود HTML",
    btn_send_panel: "ارسال به تنظیم پنل ←",
    lbl_region: "پروفایل منطقه",
    lbl_iface: "کارت شبکه / IP مبدا",
    lbl_operator: "برچسب اپراتور (اختیاری)",
    lbl_preset: "بارگذاری پریست اپراتور",
    lbl_quick: "اسکن سریع",
    lbl_nospeed: "بدون تست سرعت",
    lbl_redact: "مخفی‌سازی IP",
    btn_import_json: "وارد کردن JSON",
    btn_start_scan: "شروع اسکن زنده",
    btn_stop_scan: "توقف",
    lbl_health_score: "امتیاز سلامت مسیر",
    no_report_yet: "هنوز گزارشی بارگذاری نشده است — اسکن زنده را شروع کنید یا فایل JSON وارد کنید.",
    tier1_lbl: "لایه ۱ · مودم/آنتن",
    tier2_lbl: "لایه ۲ · شبکه داخلی",
    tier3_lbl: "لایه ۳ · بین‌الملل/DPI",
    lbl_speed_cmp: "مقایسه پهنای باند داخلی در برابر بین‌الملل",
    lbl_dom_speed: "سرعت داخل کشور",
    lbl_intl_speed: "سرعت بین‌الملل",
    lbl_layers: "امتیاز لایه‌های شش‌گانه سلامت",
    lbl_dpi_matrix: "ماتریس زنده بایپس DPI (۲۴ پروب)",
    lbl_sni_pool: "استخر سلامت Reality SNI",
    lbl_key_findings: "یافته‌های کلیدی تشخیص",
    lbl_history: "تاریخچه اسکن‌های ذخیره‌شده",
    panel_title: "اعمال خودکار تنظیمات روی سرور و پنل‌ها",
    panel_sub: "پشتیبانی از سنایی (3x-ui)، مرزبان، مرزنشین، پاسارگاد، هیدیفای پنل، فایل خام Xray/Sing-box و اسکریپت SSH با بکاپ و Rollback",
    plan_title: "پلن تنظیم خودکار (TunePlan) — قابل ویرایش پیش از اعمال",
    lbl_demote_udp: "اولویت پایین برای UDP/QUIC",
    lbl_force_443: "ترجیح پورت 443",
    ptab_api: "اتصال مستقیم API پنل",
    ptab_ssh: "SSH و اسکریپت خودکار VPS",
    lbl_panel_type: "نوع پنل",
    lbl_panel_url: "آدرس پنل (Base URL)",
    lbl_backend: "نام Backend (اختیاری - مرزنشین)",
    lbl_user: "نام کاربری",
    lbl_pass: "رمز عبور",
    lbl_token: "API Key / Token / Cookie",
    lbl_insecure: "نادیده‌گرفتن خطای SSL",
    lbl_rebind443: "تغییر پورت اولین Reality به 443",
    btn_preview_diff: "تست اتصال و پیش‌نمایش Diff",
    btn_backup_apply: "بکاپ و اعمال خودکار",
    lbl_diff_out: "خروجی پیش‌نمایش و Diff",
    btn_copy: "کپی",
    btn_copy_json: "کپی JSON نهایی",
    lbl_backups: "بکاپ‌های محلی و بازگردانی (Rollback)",
    btn_vps_gen: "تولید اسکریپت VPS",
    btn_vps_dry: "تست SSH (Dry-Run)",
    btn_vps_run: "اعمال از طریق SSH",
    btn_dl_sh: "دانلود .sh",
    opt_title: "بهینه‌ساز سابسکریپشن، لینک و کانفیگ کلاینت",
    opt_sub: "بدون نیاز به دسترسی سرور: لینک‌های vless / vmess / trojan / hy2، سابسکریپشن Base64 یا URL و فایل WireGuard را با نتایج فیلترنت تیون کنید",
    lbl_opt_in: "ورودی (لینک‌ها، Base64، آدرس سابسکریپشن، WireGuard .conf یا Xray/Sing-box JSON)",
    btn_opt_run: "بهینه‌سازی خودکار",
    diff_title: "مقایسه دو گزارش جرم‌شناسی (Diff)",
    diff_sub: "مقایسه تغییر امتیاز، سرعت داخلی/بین‌المللی، تگ‌های DPI و روش‌های دورزدن بین دو تاریخ مختلف",
    lbl_old_rep: "گزارش قدیمی (JSON)",
    lbl_new_rep: "گزارش جدید (JSON)",
    btn_run_diff: "مقایسه گزارش‌ها",
    d_score: "تغییر امتیاز",
    d_dom: "تغییر سرعت داخل",
    d_intl: "تغییر سرعت بین‌الملل",
    d_tags: "تگ‌های جدید / رفع‌شده"
  },
  en: {
    nav_scanner: "Live Diagnostics",
    nav_scanner_sub: "Live scan + 24 DPI probes",
    nav_panel: "Server & Panel Tuner",
    nav_panel_sub: "3x-ui, Marzban, Hiddify, SSH",
    nav_optimizer: "Link Optimizer",
    nav_optimizer_sub: "Subscription & client JSON",
    nav_diff: "Report Diff",
    nav_diff_sub: "Track censorship shifts",
    ss_title: "Active Profile",
    btn_shortcut: "Create Desktop Shortcut",
    scan_title: "Live Scanner & Forensic Dashboard",
    scan_sub: "Diagnose active ISP filtering, 24 DPI probes, Reality SNI pool, and derive server auto-tune plans",
    btn_copy_summary: "Copy Summary",
    btn_open_html: "Open Full HTML",
    btn_dl_html: "Download HTML",
    btn_send_panel: "Send to Panel Tuner →",
    lbl_region: "Region Profile",
    lbl_iface: "Interface / Source IP",
    lbl_operator: "Operator Label (optional)",
    lbl_preset: "Load Operator Preset",
    lbl_quick: "Quick Scan",
    lbl_nospeed: "Skip Speedtest",
    lbl_redact: "Redact IP",
    btn_import_json: "Import JSON",
    btn_start_scan: "Start Live Scan",
    btn_stop_scan: "Stop",
    lbl_health_score: "Path Health Score",
    no_report_yet: "No report loaded yet — start a live scan or import a FilterNet JSON file.",
    tier1_lbl: "Tier 1 · Modem/Link",
    tier2_lbl: "Tier 2 · Domestic",
    tier3_lbl: "Tier 3 · Intl / DPI",
    lbl_speed_cmp: "Domestic vs International Throughput",
    lbl_dom_speed: "Domestic Download",
    lbl_intl_speed: "International Download",
    lbl_layers: "6-Layer Health Breakdown",
    lbl_dpi_matrix: "Live DPI Bypass Matrix (24 Probes)",
    lbl_sni_pool: "Reality SNI Health Pool",
    lbl_key_findings: "Key Diagnostic Findings",
    lbl_history: "Saved Report History",
    panel_title: "Automatic Server & Panel Tuning",
    panel_sub: "Supports 3x-ui (Sanaei), Marzban, Marzneshin, PasarGuard, Hiddify Panel, raw Xray/Sing-box JSON, and SSH auto-scripts with backup & rollback",
    plan_title: "Auto-Tune Plan (Editable Before Apply)",
    lbl_demote_udp: "Demote UDP/QUIC Transports",
    lbl_force_443: "Prefer Port 443",
    ptab_api: "Direct Panel API",
    ptab_ssh: "VPS SSH / Auto-Script",
    lbl_panel_type: "Panel Type",
    lbl_panel_url: "Panel Base URL",
    lbl_backend: "Backend Name (Marzneshin)",
    lbl_user: "Username",
    lbl_pass: "Password",
    lbl_token: "API Key / Token / Cookie",
    lbl_insecure: "Skip TLS Verify",
    lbl_rebind443: "Rebind First Reality to 443",
    btn_preview_diff: "Test & Preview Diff",
    btn_backup_apply: "Backup & Auto-Apply",
    lbl_diff_out: "Preview & Diff Output",
    btn_copy: "Copy",
    btn_copy_json: "Copy Tuned JSON",
    lbl_backups: "Local Backups & Rollback",
    btn_vps_gen: "Generate VPS Script",
    btn_vps_dry: "SSH Dry-Run",
    btn_vps_run: "Apply via SSH",
    btn_dl_sh: "Download .sh",
    opt_title: "Subscription, Share-Link & Client Optimizer",
    opt_sub: "No server access needed: tune vless / vmess / trojan / hy2 links, Base64 or URL subscriptions, and WireGuard configs",
    lbl_opt_in: "Input (Links, Base64, Subscription URL, WireGuard .conf, or Xray/Sing-box JSON)",
    btn_opt_run: "Optimize Now",
    diff_title: "Report Comparator (Diff)",
    diff_sub: "Compare health score, layer deltas, speeds, DPI fingerprints, and evasion changes across runs",
    lbl_old_rep: "Old Report (JSON)",
    lbl_new_rep: "New Report (JSON)",
    btn_run_diff: "Compare Reports",
    d_score: "Score Delta",
    d_dom: "Domestic Delta",
    d_intl: "International Delta",
    d_tags: "Added / Cleared Tags"
  }
};

function toast(msg) {
  const el = document.getElementById("toast");
  el.textContent = msg;
  el.classList.add("show");
  clearTimeout(toast._t);
  toast._t = setTimeout(() => el.classList.remove("show"), 3200);
}

function apiFetch(path, opts) {
  opts = opts || {};
  opts.headers = Object.assign({"X-FilterNet-Token": FN_TOKEN, "Content-Type": "application/json"}, opts.headers || {});
  return fetch(path, opts).then(async r => {
    const data = await r.json().catch(() => ({ok: false, error: "Invalid JSON response"}));
    if (!r.ok && data.ok !== true) throw new Error(data.error || ("HTTP " + r.status));
    return data;
  });
}

function esc(s) {
  return String(s == null ? "" : s).replace(/&/g,"&amp;").replace(/</g,"&lt;").replace(/>/g,"&gt;");
}

function formatBidi(text) {
  const s = String(text == null ? "" : text);
  if (LANG !== "fa") return esc(s);
  const re = /(https?:\/\/[^\s\)\],،؛]+|[+-]?\d+(?:[.,-]\d+)?(?:\s*(?:Mbps|ms|KB|MB|%))?|[A-Za-z][A-Za-z0-9._/:+-]*(?:\s+[A-Za-z0-9._/:+-]+){0,2})/g;
  let out = "";
  let last = 0;
  let m;
  while ((m = re.exec(s)) !== null) {
    if (m.index > last) out += esc(s.slice(last, m.index));
    out += '<bdi dir="ltr" class="bidi-chip">' + esc(m[0]) + '</bdi>';
    last = re.lastIndex;
  }
  if (last < s.length) out += esc(s.slice(last));
  return out;
}

function setLang(l) {
  LANG = l === "en" ? "en" : "fa";
  document.documentElement.lang = LANG;
  document.documentElement.dir = LANG === "fa" ? "rtl" : "ltr";
  document.getElementById("lang-btn").textContent = LANG === "fa" ? "English" : "فارسی";
  document.querySelectorAll("[data-i18n]").forEach(el => {
    const k = el.getAttribute("data-i18n");
    if (I18N[LANG][k]) el.textContent = I18N[LANG][k];
  });
  const psel = document.getElementById("preset-select");
  if (psel && STATE.presets && STATE.presets.length) {
    const curVal = psel.value;
    psel.innerHTML = '<option value="">--</option>';
    STATE.presets.forEach(p => {
      const opt = document.createElement("option");
      opt.value = p.name;
      opt.textContent = LANG === "fa" ? p.label_fa : p.label_en;
      psel.appendChild(opt);
    });
    psel.value = curVal;
  }
  const diffOut = document.getElementById("diff-output");
  diffOut.style.direction = LANG === "fa" ? "rtl" : "ltr";
  diffOut.style.textAlign = LANG === "fa" ? "right" : "left";
  diffOut.style.fontFamily = LANG === "fa" ? "var(--font-sans)" : "var(--font-mono)";
  renderPlan();
  renderReport();
  renderHistory();
  renderBackups();
}

function switchView(name) {
  if (!["scanner","panel","optimizer","diff"].includes(name)) name = "scanner";
  document.querySelectorAll(".view").forEach(v => v.classList.remove("active"));
  document.querySelectorAll(".nav-btn").forEach(b => b.classList.toggle("active", b.getAttribute("data-view") === name));
  document.getElementById("view-" + name).classList.add("active");
  if (location.hash !== "#" + name) history.replaceState(null, "", "#" + name);
}

function renderDiffText(el, text) {
  const lines = String(text || "").split("\n");
  el.innerHTML = lines.map(ln => {
    if (ln.startsWith("+++") || ln.startsWith("---") || ln.startsWith("@@")) return '<span class="diff-line diff-hdr">' + esc(ln) + '</span>';
    if (ln.startsWith("+")) return '<span class="diff-line diff-add">' + esc(ln) + '</span>';
    if (ln.startsWith("-")) return '<span class="diff-line diff-del">' + esc(ln) + '</span>';
    return '<span class="diff-line">' + esc(ln) + '</span>';
  }).join("");
}

function scoreTone(v) {
  if (v >= 75) return {fg: "var(--emerald-fg)", bar: "linear-gradient(90deg,#059669,#34D399)", a: "#10B981", b: "#22D3EE", cls: "b-ok", card: "card-ok"};
  if (v >= 45) return {fg: "var(--amber-fg)", bar: "linear-gradient(90deg,#D97706,#FBBF24)", a: "#F59E0B", b: "#22D3EE", cls: "b-warn", card: "card-warn"};
  return {fg: "var(--rose-fg)", bar: "linear-gradient(90deg,#E11D48,#FB7185)", a: "#F43F5E", b: "#F59E0B", cls: "b-err", card: "card-danger"};
}

function updateSideSummary() {
  const rep = STATE.report;
  const plan = STATE.plan;
  const sc = rep && rep.summary ? rep.summary.health_score : (plan ? plan.health_score : null);
  const sbadge = document.getElementById("ss-score");
  if (sc == null) {
    sbadge.textContent = "--/100";
    sbadge.className = "badge b-cyan";
  } else {
    sbadge.textContent = sc + "/100";
    sbadge.className = "badge " + scoreTone(sc).cls;
  }
  document.getElementById("ss-id").textContent = (rep && rep.report_id) || (plan && (plan.preset_name || plan.source_report_id)) || "--";
  document.getElementById("ss-sni").textContent = (plan && plan.recommended_reality_sni) || "--";
  document.getElementById("ss-frag").textContent = plan && plan.fragment_enabled ? ((plan.fragment_length || "10-20") + "/" + (plan.fragment_interval || "10-20")) : "off";
}

function renderDPI() {
  const rep = STATE.report;
  const dpi = (rep && rep.dpi) || {};
  const keys = Object.keys(dpi).sort();
  let passCount = 0;
  let rstCount = 0;
  let dropCount = 0;
  const cards = [];
  keys.forEach(k => {
    const r = dpi[k];
    const cls = r.ok ? "ok" : ((r.outcome || "").includes("RST") ? "rst" : "drop");
    if (cls === "ok") passCount++;
    else if (cls === "rst") rstCount++;
    else dropCount++;
    if (DPI_FILTER !== "all" && DPI_FILTER !== cls) return;
    const bCls = cls === "ok" ? "b-ok" : (cls === "rst" ? "b-err" : "b-warn");
    const bTxt = cls === "ok" ? "PASS" : (cls === "rst" ? "RST" : "DROP");
    cards.push(
      '<div class="dpi-cell ' + cls + '"><div class="dpi-cell-top"><span title="' + esc(k) + '">' + esc(k) + '</span><span class="badge ' + bCls + '">' + bTxt + '</span></div>' +
      '<div class="dpi-cell-sub">' + esc(r.outcome || "") + ' · TCP ' + Number(r.tcp_ms || 0).toFixed(0) + 'ms · TLS ' + Number(r.tls_ms || 0).toFixed(0) + 'ms</div></div>'
    );
  });
  document.getElementById("dpi-grid").innerHTML = cards.join("") || '<div style="color:var(--muted);font-size:12px">--</div>';
  document.getElementById("working-ev-count").textContent = passCount + " / " + keys.length + " PASS";
  const fbox = document.getElementById("dpi-filters");
  if (fbox) {
    fbox.querySelector('[data-dpif="all"]').textContent = "ALL " + keys.length;
    fbox.querySelector('[data-dpif="ok"]').textContent = "PASS " + passCount;
    fbox.querySelector('[data-dpif="rst"]').textContent = "RST " + rstCount;
    fbox.querySelector('[data-dpif="drop"]').textContent = "DROP " + dropCount;
  }
}

function renderReport() {
  updateSideSummary();
  const rep = STATE.report;
  if (!rep || !rep.summary) return;
  const s = rep.summary;
  const sc = s.health_score || 0;
  const t = scoreTone(sc);
  document.getElementById("grad-a").setAttribute("stop-color", t.a);
  document.getElementById("grad-b").setAttribute("stop-color", t.b);
  const arc = document.getElementById("score-arc");
  arc.style.strokeDashoffset = String(289 - (289 * Math.max(0, Math.min(100, sc)) / 100));
  document.getElementById("score-num").textContent = String(sc);
  document.getElementById("score-num").setAttribute("fill", t.fg);
  const sev = document.getElementById("severity-badge");
  sev.textContent = s.censorship_severity || "LOW";
  sev.className = "badge " + t.cls;
  const vcard = document.getElementById("verdict-card");
  vcard.className = "card " + t.card;
  vcard.style.marginBottom = "0";
  document.getElementById("verdict-headline").textContent = (LANG === "fa" ? s.headline_fa : s.headline_en) || s.root_cause_verdict;
  document.getElementById("dpi-profile-badge").textContent = s.dpi_profile || "CLEAN_PATH";
  const metas = [];
  if (rep.report_id) metas.push('<span class="badge">' + esc(rep.report_id) + '</span>');
  if (rep.region) metas.push('<span class="badge b-cyan">region: ' + esc(rep.region) + '</span>');
  if (rep.operator_label) metas.push('<span class="badge b-violet">' + esc(rep.operator_label) + '</span>');
  if (rep.source_ip) metas.push('<span class="badge">src: ' + esc(rep.source_ip) + '</span>');
  document.getElementById("report-meta-strip").innerHTML = metas.join("");
  document.getElementById("fp-chips").innerHTML = (s.dpi_fingerprint || []).map(f => '<span class="badge b-err">' + esc(f) + '</span>').join("");

  const st = rep.speedtest || {};
  const g1 = st.local_gateway || {};
  const g2 = st.domestic_tier || {};
  const g3 = st.foreign_tier || {};
  const setTier = (idx, tier, badLabel, okLabel) => {
    const b = document.getElementById("t" + idx + "-badge");
    const v = document.getElementById("t" + idx + "-val");
    const sub = document.getElementById("t" + idx + "-sub");
    const loss = Number(tier.loss_pct || 0);
    if (tier.not_measured || !tier.sent || !tier.target || String(tier.target).toLowerCase().startsWith("not measured")) {
      b.textContent = "N/A"; b.className = "badge"; v.textContent = "--"; sub.textContent = tier.target || "not measured"; return;
    }
    const degraded = !tier.ok || loss >= 15;
    b.textContent = degraded ? badLabel : okLabel;
    b.className = "badge " + (degraded ? (idx === 3 ? "b-err" : "b-warn") : "b-ok");
    v.textContent = loss.toFixed(1) + "% loss";
    sub.textContent = "p50 " + Number(tier.median_ms || 0).toFixed(1) + "ms · " + (tier.target || "");
  };
  setTier(1, g1, "WEAK", "OK");
  setTier(2, g2, "DEGRADED", "OK");
  setTier(3, g3, s.sni_reset_confirmed ? "FILTERED" : "LOSS", "OK");

  const dom = st.domestic || {};
  const intl = st.international || {};
  const dMbps = Number(dom.download_mbps || 0);
  const iMbps = Number(intl.download_mbps || 0);
  const maxSpd = Math.max(20, dMbps, iMbps);
  document.getElementById("m-dom-spd").textContent = dMbps.toFixed(2) + " Mbps";
  document.getElementById("m-intl-spd").textContent = iMbps.toFixed(2) + " Mbps";
  document.getElementById("dom-bar").style.width = Math.max(dMbps > 0 ? 4 : 0, Math.min(100, dMbps / maxSpd * 100)) + "%";
  document.getElementById("intl-bar").style.width = Math.max(iMbps > 0 ? 4 : 0, Math.min(100, iMbps / maxSpd * 100)) + "%";
  document.getElementById("m-dom-meta").textContent = (dom.provider || "domestic") + " · 1c " + Number(dom.single_stream_mbps || 0).toFixed(2) + " / 4c " + Number(dom.multi_stream_mbps || dMbps).toFixed(2);
  document.getElementById("m-intl-meta").textContent = (intl.provider || "intl") + " · 1c " + Number(intl.single_stream_mbps || 0).toFixed(2) + " / 4c " + Number(intl.multi_stream_mbps || iMbps).toFixed(2) + (intl.err ? (" · " + intl.err) : "");
  document.getElementById("m-rec-sni").textContent = "SNI: " + (s.recommended_reality_sni || "cloudflare.com") + " · DoH: " + (s.recommended_dns || "--").replace("https://","");

  const ls = s.layer_scores || {};
  const layers = [
    ["DNS", ls.dns || 0],
    ["Encrypted DNS", ls.encrypted_dns || 0],
    ["Transport / UDP", ls.transport || 0],
    ["DPI / TLS", ls.dpi || 0],
    ["CDN / Cloud", ls.cdn_cloud || 0],
    ["Speed / RTT", ls.speed || 0]
  ];
  document.getElementById("layer-grid").innerHTML = layers.map(([lbl, val]) => {
    const lt = scoreTone(val);
    return '<div class="layer-item"><div class="layer-top"><span>' + esc(lbl) + '</span><span class="badge ' + lt.cls + '">' + val + '/100</span></div>' +
      '<div class="layer-track"><div class="layer-fill" style="width:' + Math.max(val > 0 ? 3 : 0, val) + '%;background:' + lt.bar + '"></div></div></div>';
  }).join("");

  renderDPI();

  const snis = (rep.protocols && rep.protocols.reality_snis) || [];
  document.getElementById("sni-pool").innerHTML = snis.map(x =>
    '<span class="badge ' + (x.ok ? "b-ok" : "b-err") + '">' + esc(x.sni) + (x.ok ? (" · TLS1.3" + (x.h2 ? "+H2" : "") + " · " + Number(x.rtt_ms || 0).toFixed(0) + "ms") : " · FAIL") + '</span>'
  ).join("") || '<span class="badge">--</span>';

  const finds = (LANG === "fa" ? s.findings_fa : s.findings_en) || [];
  document.getElementById("findings-list").innerHTML = finds.slice(0, 6).map(f => "<li>" + formatBidi(f) + "</li>").join("") || "<li>--</li>";
}

function renderPlan() {
  const p = STATE.plan;
  if (!p) return;
  document.getElementById("plan-source-badge").textContent = p.preset_name || p.source_report_id || "ACTIVE";
  document.getElementById("plan-sni").value = p.recommended_reality_sni || "cloudflare.com";
  document.getElementById("plan-frag-len").value = p.fragment_length || "10-20";
  document.getElementById("plan-frag-int").value = p.fragment_interval || "10-20";
  document.getElementById("plan-doh").value = p.primary_doh || "https://9.9.9.9/dns-query";
  document.getElementById("plan-frag-en").checked = !!p.fragment_enabled;
  document.getElementById("plan-mux-en").checked = !!p.enable_mux;
  document.getElementById("plan-no-udp").checked = !!p.disable_udp_transports;
  document.getElementById("plan-force-443").checked = !!p.force_port_443;
  document.getElementById("plan-bbr").checked = p.enable_bbr !== false;
  const acts = LANG === "fa" ? (p.actions_fa || []) : (p.actions_en || []);
  document.getElementById("plan-actions").innerHTML = acts.map(a => "<li>" + formatBidi(a) + "</li>").join("");
  updateSideSummary();
}

function collectPlan() {
  const base = Object.assign({}, STATE.plan || {});
  base.recommended_reality_sni = document.getElementById("plan-sni").value.trim() || "cloudflare.com";
  base.fragment_packets = base.fragment_packets || "tlshello";
  base.fragment_length = document.getElementById("plan-frag-len").value.trim() || "10-20";
  base.fragment_interval = document.getElementById("plan-frag-int").value.trim() || "10-20";
  base.primary_doh = document.getElementById("plan-doh").value.trim();
  base.fragment_enabled = document.getElementById("plan-frag-en").checked;
  base.enable_mux = document.getElementById("plan-mux-en").checked;
  base.mux_concurrency = base.mux_concurrency || 4;
  base.disable_udp_transports = document.getElementById("plan-no-udp").checked;
  base.force_port_443 = document.getElementById("plan-force-443").checked;
  base.enable_bbr = document.getElementById("plan-bbr").checked;
  return base;
}

function renderHistory() {
  const box = document.getElementById("history-box");
  const list = STATE.history || [];
  if (!list.length) {
    box.innerHTML = '<div style="color:var(--muted);font-size:12px">' + (LANG === "fa" ? "هنوز اسکن ذخیره‌شده‌ای نیست." : "No saved scans yet.") + '</div>';
    return;
  }
  box.innerHTML = '<table class="tbl"><thead><tr><th>ID</th><th>Region</th><th>Score</th><th></th></tr></thead><tbody>' +
    list.map(h => '<tr><td class="mono">' + esc(h.id) + '</td><td class="mono">' + esc(h.region) + '</td><td><span class="badge ' + scoreTone(h.score).cls + '">' + h.score + '</span></td>' +
      '<td><button class="btn btn-sm" onclick="loadHistoryItem(\'' + esc(h.path).replace(/\\/g,"\\\\") + '\')">Load</button></td></tr>').join("") +
    '</tbody></table>';
}

function renderBackups() {
  const box = document.getElementById("backups-box");
  const list = STATE.backups || [];
  if (!list.length) {
    box.innerHTML = '<div style="color:var(--muted);font-size:12px">' + (LANG === "fa" ? "هنوز بکاپی ذخیره نشده است." : "No backups saved yet.") + '</div>';
    return;
  }
  box.innerHTML = '<table class="tbl"><thead><tr><th>ID</th><th>Panel</th><th>Target</th><th>UTC</th><th></th></tr></thead><tbody>' +
    list.map(b => '<tr><td class="mono">' + esc(b.id) + '</td><td><span class="badge b-cyan">' + esc(b.panel_type) + '</span></td><td class="mono">' + esc(b.target_url) + '</td><td class="mono">' + esc(b.created_utc) + '</td>' +
      '<td><button class="btn btn-sm btn-danger" onclick="rollbackBackup(\'' + esc(b.path).replace(/\\/g,"\\\\") + '\',\'' + esc(b.panel_type) + '\',\'' + esc(b.target_url) + '\')">Rollback</button></td></tr>').join("") +
    '</tbody></table>';
}

async function loadHistoryItem(p) {
  try {
    const res = await apiFetch("/api/report/load", {method: "POST", body: JSON.stringify({path: p})});
    STATE.report = res.report;
    STATE.plan = res.plan;
    renderReport();
    renderPlan();
    toast("Report loaded");
  } catch (e) { toast(e.message); }
}

async function rollbackBackup(path, ptype, turl) {
  try {
    const body = {
      panel_type: ptype,
      base_url: document.getElementById("panel-url").value.trim() || turl,
      username: document.getElementById("panel-user").value.trim(),
      password: document.getElementById("panel-pass").value,
      token: document.getElementById("panel-token").value.trim(),
      two_factor_code: document.getElementById("panel-2fa").value.trim(),
      insecure_tls: document.getElementById("panel-insecure").checked,
      backup_path: path
    };
    const res = await apiFetch("/api/panel/rollback", {method: "POST", body: JSON.stringify(body)});
    toast(res.result && res.result.message ? res.result.message : "Rolled back");
  } catch (e) { toast("Rollback error: " + e.message); }
}

function updatePanelFields() {
  const t = document.getElementById("panel-type").value;
  document.querySelectorAll(".ptile").forEach(btn => btn.classList.toggle("active", btn.getAttribute("data-ptype") === t));
  const isRaw = (t === "xray" || t === "singbox");
  document.getElementById("f-panel-url").classList.toggle("hidden", isRaw);
  document.getElementById("panel-creds-row").classList.toggle("hidden", isRaw);
  document.getElementById("panel-raw-wrap").classList.toggle("hidden", !isRaw);
  document.getElementById("f-panel-backend").classList.toggle("hidden", t !== "marzneshin");
  document.getElementById("panel-term-title").textContent = t + "-unified-diff.patch";
}

function renderOptTab() {
  const box = document.getElementById("opt-output");
  const ttl = document.getElementById("opt-term-title");
  if (!LAST_OPT) return;
  if (ACTIVE_OTAB === "b64") { box.textContent = LAST_OPT.optimized_base64 || ""; ttl.textContent = "subscription-base64.txt"; }
  else if (ACTIVE_OTAB === "singbox") { box.textContent = LAST_OPT.hiddify_singbox_json || LAST_OPT.optimized_text || ""; ttl.textContent = "hiddify-singbox.json"; }
  else if (ACTIVE_OTAB === "xray") { box.textContent = LAST_OPT.xray_client_json || LAST_OPT.optimized_text || ""; ttl.textContent = "xray-client.json"; }
  else { box.textContent = LAST_OPT.optimized_text || ""; ttl.textContent = "optimized-links.txt"; }
}

function renderDiffSummary(d) {
  if (!d) return;
  const fmt = (n, u) => (n > 0 ? "+" : "") + n + (u || "");
  const scEl = document.getElementById("d-score");
  scEl.textContent = d.old_score + " → " + d.new_score + " (" + fmt(d.score_delta, "") + ")";
  scEl.style.color = d.score_delta > 0 ? "var(--emerald-fg)" : (d.score_delta < 0 ? "var(--rose-fg)" : "var(--text)");
  const domEl = document.getElementById("d-dom");
  domEl.textContent = fmt(Number(d.domestic_mbps_delta || 0).toFixed(2), " Mbps");
  domEl.style.color = d.domestic_mbps_delta < 0 ? "var(--rose-fg)" : "var(--emerald-fg)";
  const intlEl = document.getElementById("d-intl");
  intlEl.textContent = fmt(Number(d.intl_mbps_delta || 0).toFixed(2), " Mbps");
  intlEl.style.color = d.intl_mbps_delta < 0 ? "var(--rose-fg)" : "var(--emerald-fg)";
  const added = d.added_fingerprints || [];
  const cleared = d.cleared_fingerprints || [];
  document.getElementById("d-tags").textContent = "+" + added.length + " / -" + cleared.length;
  document.getElementById("diff-chips").innerHTML =
    added.map(t => '<span class="badge b-err">+ ' + esc(t) + '</span>').join("") +
    cleared.map(t => '<span class="badge b-ok">- ' + esc(t) + '</span>').join("") +
    (d.gained_evasions || []).map(t => '<span class="badge b-cyan">GAIN ' + esc(t) + '</span>').join("") +
    (d.lost_evasions || []).map(t => '<span class="badge b-warn">LOST ' + esc(t) + '</span>').join("");
  document.getElementById("diff-deltas").classList.remove("hidden");
}

async function init() {
  const hashView = (location.hash || "").replace("#","");
  if (hashView) switchView(hashView);

  document.querySelectorAll(".nav-btn").forEach(b => b.addEventListener("click", () => switchView(b.getAttribute("data-view"))));
  document.querySelectorAll("[data-dpif]").forEach(b => b.addEventListener("click", () => {
    document.querySelectorAll("[data-dpif]").forEach(x => x.classList.remove("active"));
    b.classList.add("active");
    DPI_FILTER = b.getAttribute("data-dpif");
    renderDPI();
  }));
  document.querySelectorAll(".ptile").forEach(b => b.addEventListener("click", () => {
    document.getElementById("panel-type").value = b.getAttribute("data-ptype");
    updatePanelFields();
  }));
  document.querySelectorAll("[data-ptab]").forEach(b => b.addEventListener("click", () => {
    document.querySelectorAll("[data-ptab]").forEach(x => x.classList.remove("active"));
    b.classList.add("active");
    const t = b.getAttribute("data-ptab");
    document.getElementById("ptab-api").classList.toggle("hidden", t !== "api");
    document.getElementById("ptab-ssh").classList.toggle("hidden", t !== "ssh");
  }));
  document.querySelectorAll("[data-otab]").forEach(b => b.addEventListener("click", () => {
    document.querySelectorAll("[data-otab]").forEach(x => x.classList.remove("active"));
    b.classList.add("active");
    ACTIVE_OTAB = b.getAttribute("data-otab");
    renderOptTab();
  }));
  document.getElementById("lang-btn").addEventListener("click", () => setLang(LANG === "fa" ? "en" : "fa"));
  document.getElementById("theme-btn").addEventListener("click", () => {
    const cur = document.documentElement.getAttribute("data-theme") || "dark";
    const next = cur === "dark" ? "light" : "dark";
    document.documentElement.setAttribute("data-theme", next);
    document.getElementById("theme-btn").textContent = next === "dark" ? "Light" : "Dark";
  });
  document.getElementById("shortcut-btn").addEventListener("click", async () => {
    try {
      const r = await apiFetch("/api/desktop/shortcut", {method: "POST", body: "{}"});
      toast("Shortcut saved: " + r.path);
    } catch (e) { toast(e.message); }
  });
  document.getElementById("panel-type").addEventListener("change", updatePanelFields);
  updatePanelFields();

  document.getElementById("btn-send-panel").addEventListener("click", () => switchView("panel"));
  document.getElementById("btn-copy-summary").addEventListener("click", () => {
    const rep = STATE.report;
    if (!rep || !rep.summary) return toast("No active report");
    const s = rep.summary;
    const txt = "FilterNet v" + rep.version + " | " + (rep.region || "global") + " | " + s.root_cause_verdict + " (" + s.health_score + "/100)\nSNI: " + (s.recommended_reality_sni || "cloudflare.com") + " | Frag: " + (s.recommended_fragment || "none") + " | DoH: " + (s.recommended_dns || "--");
    navigator.clipboard.writeText(txt);
    toast("Summary copied");
  });
  document.getElementById("btn-open-html").addEventListener("click", () => {
    window.open("/api/report/html?token=" + encodeURIComponent(FN_TOKEN), "_blank");
  });
  document.getElementById("btn-dl-html").addEventListener("click", () => {
    window.location.href = "/api/report/html?download=1&token=" + encodeURIComponent(FN_TOKEN);
  });

  document.getElementById("preset-select").addEventListener("change", async ev => {
    if (!ev.target.value) return;
    try {
      const r = await apiFetch("/api/report/import", {method: "POST", body: JSON.stringify({preset: ev.target.value})});
      STATE.plan = r.plan;
      renderPlan();
      toast("Preset applied: " + ev.target.value);
    } catch (e) { toast(e.message); }
  });

  document.getElementById("import-json-file").addEventListener("change", async ev => {
    const f = ev.target.files[0];
    if (!f) return;
    try {
      const txt = await f.text();
      const r = await apiFetch("/api/report/import", {method: "POST", body: JSON.stringify({report_text: txt})});
      STATE.report = r.report;
      STATE.plan = r.plan;
      renderReport();
      renderPlan();
      toast("JSON report imported");
    } catch (e) { toast(e.message); }
  });

  const setScanDot = busy => {
    document.getElementById("live-dot").classList.toggle("busy", busy);
    document.getElementById("live-dot-lbl").textContent = busy ? "SCANNING" : "READY";
    document.getElementById("scan-bar").classList.toggle("active", busy);
  };

  document.getElementById("btn-start-scan").addEventListener("click", () => {
    if (ACTIVE_EV) return;
    const q = new URLSearchParams({
      token: FN_TOKEN,
      lang: LANG,
      region: document.getElementById("scan-region").value,
      iface: document.getElementById("scan-iface").value,
      operator: document.getElementById("scan-operator").value.trim(),
      quick: document.getElementById("scan-quick").checked ? "1" : "0",
      nospeed: document.getElementById("scan-nospeed").checked ? "1" : "0",
      redact: document.getElementById("scan-redact").checked ? "1" : "0"
    });
    document.getElementById("btn-start-scan").disabled = true;
    document.getElementById("btn-stop-scan").classList.remove("hidden");
    document.getElementById("scan-bar").style.width = "3%";
    document.getElementById("scan-pct").textContent = "3%";
    document.getElementById("scan-status").textContent = "Connecting SSE stream...";
    setScanDot(true);
    const es = new EventSource("/api/scan/stream?" + q.toString());
    ACTIVE_EV = es;
    es.addEventListener("progress", ev => {
      const p = JSON.parse(ev.data);
      const pct = Math.max(3, p.percent || 0);
      document.getElementById("scan-bar").style.width = pct + "%";
      document.getElementById("scan-pct").textContent = pct + "%";
      document.getElementById("scan-status").textContent = "[" + pct + "%] " + (p.stage || "").toUpperCase() + ": " + (p.detail || "");
    });
    es.addEventListener("done", ev => {
      const d = JSON.parse(ev.data);
      es.close();
      ACTIVE_EV = null;
      setScanDot(false);
      document.getElementById("btn-start-scan").disabled = false;
      document.getElementById("btn-stop-scan").classList.add("hidden");
      document.getElementById("scan-bar").style.width = "100%";
      document.getElementById("scan-pct").textContent = "100%";
      document.getElementById("scan-status").textContent = "Saved: " + (d.html_path || "");
      STATE.report = d.report;
      STATE.plan = d.plan;
      STATE.history = d.history || STATE.history;
      renderReport();
      renderPlan();
      renderHistory();
      toast("Scan complete");
    });
    es.addEventListener("error", ev => {
      let msg = "Scan interrupted";
      try { if (ev.data) msg = JSON.parse(ev.data).error || msg; } catch (_) {}
      es.close();
      ACTIVE_EV = null;
      setScanDot(false);
      document.getElementById("btn-start-scan").disabled = false;
      document.getElementById("btn-stop-scan").classList.add("hidden");
      document.getElementById("scan-status").textContent = "Error: " + msg;
      toast(msg);
    });
  });

  document.getElementById("btn-stop-scan").addEventListener("click", async () => {
    if (ACTIVE_EV) { ACTIVE_EV.close(); ACTIVE_EV = null; }
    setScanDot(false);
    await apiFetch("/api/scan/cancel", {method: "POST", body: "{}"}).catch(() => {});
    document.getElementById("btn-start-scan").disabled = false;
    document.getElementById("btn-stop-scan").classList.add("hidden");
    document.getElementById("scan-status").textContent = "Cancelled";
  });

  function panelPayload() {
    const t = document.getElementById("panel-type").value;
    const tok = document.getElementById("panel-token").value.trim();
    return {
      panel_type: t,
      base_url: document.getElementById("panel-url").value.trim(),
      backend_name: document.getElementById("panel-backend").value.trim(),
      username: document.getElementById("panel-user").value.trim(),
      password: document.getElementById("panel-pass").value,
      token: tok,
      session_cookie: t === "3x-ui" ? tok : "",
      two_factor_code: document.getElementById("panel-2fa").value.trim(),
      insecure_tls: document.getElementById("panel-insecure").checked,
      rebind_port_443: document.getElementById("panel-rebind443").checked,
      raw_config: document.getElementById("panel-raw-json").value,
      plan: collectPlan()
    };
  }

  document.getElementById("btn-panel-preview").addEventListener("click", async () => {
    try {
      const r = await apiFetch("/api/panel/preview", {method: "POST", body: JSON.stringify(panelPayload())});
      LAST_PREVIEW = r.preview;
      const ch = r.preview.summary_changes || [];
      document.getElementById("panel-change-count").textContent = ch.length + " change(s)";
      document.getElementById("panel-changes-list").innerHTML = ch.map(c => "<li>" + esc(c) + "</li>").join("");
      const out = r.preview.apply_commands ? (r.preview.diff_text + "\n--- Hiddify Server Commands ---\n" + r.preview.apply_commands) : r.preview.diff_text;
      renderDiffText(document.getElementById("panel-diff-box"), out);
      toast("Preview ready");
    } catch (e) {
      document.getElementById("panel-diff-box").textContent = "Error: " + e.message;
      toast(e.message);
    }
  });

  document.getElementById("btn-panel-apply").addEventListener("click", async () => {
    try {
      const r = await apiFetch("/api/panel/apply", {method: "POST", body: JSON.stringify(panelPayload())});
      if (r.backups) { STATE.backups = r.backups; renderBackups(); }
      document.getElementById("panel-diff-box").textContent = (r.result.message || "Done") + (r.result.backup_path ? ("\nBackup: " + r.result.backup_path) : "");
      toast("Applied successfully");
    } catch (e) { toast("Apply failed: " + e.message); }
  });

  document.getElementById("btn-copy-diff").addEventListener("click", () => {
    navigator.clipboard.writeText(document.getElementById("panel-diff-box").textContent);
    toast("Copied");
  });
  document.getElementById("btn-copy-after").addEventListener("click", () => {
    navigator.clipboard.writeText((LAST_PREVIEW && LAST_PREVIEW.after_json) || "");
    toast("Tuned JSON copied");
  });

  function vpsOpts() {
    return {
      apply_sysctl: document.getElementById("vps-sysctl").checked,
      apply_panels: document.getElementById("vps-panels").checked,
      restart_panels: document.getElementById("vps-restart").checked,
      pin_fastly_host: document.getElementById("vps-fastly").checked,
      rebind_port_443: document.getElementById("plan-force-443").checked
    };
  }
  document.getElementById("btn-vps-gen").addEventListener("click", async () => {
    try {
      const r = await apiFetch("/api/vps/script", {method: "POST", body: JSON.stringify({plan: collectPlan(), options: vpsOpts()})});
      document.getElementById("vps-out-box").textContent = r.script;
      toast("Script generated");
    } catch (e) { toast(e.message); }
  });
  document.getElementById("btn-vps-copy").addEventListener("click", () => {
    navigator.clipboard.writeText(document.getElementById("vps-out-box").textContent);
    toast("Copied");
  });
  document.getElementById("btn-vps-dl").addEventListener("click", () => {
    const txt = document.getElementById("vps-out-box").textContent;
    const a = document.createElement("a");
    a.href = URL.createObjectURL(new Blob([txt], {type: "text/x-shellscript"}));
    a.download = "filternet-vps-tune.sh";
    a.click();
  });
  async function runSSH(dry) {
    try {
      const r = await apiFetch("/api/vps/ssh-run", {method: "POST", body: JSON.stringify({
        plan: collectPlan(),
        options: vpsOpts(),
        ssh: {
          host: document.getElementById("ssh-host").value.trim(),
          user: document.getElementById("ssh-user").value.trim(),
          port: Number(document.getElementById("ssh-port").value || 22),
          key_path: document.getElementById("ssh-key").value.trim(),
          dry_run: dry
        }
      })});
      document.getElementById("vps-out-box").textContent = r.output || "OK";
      toast(dry ? "SSH dry-run complete" : "VPS tuned");
    } catch (e) {
      document.getElementById("vps-out-box").textContent = "Error: " + e.message;
      toast(e.message);
    }
  }
  document.getElementById("btn-vps-dry").addEventListener("click", () => runSSH(true));
  document.getElementById("btn-vps-run").addEventListener("click", () => runSSH(false));

  document.getElementById("btn-opt-run").addEventListener("click", async () => {
    try {
      const r = await apiFetch("/api/sub/optimize", {method: "POST", body: JSON.stringify({
        input: document.getElementById("opt-input").value,
        insecure_tls: document.getElementById("opt-insecure").checked,
        plan: collectPlan()
      })});
      LAST_OPT = r.bundle;
      document.getElementById("opt-meta").textContent = LAST_OPT.detected_format + " · " + LAST_OPT.input_count + " item(s)";
      document.getElementById("opt-changes").innerHTML = (LAST_OPT.changes || []).map(c => "<li>" + esc(c) + "</li>").join("");
      renderOptTab();
      toast("Optimized");
    } catch (e) { toast(e.message); }
  });
  document.getElementById("btn-opt-copy").addEventListener("click", () => {
    navigator.clipboard.writeText(document.getElementById("opt-output").textContent);
    toast("Copied");
  });

  document.getElementById("btn-run-diff").addEventListener("click", async () => {
    try {
      const r = await apiFetch("/api/diff", {method: "POST", body: JSON.stringify({
        old_text: document.getElementById("diff-old").value,
        new_text: document.getElementById("diff-new").value,
        lang: LANG
      })});
      renderDiffSummary(r.diff);
      document.getElementById("diff-output").textContent = r.text;
    } catch (e) { toast(e.message); }
  });
  document.getElementById("btn-diff-copy").addEventListener("click", () => {
    navigator.clipboard.writeText(document.getElementById("diff-output").textContent);
    toast("Copied");
  });

  try {
    const st = await apiFetch("/api/state");
    STATE.report = st.report || null;
    STATE.plan = st.plan || null;
    STATE.history = st.history || [];
    STATE.backups = st.backups || [];
    STATE.presets = st.presets || [];
    document.getElementById("sys-meta").textContent = (st.os || "") + "/" + (st.arch || "") + " · v" + (st.version || "");
    const sel = document.getElementById("scan-iface");
    (st.interfaces || []).forEach(i => {
      const opt = document.createElement("option");
      opt.value = i.name;
      opt.textContent = i.name + " (" + i.ipv4 + ")";
      sel.appendChild(opt);
    });
    setLang(LANG);
  } catch (e) {
    toast("Init error: " + e.message);
  }
}
init();
</script>
</body>
</html>`
