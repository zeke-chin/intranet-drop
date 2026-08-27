package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type DeviceInfo struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Device  string `json:"device"`
	OS      string `json:"os"`
	Browser string `json:"browser"`
}

type wsEnvelope struct {
	Event string `json:"event"`
	Data  any    `json:"data"`
}

type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	send   chan []byte
	device DeviceInfo
}

type Hub struct {
	mu      sync.Mutex
	clients map[*Client]struct{}
}

func newHub() *Hub {
	return &Hub{clients: make(map[*Client]struct{})}
}

func (h *Hub) snapshot() []DeviceInfo {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]DeviceInfo, 0, len(h.clients))
	for c := range h.clients {
		out = append(out, c.device)
	}
	return out
}

func (h *Hub) add(c *Client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
}

func (h *Hub) remove(c *Client) {
	h.mu.Lock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.send)
	}
	h.mu.Unlock()
}

func (h *Hub) Broadcast(event string, data any) {
	msg, err := json.Marshal(wsEnvelope{Event: event, Data: data})
	if err != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		select {
		case c.send <- msg:
		default:
		}
	}
}

func (c *Client) emit(event string, data any) {
	msg, err := json.Marshal(wsEnvelope{Event: event, Data: data})
	if err != nil {
		return
	}
	select {
	case c.send <- msg:
	default:
	}
}

func (c *Client) writePump() {
	ping := time.NewTicker(30 * time.Second)
	defer func() {
		ping.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ping.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) readPump() {
	defer func() {
		c.hub.remove(c)
		c.hub.Broadcast("disconnect", map[string]string{"id": c.device.ID})
		c.conn.Close()
	}()
	c.conn.SetReadLimit(1024)
	_ = c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})
	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			return
		}
		_ = c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func parseDevice(ua string) DeviceInfo {
	info := DeviceInfo{
		Type:    "desktop",
		OS:      "Unknown",
		Browser: "Unknown",
	}
	l := strings.ToLower(ua)

	switch {
	case strings.Contains(l, "ipad") || (strings.Contains(l, "android") && !strings.Contains(l, "mobile")) || strings.Contains(l, "tablet"):
		info.Type = "tablet"
	case strings.Contains(l, "mobi") || strings.Contains(l, "iphone") || strings.Contains(l, "android"):
		info.Type = "smartphone"
	}

	switch {
	case strings.Contains(l, "windows"):
		info.OS = "Windows"
		if v := strings.TrimSpace(uaVersion(ua, "Windows NT ")); v != "" {
			if i := strings.IndexByte(v, '.'); i > 0 {
				v = v[:i]
			}
			info.OS = "Windows " + v
		}
	case strings.Contains(l, "iphone") || strings.Contains(l, "ipad") || strings.Contains(l, "ios"):
		info.OS = "iOS"
		if strings.Contains(l, "ipad") {
			info.Type = "tablet"
		} else if strings.Contains(l, "iphone") {
			info.Type = "smartphone"
		}
	case strings.Contains(l, "android"):
		info.OS = "Android" + uaVersion(ua, "Android ")
	case strings.Contains(l, "mac os") || strings.Contains(l, "macos"):
		info.OS = "Mac"
	case strings.Contains(l, "linux"):
		info.OS = "GNU/Linux"
	}

	switch {
	case strings.Contains(l, "edg/"):
		info.Browser = "Edge" + uaVersion(ua, "Edg/")
	case strings.Contains(l, "opr/") || strings.Contains(l, "opera"):
		info.Browser = "Opera"
	case strings.Contains(l, "firefox/") || strings.Contains(l, "fxios/"):
		info.Browser = "Firefox" + uaVersion(ua, "Firefox/")
	case strings.Contains(l, "crios/") || strings.Contains(l, "chrome/"):
		info.Browser = "Chrome" + uaVersion(ua, "Chrome/")
		if strings.Contains(l, "crios/") {
			info.Browser = "Chrome" + uaVersion(ua, "CriOS/")
		}
	case strings.Contains(l, "safari/"):
		info.Browser = "Safari" + uaVersion(ua, "Version/")
	}

	return info
}

func uaVersion(ua, key string) string {
	i := strings.Index(ua, key)
	if i < 0 {
		return ""
	}
	rest := ua[i+len(key):]
	n := 0
	for n < len(rest) {
		c := rest[n]
		if (c >= '0' && c <= '9') || c == '.' || c == '_' {
			n++
			continue
		}
		break
	}
	if n == 0 {
		return ""
	}
	v := strings.ReplaceAll(rest[:n], "_", ".")
	if i := strings.IndexByte(v, '.'); i > 0 {
		if j := strings.IndexByte(v[i+1:], '.'); j >= 0 {
			v = v[:i+1+j]
		}
	}
	return " " + v
}

func (h *handler) ws(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Warn("ws upgrade", "err", err)
		return
	}

	dev := parseDevice(r.UserAgent())
	dev.ID = newID()

	c := &Client{
		hub:    h.hub,
		conn:   conn,
		send:   make(chan []byte, 32),
		device: dev,
	}

	others := h.hub.snapshot()
	h.hub.add(c)
	go c.writePump()
	go c.readPump()

	c.emit("config", h.cfg.Public())
	for _, d := range others {
		c.emit("connect", d)
	}
	h.hub.Broadcast("connect", c.device)

	items, err := h.store.List("", "created", "")
	if err != nil {
		slog.Error("ws list", "err", err)
		items = nil
	}
	c.emit("receiveMulti", items)
	c.emit("storage", h.storageInfo())
}
