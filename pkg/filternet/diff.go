package filternet

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

type ReportDiff struct {
	OldID             string              `json:"old_id"`
	NewID             string              `json:"new_id"`
	OldVersion        string              `json:"old_version"`
	NewVersion        string              `json:"new_version"`
	OldVerdict        string              `json:"old_verdict"`
	NewVerdict        string              `json:"new_verdict"`
	OldScore          int                 `json:"old_score"`
	NewScore          int                 `json:"new_score"`
	ScoreDelta        int                 `json:"score_delta"`
	OldSeverity       string              `json:"old_severity"`
	NewSeverity       string              `json:"new_severity"`
	OldDPIProfile     string              `json:"old_dpi_profile"`
	NewDPIProfile     string              `json:"new_dpi_profile"`
	LayerDeltas       LayerScoreBreakdown `json:"layer_deltas"`
	AddedFingerprints []string            `json:"added_fingerprints,omitempty"`
	ClearedFingerprints []string          `json:"cleared_fingerprints,omitempty"`
	GainedEvasions    []string            `json:"gained_evasions,omitempty"`
	LostEvasions      []string            `json:"lost_evasions,omitempty"`
	DomesticMbpsDelta float64             `json:"domestic_mbps_delta"`
	IntlMbpsDelta     float64             `json:"intl_mbps_delta"`
	FastlyDelta       int                 `json:"fastly_delta"`
	CloudDelta        int                 `json:"cloud_delta"`
}

func LoadReportJSON(path string) (*Report, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rep Report
	if err := json.Unmarshal(data, &rep); err != nil {
		return nil, err
	}
	hasProbes := len(rep.DNS) > 0 || len(rep.DPI) > 0 || len(rep.Fastly) > 0
	if rep.Summary.LayerScores == (LayerScoreBreakdown{}) || (hasProbes && rep.Version != Version) {
		rep.Summary = BuildDiagnosisSummary(&rep)
	}
	return &rep, nil
}

func stringSetDiff(base, target []string) []string {
	seen := make(map[string]struct{}, len(base))
	for _, s := range base {
		seen[s] = struct{}{}
	}
	var out []string
	added := make(map[string]struct{})
	for _, s := range target {
		if _, ok := seen[s]; !ok {
			if _, dup := added[s]; !dup {
				added[s] = struct{}{}
				out = append(out, s)
			}
		}
	}
	sort.Strings(out)
	return out
}

func CompareReports(oldRep, newRep *Report) ReportDiff {
	os := oldRep.Summary
	ns := newRep.Summary
	return ReportDiff{
		OldID:               oldRep.ReportID,
		NewID:               newRep.ReportID,
		OldVersion:          oldRep.Version,
		NewVersion:          newRep.Version,
		OldVerdict:          os.RootCauseVerdict,
		NewVerdict:          ns.RootCauseVerdict,
		OldScore:            os.HealthScore,
		NewScore:            ns.HealthScore,
		ScoreDelta:          ns.HealthScore - os.HealthScore,
		OldSeverity:         os.CensorshipSeverity,
		NewSeverity:         ns.CensorshipSeverity,
		OldDPIProfile:       nonEmpty(os.DPIProfile, "UNKNOWN"),
		NewDPIProfile:       nonEmpty(ns.DPIProfile, "UNKNOWN"),
		LayerDeltas: LayerScoreBreakdown{
			DNS:          ns.LayerScores.DNS - os.LayerScores.DNS,
			EncryptedDNS: ns.LayerScores.EncryptedDNS - os.LayerScores.EncryptedDNS,
			Transport:    ns.LayerScores.Transport - os.LayerScores.Transport,
			DPI:          ns.LayerScores.DPI - os.LayerScores.DPI,
			CDNCloud:     ns.LayerScores.CDNCloud - os.LayerScores.CDNCloud,
			Speed:        ns.LayerScores.Speed - os.LayerScores.Speed,
		},
		AddedFingerprints:   stringSetDiff(os.DPIFingerprint, ns.DPIFingerprint),
		ClearedFingerprints: stringSetDiff(ns.DPIFingerprint, os.DPIFingerprint),
		GainedEvasions:      stringSetDiff(os.WorkingEvasions, ns.WorkingEvasions),
		LostEvasions:        stringSetDiff(ns.WorkingEvasions, os.WorkingEvasions),
		DomesticMbpsDelta:   round2(newRep.Speedtest.Domestic.DownloadMbps - oldRep.Speedtest.Domestic.DownloadMbps),
		IntlMbpsDelta:       round2(newRep.Speedtest.International.DownloadMbps - oldRep.Speedtest.International.DownloadMbps),
		FastlyDelta:         ns.FastlyStalledCount - os.FastlyStalledCount,
		CloudDelta:          ns.CloudBlockedCount - os.CloudBlockedCount,
	}
}

