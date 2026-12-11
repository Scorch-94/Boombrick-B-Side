package main

import (
	"github.com/ujjwal313/boombrick/internal/devicesync"
	settingsscreen "github.com/ujjwal313/boombrick/internal/screens/settings"
)

// pcSync is Settings' Sync with PC: the sync server, while its page is open.
type pcSync struct {
	cfg devicesync.Config
	srv *devicesync.Server
}

func (p *pcSync) Start() error {
	srv, err := devicesync.Start(p.cfg)
	if err != nil {
		return err
	}
	p.srv = srv
	return nil
}

func (p *pcSync) Stop() {
	if p.srv != nil {
		p.srv.Stop()
		p.srv = nil
	}
}

func (p *pcSync) Status() settingsscreen.SyncStatus {
	if p.srv == nil {
		return settingsscreen.SyncStatus{}
	}
	st := p.srv.Status()
	return settingsscreen.SyncStatus{Addr: st.Addr, Code: st.Code, Paired: st.Paired, Busy: st.Busy, Copying: st.Copying,
		PC: st.PC, Last: st.Last, LastAt: st.LastAt, Err: st.Err, Stage: st.Stage, Done: st.Done, Total: st.Total, Feed: st.Feed}
}
