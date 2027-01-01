package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
	"github.com/v7lthronyx1/filternet/pkg/paneltune"
)

const (
	maxInputBytes = 8 << 20
	maxSites      = 200
)

func (e *Env) readInput(name string) (string, error) {
	var r io.Reader = e.In
	if name != "-" {
		f, err := os.Open(name)
		if err != nil {
			return "", err
		}
		defer f.Close()
		r = f
	}
	raw, err := io.ReadAll(io.LimitReader(r, maxInputBytes))
	return string(raw), err
}

var siteText = map[string][2][2]string{
	filternet.SiteOpen:          {{"Open", "باز است"}, {"Every step worked from this line. If the browser still fails, the cause is on this device.", "همه‌ی مرحله‌ها از این خط درست جواب داد. اگر در مرورگر باز نمی‌شود، مشکل از خود دستگاه است."}},
	filternet.SiteSNIFiltered:   {{"Filtered", "فیلتر است"}, {"The server is reachable, but the connection is cut when the site name is seen.", "سرور در دسترس است، ولی اتصال با دیدن نام سایت قطع می‌شود."}},
	filternet.SiteInjectedPage:  {{"Filtered", "فیلتر است"}, {"A forged answer came from mid-path instead of the site.", "به‌جای سایت، یک پاسخ جعلی از وسط مسیر آمد."}},
	filternet.SiteTLSBlocked:    {{"Secure connection fails", "ارتباط امن برقرار نمی‌شود"}, {"No method completed TLS. The whole IP address is probably restricted.", "رمزنگاری با هیچ روشی کامل نشد. احتمالاً کل این آی‌پی محدود شده است."}},
	filternet.SiteUnreachable:   {{"Server unreachable", "به سرور سایت نمی‌رسد"}, {"The site’s IP address is blocked or its server is down. Compare from another network.", "آی‌پی سایت مسدود است یا سرور آن خاموش است. با یک اینترنت دیگر هم امتحان کنید."}},
	filternet.SiteNoResponse:    {{"Connects, then no answer", "وصل می‌شود ولی جواب نمی‌آید"}, {"Some filters stall the data after connecting, and some sites are just slow. Try once more.", "گاهی فیلتر داده را بعد از اتصال نگه می‌دارد و گاهی سایت کند است. یک بار دیگر امتحان کنید."}},
	filternet.SiteDNSPoisoned:   {{"DNS is forged", "DNS دستکاری شده"}, {"A forged address is returned. A secure DNS fixes it.", "آدرس جعلی برمی‌گردد. با یک DNS امن درست می‌شود."}},
	filternet.SiteRefuses:       {{"The site refuses you", "خود سایت راه نمی‌دهد"}, {"It usually does not serve your country, or took this tool for a bot.", "معمولاً یعنی به کشور شما سرویس نمی‌دهد یا این ابزار را ربات تشخیص داده است."}},
	filternet.SiteCertInvalid:   {{"Invalid certificate", "گواهی سایت معتبر نیست"}, {"The certificate could not be verified. Do not enter passwords there.", "گواهی سایت تأیید نشد. در این سایت رمز وارد نکنید."}},
	filternet.SiteNoAddress:     {{"No address found", "آدرسی پیدا نشد"}, {"No DNS server has an address for this domain. Check the spelling.", "هیچ DNSی برای این دامنه آدرس نداد. املای دامنه را بررسی کنید."}},
	filternet.SiteInvalidDomain: {{"Not a valid domain", "دامنه درست نیست"}, {"Write it like this: example.com", "دامنه را به این شکل بنویسید: example.com"}},
	filternet.SiteCanceled:      {{"Not finished", "نیمه‌کاره ماند"}, {"The check was stopped before it finished.", "بررسی پیش از پایان متوقف شد."}},
}

var stepName = map[string]string{"dns": "DNS", "tcp": "TCP", "tls": "TLS", "http": "HTTP"}

func stepText(r filternet.SiteCheckResult) string {
	parts := make([]string, 0, len(r.Steps))
	for _, s := range r.Steps {
		text := s.State
		switch {
		case s.State == filternet.StepOK && s.Ms > 0:
			text = fmt.Sprintf("ok %.0f ms", s.Ms)
		case s.Key == "http" && r.HTTPStatus > 0:
			text = fmt.Sprintf("%s %d", s.State, r.HTTPStatus)
		case s.Key == "dns" && s.State == filternet.StepBlocked:
			text = "forged"
		}
		parts = append(parts, stepName[s.Key]+" "+text)
	}
	return strings.Join(parts, " | ")
}

