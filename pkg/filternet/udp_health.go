package filternet

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"strings"
	"sync"
	"time"
)

const (
	UDPKindSmall = "stun"
	UDPKindLarge = "quic"
)

type UDPHealth struct {
	Target      string  `json:"target"`
	Kind        string  `json:"kind"`
	IP          string  `json:"ip"`
	Port        int     `json:"port"`
	PacketBytes int     `json:"packet_bytes"`
	Sent        int     `json:"sent"`
	Received    int     `json:"received"`
	LossPct     float64 `json:"loss_pct"`
	MedianMs    float64 `json:"median_ms,omitempty"`
	Pattern     string  `json:"pattern,omitempty"`
	Err         string  `json:"err,omitempty"`
}

type udpTarget struct {
	name string
	kind string
	ip   string
	port int
}

var udpTargets = []udpTarget{
	{"Cloudflare", UDPKindSmall, "162.159.207.0", 3478},
	{"Google", UDPKindSmall, "74.125.250.129", 19302},
	{"Cloudflare", UDPKindLarge, "104.16.132.229", 443},
	{"Google", UDPKindLarge, "142.251.147.7", 443},
}

const (
	udpBurstPackets = 16
	udpBurstGap     = 60 * time.Millisecond
	udpBurstWait    = 1500 * time.Millisecond
)

func buildSTUNRequest(id []byte) []byte {
	pkt := make([]byte, 20)
	binary.BigEndian.PutUint16(pkt[0:2], 1)
	binary.BigEndian.PutUint32(pkt[4:8], 0x2112A442)
	copy(pkt[8:20], id)
	return pkt
}

func buildVersionProbe(id []byte) []byte {
	pkt := make([]byte, 1200)
	pkt[0] = 0xC0
	binary.BigEndian.PutUint32(pkt[1:5], 0x1a2a3a4a)
	pkt[5] = byte(len(id))
	copy(pkt[6:], id)
	pkt[6+len(id)] = byte(len(id))
	copy(pkt[7+len(id):], id)
	return pkt
}

func udpReplyID(kind string, pkt []byte, idLen int) string {
	if kind == UDPKindSmall {
		if len(pkt) >= 20 {
			return string(pkt[8:20])
		}
		return ""
	}
	if len(pkt) >= 6+idLen && pkt[0]&0x80 != 0 && int(pkt[5]) == idLen {
		return string(pkt[6 : 6+idLen])
	}
	return ""
}

func measureUDP(ctx context.Context, pn *ProbeNet, t udpTarget, count int, gap, wait time.Duration) UDPHealth {
	res := UDPHealth{Target: t.name, Kind: t.kind, IP: t.ip, Port: t.port, Sent: count, LossPct: 100}
	conn, err := pn.DialUDP(ctx, t.ip, t.port, time.Duration(count)*gap+wait+time.Second, true)
	if err != nil {
		res.Err = CompactNetErr(err)
		return res
	}
	defer conn.Close()
	ids := make([]string, count)
	sentAt := make([]time.Time, count)
	pkts := make([][]byte, count)
	for i := range ids {
		id := make([]byte, 12)
		_, _ = rand.Read(id)
		ids[i] = string(id)
		if t.kind == UDPKindSmall {
			pkts[i] = buildSTUNRequest(id)
		} else {
			pkts[i] = buildVersionProbe(id)
		}
	}
	res.PacketBytes = len(pkts[0])

	var mu sync.Mutex
	rtts := make(map[string]float64, count)
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 2048)
		for {
			n, rErr := conn.Read(buf)
			if rErr != nil {
				if ctx.Err() == nil && isConnRefusedErr(rErr) {
					continue
				}
				return
			}
			now := time.Now()
			id := udpReplyID(t.kind, buf[:n], 12)
			mu.Lock()
			for i := range ids {
				if ids[i] == id && !sentAt[i].IsZero() {
					if _, dup := rtts[id]; !dup {
						rtts[id] = float64(now.Sub(sentAt[i]).Microseconds()) / 1000.0
					}
					break
				}
			}
			mu.Unlock()
		}
	}()
	for i := range pkts {
		if ctx.Err() != nil {
			break
		}
		mu.Lock()
		sentAt[i] = time.Now()
		mu.Unlock()
		if _, wErr := conn.Write(pkts[i]); wErr != nil {
			res.Err = CompactNetErr(wErr)
		}
		time.Sleep(gap)
	}
	_ = conn.SetReadDeadline(time.Now().Add(wait))
	<-done

	var pattern strings.Builder
	var samples []float64
	for i := range ids {
		if v, ok := rtts[ids[i]]; ok {
			pattern.WriteByte('1')
			samples = append(samples, v)
		} else {
			pattern.WriteByte('0')
		}
	}
	res.Pattern = pattern.String()
	res.Received = len(samples)
	res.LossPct = round2(100 * float64(count-len(samples)) / float64(count))
	res.MedianMs = medianFloat64(samples)
	return res
}

func runUDPHealth(ctx context.Context, pn *ProbeNet, targets []udpTarget) []UDPHealth {
	out := make([]UDPHealth, len(targets))
	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Add(1)
		go func(i int, t udpTarget) {
			defer wg.Done()
			out[i] = measureUDP(ctx, pn, t, udpBurstPackets, udpBurstGap, udpBurstWait)
		}(i, t)
	}
	wg.Wait()
	return out
}

func patternStopsMidway(pattern string) bool {
	last := strings.LastIndexByte(pattern, '1')
	if last < 2 || len(pattern)-1-last < 5 {
		return false
	}
	return strings.Count(pattern[:last+1], "1")*10 >= (last+1)*8
}
