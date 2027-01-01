package studio

import (
	"context"
	"errors"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
	"github.com/v7lthronyx1/filternet/pkg/history"
)

const maxMonitorEvents = 50

type MonitorState struct {
	Active      bool            `json:"active"`
	IntervalMin int             `json:"interval_min"`
	Running     bool            `json:"running"`
	Runs        int             `json:"runs"`
	LastUTC     string          `json:"last_utc,omitempty"`
	NextUTC     string          `json:"next_utc,omitempty"`
	LastError   string          `json:"last_error,omitempty"`
	Events      []history.Event `json:"events"`
}

type monitor struct {
	cancel context.CancelFunc
	state  MonitorState
	prev   *filternet.Report
}

func (s *Server) monitorSnapshot() MonitorState {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.mon.state
	st.Events = append([]history.Event{}, st.Events...)
	return st
}

func (s *Server) stopMonitor() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.mon.cancel != nil {
		s.mon.cancel()
		s.mon.cancel = nil
	}
	s.mon.state.Active = false
	s.mon.state.Running = false
	s.mon.state.NextUTC = ""
}

func (s *Server) startMonitor(intervalMin int, scan ScanSettings) {
	s.stopMonitor()
	ctx, cancel := context.WithCancel(s.baseCtx)
	s.mu.Lock()
	s.mon.cancel = cancel
	s.mon.prev = nil
	s.mon.state = MonitorState{Active: true, IntervalMin: intervalMin, Events: s.mon.state.Events}
	s.mu.Unlock()
	go s.monitorLoop(ctx, time.Duration(intervalMin)*time.Minute, scan)
}

func (s *Server) monitorLoop(ctx context.Context, every time.Duration, scan ScanSettings) {
	for {
		s.monitorOnce(ctx, scan)
		next := time.Now().Add(every)
		s.mu.Lock()
		if ctx.Err() == nil {
			s.mon.state.NextUTC = next.UTC().Format(time.RFC3339)
		}
		s.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(next)):
		}
	}
}

func (s *Server) monitorOnce(ctx context.Context, scan ScanSettings) {
	s.mu.Lock()
	if ctx.Err() == nil {
		s.mon.state.Running = true
	}
	s.mu.Unlock()
	res, err := s.runScan(ctx, scan, s.currentSettings().Lang, false, nil, nil)
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx.Err() != nil {
		return
	}
	s.mon.state.Running = false
	s.mon.state.LastError = ""
	if err != nil {
		if !errors.Is(err, errScanBusy) {
			s.mon.state.LastError = err.Error()
		}
		return
	}
	s.mon.state.Runs++
	s.mon.state.LastUTC = res.Report.GeneratedAtUTC
	if ev, ok := history.Changed(s.mon.prev, res.Report, res.JSONPath); ok {
		s.mon.state.Events = append([]history.Event{ev}, s.mon.state.Events...)
		if len(s.mon.state.Events) > maxMonitorEvents {
			s.mon.state.Events = s.mon.state.Events[:maxMonitorEvents]
		}
	}
	s.mon.prev = res.Report
}