func (e *Env) sites(parent context.Context, args []string) int {
	fs := e.flags("sites")
	iface := fs.String("i", "", "Network interface name or source IPv4 to use")
	file := fs.String("file", "", "Read more domains from a file, or - for standard input")
	asJSON := fs.Bool("json", false, "Print JSON")
	lang := langFlag(fs)
	words, err := parseMixed(fs, args)
	if err != nil {
		return usageCode(err)
	}
	if *file != "" {
		text, err := e.readInput(*file)
		if err != nil {
			return e.fail("Sites", err)
		}
		words = append(words, text)
	}
	var domains []string
	seen := map[string]bool{}
	for _, d := range strings.FieldsFunc(strings.Join(words, "\n"), func(r rune) bool { return strings.ContainsRune(" \t\r\n,،", r) }) {
		if !seen[d] {
			seen[d] = true
			domains = append(domains, d)
		}
	}
	if len(domains) == 0 {
		return e.bad("Name at least one domain: %s sites instagram.com github.com", e.Program)
	}
	if len(domains) > maxSites {
		return e.bad("Check at most %d domains at a time.", maxSites)
	}
	pn, err := filternet.NewProbeNet(*iface, "", nil, nil)
	if err != nil {
		return e.fail("Sites", err)
	}
	ctx, cancel := context.WithTimeout(parent, time.Minute+time.Duration(len(domains))*12*time.Second)
	defer cancel()
	width := 0
	for _, d := range domains {
		width = max(width, len(d))
	}
	results := filternet.CheckSites(ctx, pn, domains, func(_ int, r filternet.SiteCheckResult) {
		if *asJSON {
			return
		}
		name := r.Host
		if name == "" {
			name = r.Input
		}
		text := siteText[r.Verdict]
		fmt.Fprintf(e.Out, "%-*s  %s\n", width, name, pick(*lang, text[0]))
		if len(r.Steps) > 0 {
			fmt.Fprintf(e.Out, "%*s  %s\n", width, "", stepText(r))
		}
		why := pick(*lang, text[1])
		if r.DNSPoisoned && r.Verdict != filternet.SiteDNSPoisoned {
			why += " " + pick(*lang, [2]string{"DNS is forged as well.", "DNS هم دستکاری شده است."})
		}
		for _, m := range r.WorkingModes {
			if strings.HasPrefix(m, "rec_split") {
				why += " " + pick(*lang, [2]string{"It opens with a TLS fragment.", "با فرگمنت TLS باز می‌شود."})
				break
			}
		}
		fmt.Fprintf(e.Out, "%*s  %s\n", width, "", why)
	})
	if *asJSON {
		if code := e.printJSON(results); code != ExitOK {
			return code
		}
	}
	if errors.Is(parent.Err(), context.Canceled) {
		return ExitStopped
	}
	return ExitOK
}

var linkText = map[string][2]string{
	paneltune.LinkOK:            {"answers", "جواب می‌دهد"},
	paneltune.LinkQUICAnswered:  {"answers (QUIC)", "جواب می‌دهد (QUIC)"},
	paneltune.LinkLossy:         {"answers, packet loss", "جواب می‌دهد، با افت بسته"},
	paneltune.LinkNeedsFragment: {"needs a TLS fragment", "فرگمنت TLS لازم دارد"},
	paneltune.LinkQUICSilent:    {"no QUIC answer", "پاسخ QUIC ندارد"},
	paneltune.LinkUntestable:    {"cannot be tested", "قابل آزمون نیست"},
	paneltune.LinkQuotaFrozen:   {"freezes after ~1 KB", "قفل بعد از ۱ کیلوبایت"},
	paneltune.LinkTLSBlocked:    {"TLS is cut", "TLS قطع می‌شود"},
	paneltune.LinkRefused:       {"port is closed", "پورت بسته است"},
	paneltune.LinkTimeout:       {"no answer", "بی‌پاسخ"},
	paneltune.LinkUnresolved:    {"address not found", "آدرس پیدا نشد"},
	paneltune.LinkInvalid:       {"broken link", "لینک خراب"},
}

var linkRank = map[string]int{
	paneltune.LinkOK: 0, paneltune.LinkQUICAnswered: 1, paneltune.LinkLossy: 2, paneltune.LinkNeedsFragment: 3, paneltune.LinkQUICSilent: 4,
	paneltune.LinkUntestable: 5, paneltune.LinkQuotaFrozen: 6, paneltune.LinkTLSBlocked: 7, paneltune.LinkRefused: 8, paneltune.LinkTimeout: 9, paneltune.LinkUnresolved: 10, paneltune.LinkInvalid: 11,
}

