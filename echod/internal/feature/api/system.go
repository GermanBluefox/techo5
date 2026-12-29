package api

import (
	"context"
	"strings"
	"sync"

	esphome "github.com/ygelfand/go-esphome-device"
	"github.com/ygelfand/go-esphome-device/api"
	"google.golang.org/protobuf/proto"
)

// The home systems the device can be connected to, by the names the screen and the setup page say.
// ioBroker speaks the same API as Home Assistant does, so the connection is the same; only what the
// client says it is in its hello tells them apart.
const (
	HomeAssistant = "Home Assistant"
	IoBroker      = "ioBroker"
)

// systemOf is the home system a client that introduces itself as info is: "ioBroker.assistant" is
// ioBroker. Anything else is taken for Home Assistant ("Home Assistant 2026.12.1"), as every client was.
func systemOf(info string) string {
	if strings.Contains(strings.ToLower(info), "iobroker") {
		return IoBroker
	}
	return HomeAssistant
}

// systems follows which home systems are connected: the connections that asked for the states, which a
// log viewer or a scanner does not.
type systems struct {
	mu    sync.Mutex
	conns map[*esphome.Conn]string
	last  string // the one connected last, for saying what is gone; empty when none was since start
}

func newSystems() *systems { return &systems{conns: map[*esphome.Conn]string{}} }

func (s *systems) Handle(_ context.Context, c *esphome.Conn, msg proto.Message) error {
	if _, ok := msg.(*api.SubscribeStatesRequest); ok {
		s.joined(c, systemOf(c.ClientInfo()))
	}
	return nil
}

func (s *systems) joined(c *esphome.Conn, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.conns[c], s.last = name, name
}

// ConnClosed forgets a connection that has gone, and keeps its name as the last one there.
func (s *systems) ConnClosed(c *esphome.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if name, ok := s.conns[c]; ok {
		s.last = name
		delete(s.conns, c)
	}
}

// names is each system connected now, once, Home Assistant first; with none, the one connected last, and
// Home Assistant when none was since start. So it always has one to name.
func (s *systems) names() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, name := range []string{HomeAssistant, IoBroker} {
		for _, have := range s.conns {
			if have == name {
				out = append(out, name)
				break
			}
		}
	}
	switch {
	case len(out) > 0:
		return out
	case s.last != "":
		return []string{s.last}
	}
	return []string{HomeAssistant}
}

// Systems is the names of the home systems connected now, or of the one to name when none is
// (systems.names). It is never empty: Connected says whether anything is there.
func (a *API) Systems() []string { return a.systems.names() }
