package filternet

import (
	"encoding/base64"
	"html/template"
)

const brandLogoSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256" fill="none">
  <defs>
    <linearGradient id="fnl-bg" x1="16" y1="12" x2="240" y2="244" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#050A18"/>
      <stop offset="50%" stop-color="#0D1C3A"/>
      <stop offset="100%" stop-color="#070E24"/>
    </linearGradient>
    <radialGradient id="fnl-glow-c" cx="76%" cy="22%" r="60%">
      <stop offset="0%" stop-color="#22D3EE" stop-opacity="0.42"/>
      <stop offset="55%" stop-color="#38BDF8" stop-opacity="0.10"/>
      <stop offset="100%" stop-color="#050A18" stop-opacity="0"/>
    </radialGradient>
    <radialGradient id="fnl-glow-v" cx="20%" cy="82%" r="58%">
      <stop offset="0%" stop-color="#A855F7" stop-opacity="0.38"/>
      <stop offset="55%" stop-color="#6366F1" stop-opacity="0.10"/>
      <stop offset="100%" stop-color="#050A18" stop-opacity="0"/>
    </radialGradient>
    <linearGradient id="fnl-rim" x1="12" y1="12" x2="244" y2="244" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#22D3EE"/>
      <stop offset="36%" stop-color="#38BDF8"/>
      <stop offset="70%" stop-color="#818CF8"/>
      <stop offset="100%" stop-color="#A855F7"/>
    </linearGradient>
    <linearGradient id="fnl-sheen" x1="36" y1="18" x2="200" y2="112" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#FFFFFF" stop-opacity="0.28"/>
      <stop offset="48%" stop-color="#FFFFFF" stop-opacity="0.06"/>
      <stop offset="100%" stop-color="#FFFFFF" stop-opacity="0"/>
    </linearGradient>
    <linearGradient id="fnl-prism-fill" x1="64" y1="48" x2="192" y2="208" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#22D3EE" stop-opacity="0.30"/>
      <stop offset="48%" stop-color="#6366F1" stop-opacity="0.24"/>
      <stop offset="100%" stop-color="#A855F7" stop-opacity="0.28"/>
    </linearGradient>
    <linearGradient id="fnl-prism-stroke" x1="64" y1="46" x2="194" y2="210" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#A5F3FC"/>
      <stop offset="45%" stop-color="#60A5FA"/>
      <stop offset="100%" stop-color="#D8B4FE"/>
    </linearGradient>
    <linearGradient id="fnl-diamond" x1="88" y1="74" x2="168" y2="182" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#E0F2FE" stop-opacity="0.22"/>
      <stop offset="50%" stop-color="#38BDF8" stop-opacity="0.10"/>
      <stop offset="100%" stop-color="#C084FC" stop-opacity="0.20"/>
    </linearGradient>
    <linearGradient id="fnl-f" x1="98" y1="86" x2="162" y2="170" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#FFFFFF"/>
      <stop offset="60%" stop-color="#CCFBF1"/>
      <stop offset="100%" stop-color="#67E8F9"/>
    </linearGradient>
    <linearGradient id="fnl-beam" x1="142" y1="128" x2="220" y2="128" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#22D3EE"/>
      <stop offset="58%" stop-color="#38BDF8"/>
      <stop offset="100%" stop-color="#34D399"/>
    </linearGradient>
    <linearGradient id="fnl-ray-r" x1="34" y1="90" x2="88" y2="112" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#FB7185" stop-opacity="0.55"/>
      <stop offset="100%" stop-color="#FB7185"/>
    </linearGradient>
    <linearGradient id="fnl-ray-a" x1="28" y1="128" x2="82" y2="128" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#FBBF24" stop-opacity="0.50"/>
      <stop offset="100%" stop-color="#FBBF24"/>
    </linearGradient>
    <linearGradient id="fnl-ray-s" x1="34" y1="166" x2="88" y2="144" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#38BDF8" stop-opacity="0.55"/>
      <stop offset="100%" stop-color="#38BDF8"/>
    </linearGradient>
    <clipPath id="fnl-clip">
      <rect x="14" y="14" width="228" height="228" rx="54"/>
    </clipPath>
  </defs>
  <rect x="12" y="12" width="232" height="232" rx="56" fill="url(#fnl-bg)"/>
  <g clip-path="url(#fnl-clip)">
    <rect x="12" y="12" width="232" height="232" fill="url(#fnl-glow-c)"/>
    <rect x="12" y="12" width="232" height="232" fill="url(#fnl-glow-v)"/>
    <circle cx="128" cy="128" r="88" stroke="#67E8F9" stroke-opacity="0.14" stroke-width="1.5" stroke-dasharray="6 8"/>
    <circle cx="128" cy="128" r="106" stroke="#A78BFA" stroke-opacity="0.10" stroke-width="1.2"/>
    <ellipse cx="118" cy="40" rx="112" ry="52" fill="url(#fnl-sheen)"/>
  </g>
  <rect x="12" y="12" width="232" height="232" rx="56" stroke="url(#fnl-rim)" stroke-width="4.5"/>
  <rect x="18" y="18" width="220" height="220" rx="50" stroke="#FFFFFF" stroke-opacity="0.10" stroke-width="1.2"/>
  <line x1="36" y1="88" x2="54" y2="96" stroke="url(#fnl-ray-r)" stroke-width="5.5" stroke-linecap="round"/>
  <line x1="63" y1="100" x2="77" y2="106" stroke="#FB7185" stroke-width="5.5" stroke-linecap="round"/>
  <line x1="29" y1="128" x2="47" y2="128" stroke="url(#fnl-ray-a)" stroke-width="5.5" stroke-linecap="round"/>
  <line x1="57" y1="128" x2="74" y2="128" stroke="#FBBF24" stroke-width="5.5" stroke-linecap="round"/>
  <line x1="36" y1="168" x2="54" y2="160" stroke="url(#fnl-ray-s)" stroke-width="5.5" stroke-linecap="round"/>
  <line x1="63" y1="156" x2="77" y2="150" stroke="#38BDF8" stroke-width="5.5" stroke-linecap="round"/>
  <circle cx="34" cy="87" r="3.4" fill="#FDA4AF"/>
  <circle cx="28" cy="128" r="3.4" fill="#FDE68A"/>
  <circle cx="34" cy="169" r="3.4" fill="#7DD3FC"/>
  <path d="M128 45 L193 82.5 L193 173.5 L128 211 L63 173.5 L63 82.5 Z" fill="#071128" fill-opacity="0.58"/>
  <path d="M128 45 L193 82.5 L193 173.5 L128 211 L63 173.5 L63 82.5 Z" fill="url(#fnl-prism-fill)" stroke="url(#fnl-prism-stroke)" stroke-width="3.6" stroke-linejoin="round"/>
  <path d="M128 62 L175 128 L128 194 L81 128 Z" fill="url(#fnl-diamond)" stroke="#BAE6FD" stroke-opacity="0.46" stroke-width="1.6" stroke-linejoin="round"/>
  <path d="M128 45 L128 62 M63 82.5 L81 128 M193 82.5 L175 128 M63 173.5 L81 128 M193 173.5 L175 128 M128 194 L128 211" stroke="#E0F2FE" stroke-opacity="0.22" stroke-width="1.3"/>
  <rect x="94" y="88" width="18" height="80" rx="6" fill="url(#fnl-f)"/>
  <rect x="94" y="88" width="60" height="17" rx="6" fill="url(#fnl-f)"/>
  <line x1="196" y1="68" x2="196" y2="104" stroke="#FB7185" stroke-opacity="0.52" stroke-width="4" stroke-linecap="round"/>
  <line x1="196" y1="152" x2="196" y2="188" stroke="#FB7185" stroke-opacity="0.52" stroke-width="4" stroke-linecap="round"/>
  <line x1="108" y1="128" x2="216" y2="128" stroke="#22D3EE" stroke-opacity="0.30" stroke-width="16" stroke-linecap="round"/>
  <line x1="106" y1="128" x2="152" y2="128" stroke="url(#fnl-f)" stroke-width="13" stroke-linecap="round"/>
  <line x1="146" y1="128" x2="216" y2="128" stroke="url(#fnl-beam)" stroke-width="6.5" stroke-linecap="round"/>
  <circle cx="218" cy="128" r="11" fill="#34D399" fill-opacity="0.28"/>
  <circle cx="218" cy="128" r="6.5" fill="#22D3EE" stroke="#A7F3D0" stroke-width="1.8"/>
  <circle cx="218" cy="128" r="2.8" fill="#FFFFFF"/>
</svg>`

func BrandLogoRawSVG() string {
	return brandLogoSVG
}

func BrandLogoHTML() template.HTML {
	return template.HTML(brandLogoSVG)
}

func BrandLogoDataURI() template.URL {
	return template.URL("data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(brandLogoSVG)))
}