func usableLink(status string) bool { return linkRank[status] <= linkRank[paneltune.LinkNeedsFragment] }

func (e *Env) collectLinks(ctx context.Context, words []string, insecure bool) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, w := range words {
		input := w
		remote := strings.HasPrefix(w, "http://") || strings.HasPrefix(w, "https://")
		if !remote && len(paneltune.ExtractLinks(w)) == 0 {
			text, err := e.readInput(w)
			if err != nil {
				return nil, err
			}
			input = text
		}
		links, err := paneltune.LoadLinks(ctx, input, insecure)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", w, err)
		}
		for _, l := range links {
			if !seen[l] {
				seen[l] = true
				out = append(out, l)
			}
		}
	}
	return out, nil
}

func (e *Env) links(parent context.Context, args []string) int {
	fs := e.flags("links")
	iface := fs.String("i", "", "Network interface name or source IPv4 to use")
	asJSON := fs.Bool("json", false, "Print JSON")
	onlyOK := fs.Bool("ok", false, "Print only the links whose server answers")
	save := fs.String("o", "", "Save the links whose server answers to this file")
	insecure := fs.Bool("insecure", false, "Skip TLS certificate verification for the subscription URL")
	lang := langFlag(fs)
	words, err := parseMixed(fs, args)
	if err != nil {
		return usageCode(err)
	}
	if len(words) == 0 {
		return e.bad("Give a file, a subscription URL, a link, or - for standard input.")
	}
	pn, err := filternet.NewProbeNet(*iface, "", nil, nil)
	if err != nil {
		return e.fail("Links", err)
	}
	links, err := e.collectLinks(parent, words, *insecure)
	if err != nil {
		return e.fail("Links", err)
	}
	if len(links) > paneltune.MaxProbeLinks {
		fmt.Fprintf(e.Err, "Testing the first %d of %d links.\n", paneltune.MaxProbeLinks, len(links))
		links = links[:paneltune.MaxProbeLinks]
	}
	ctx, cancel := context.WithTimeout(parent, 150*time.Second)
	defer cancel()
	results := paneltune.ProbeLinks(ctx, pn, links, nil)
	if errors.Is(parent.Err(), context.Canceled) {
		fmt.Fprintln(e.Err, "Stopped.")
		return ExitStopped
	}
	sort.SliceStable(results, func(i, j int) bool {
		a, b := linkRank[results[i].Status], linkRank[results[j].Status]
		if a != b {
			return a < b
		}
		return results[i].TCPMs < results[j].TCPMs
	})
	var good []string
	for _, r := range results {
		if usableLink(r.Status) {
			good = append(good, links[r.Index])
		}
	}
	if *save != "" {
		if err := os.WriteFile(*save, []byte(strings.Join(good, "\n")+"\n"), 0o600); err != nil {
			return e.fail("Links", err)
		}
		fmt.Fprintf(e.Err, "Saved %d of %d links to %s\n", len(good), len(links), *save)
	}
	switch {
	case *asJSON:
		return e.printJSON(results)
	case *onlyOK:
		for _, l := range good {
			fmt.Fprintln(e.Out, l)
		}
		return ExitOK
	}
	for _, r := range results {
		delay, loss := "-", ""
		if r.TCPMs > 0 {
			delay = fmt.Sprintf("%.0f ms", r.TCPMs)
		}
		if r.LossPct > 0 && r.Status == paneltune.LinkLossy {
			loss = fmt.Sprintf(" (%.0f%% loss)", r.LossPct)
		}
		name := r.Name
		if name == "" {
			name = r.Host
		}
		where := "-"
		if r.Host != "" {
			where = fmt.Sprintf("%s %s", r.Protocol, net.JoinHostPort(r.Host, strconv.Itoa(r.Port)))
		}
		fmt.Fprintf(e.Out, "%8s  %-22s %-24s %s\n", delay, pick(*lang, linkText[r.Status])+loss, name, where)
	}
	fmt.Fprintf(e.Out, pick(*lang, [2]string{"%d of %d servers answer. This checks the server and its TLS; it does not log in.\n", "%d از %d سرور جواب می‌دهد. این آزمون سرور و TLS آن را می‌سنجد و وارد حساب نمی‌شود.\n"}), len(good), len(links))
	return ExitOK
}
