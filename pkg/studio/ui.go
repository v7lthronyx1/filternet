package studio

import (
	"bytes"
	"html/template"
	"net/http"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
)

const studioCSP = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:; font-src data:; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

var studioTemplate = template.Must(template.New("studio").Parse(studioIndexHTML))

type studioPageData struct {
	LogoSVG    template.HTML
	FaviconURI template.URL
	Token      string
	Lang       string
	Dir        string
	Theme      string
	Version    string
	Brand      string
	Author     string
	RepoURL    string
}

func renderStudioHTML(token string, set Settings) ([]byte, error) {
	dir := "rtl"
	if set.Lang == "en" {
		dir = "ltr"
	}
	var buf bytes.Buffer
	err := studioTemplate.Execute(&buf, studioPageData{
		LogoSVG:    filternet.BrandLogoHTML(),
		FaviconURI: filternet.BrandLogoDataURI(),
		Token:      token,
		Lang:       set.Lang,
		Dir:        dir,
		Theme:      set.Theme,
		Version:    filternet.Version,
		Brand:      filternet.Brand,
		Author:     filternet.Author,
		RepoURL:    filternet.RepoURL,
	})
	return buf.Bytes(), err
}

func studioCSS() []byte { return []byte(string(filternet.EmbeddedFontCSS()) + "\n" + studioAppCSS) }

func studioJS() []byte { return []byte(studioAppJS) }

func setAssetHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
}

func (s *Server) handleAsset(contentType string, body func() []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.allowedHost(r.Host) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", contentType)
		setAssetHeaders(w)
		_, _ = w.Write(body())
	}
}