func FormatReportDiff(d ReportDiff, lang string) string {
	var b strings.Builder
	signed := func(v int) string {
		if v > 0 {
			return fmt.Sprintf("+%d", v)
		}
		return fmt.Sprintf("%d", v)
	}
	signedF := func(v float64) string {
		if v > 0 {
			return fmt.Sprintf("+%.2f", v)
		}
		return fmt.Sprintf("%.2f", v)
	}
	if lang == "fa" {
		b.WriteString(fmt.Sprintf("مقایسه گزارش FilterNet: %s -> %s\n", d.OldID, d.NewID))
		b.WriteString(fmt.Sprintf("امتیاز سلامت     : %d -> %d (%s)\n", d.OldScore, d.NewScore, signed(d.ScoreDelta)))
		b.WriteString(fmt.Sprintf("حکم / شدت       : %s (%s) -> %s (%s)\n", d.OldVerdict, d.OldSeverity, d.NewVerdict, d.NewSeverity))
		b.WriteString(fmt.Sprintf("پروفایل DPI     : %s -> %s\n", d.OldDPIProfile, d.NewDPIProfile))
		b.WriteString(fmt.Sprintf("تغییر لایه‌ها    : DNS %s | EncDNS %s | Transport %s | DPI %s | CDN %s | Speed %s\n",
			signed(d.LayerDeltas.DNS), signed(d.LayerDeltas.EncryptedDNS), signed(d.LayerDeltas.Transport),
			signed(d.LayerDeltas.DPI), signed(d.LayerDeltas.CDNCloud), signed(d.LayerDeltas.Speed)))
		b.WriteString(fmt.Sprintf("تغییر سرعت      : داخل %s Mbps | بین‌الملل %s Mbps\n", signedF(d.DomesticMbpsDelta), signedF(d.IntlMbpsDelta)))
		b.WriteString(fmt.Sprintf("Fastly / Cloud  : %s نود قفل | %s سرور ابری مسدود\n", signed(d.FastlyDelta), signed(d.CloudDelta)))
		if len(d.AddedFingerprints) > 0 {
			b.WriteString("نشانه‌های جدید   : " + strings.Join(d.AddedFingerprints, ", ") + "\n")
		}
		if len(d.ClearedFingerprints) > 0 {
			b.WriteString("نشانه‌های رفع‌شده : " + strings.Join(d.ClearedFingerprints, ", ") + "\n")
		}
		if len(d.GainedEvasions) > 0 {
			b.WriteString("بایپس‌های جدید   : " + strings.Join(d.GainedEvasions, ", ") + "\n")
		}
		if len(d.LostEvasions) > 0 {
			b.WriteString("بایپس‌های ازدست‌رفته: " + strings.Join(d.LostEvasions, ", ") + "\n")
		}
		return b.String()
	}
	b.WriteString(fmt.Sprintf("FilterNet Report Diff: %s -> %s\n", d.OldID, d.NewID))
	b.WriteString(fmt.Sprintf("Health Score    : %d -> %d (%s)\n", d.OldScore, d.NewScore, signed(d.ScoreDelta)))
	b.WriteString(fmt.Sprintf("Verdict         : %s (%s) -> %s (%s)\n", d.OldVerdict, d.OldSeverity, d.NewVerdict, d.NewSeverity))
	b.WriteString(fmt.Sprintf("DPI Profile     : %s -> %s\n", d.OldDPIProfile, d.NewDPIProfile))
	b.WriteString(fmt.Sprintf("Layer Deltas    : DNS %s | EncDNS %s | Transport %s | DPI %s | CDN %s | Speed %s\n",
		signed(d.LayerDeltas.DNS), signed(d.LayerDeltas.EncryptedDNS), signed(d.LayerDeltas.Transport),
		signed(d.LayerDeltas.DPI), signed(d.LayerDeltas.CDNCloud), signed(d.LayerDeltas.Speed)))
	b.WriteString(fmt.Sprintf("Speed Deltas    : Domestic %s Mbps | Intl %s Mbps\n", signedF(d.DomesticMbpsDelta), signedF(d.IntlMbpsDelta)))
	b.WriteString(fmt.Sprintf("Fastly / Cloud  : %s stalled | %s blocked\n", signed(d.FastlyDelta), signed(d.CloudDelta)))
	if len(d.AddedFingerprints) > 0 {
		b.WriteString("Added DPI Tags  : " + strings.Join(d.AddedFingerprints, ", ") + "\n")
	}
	if len(d.ClearedFingerprints) > 0 {
		b.WriteString("Cleared DPI Tags: " + strings.Join(d.ClearedFingerprints, ", ") + "\n")
	}
	if len(d.GainedEvasions) > 0 {
		b.WriteString("Gained Evasions : " + strings.Join(d.GainedEvasions, ", ") + "\n")
	}
	if len(d.LostEvasions) > 0 {
		b.WriteString("Lost Evasions   : " + strings.Join(d.LostEvasions, ", ") + "\n")
	}
	return b.String()
}
