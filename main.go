package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"math"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

//go:embed web/*
var webFS embed.FS

func main() {
	cfg := loadConfig()

	store, err := OpenStore(cfg.DataDir)
	if err != nil {
		slog.Error("open store", "err", err)
		os.Exit(1)
	}
	defer store.Close()

	h := &handler{store: store, hub: newHub(), cfg: cfg}
	h.reap("startup")

	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		slog.Error("embed web", "err", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"ok": "1"})
	})
	mux.HandleFunc("GET /api/config", h.config)
	mux.HandleFunc("GET /api/storage", h.storage)
	mux.HandleFunc("GET /api/ws", h.ws)
	mux.HandleFunc("GET /api/items", h.list)
	mux.HandleFunc("POST /api/items", h.create)
	mux.HandleFunc("GET /api/items/{id}", h.get)
	mux.HandleFunc("DELETE /api/items/{id}", h.delete)
	mux.HandleFunc("GET /api/items/{id}/file", h.file)
	mux.Handle("GET /", http.FileServer(http.FS(sub)))

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           withRecover(mux),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				h.reap("tick")
			}
		}
	}()

	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(c)
	}()

	used, _ := store.DiskUsage()
	slog.Info("listening",
		"addr", cfg.Addr(),
		"data", abs(cfg.DataDir),
		"data_quota", cfg.DataQuota,
		"data_used", used,
		"text_limit", cfg.TextLimit,
		"file_expire", cfg.FileExpire,
		"file_limit", cfg.FileLimit,
		"version", Version,
	)
	for _, u := range cfg.listenURLs() {
		slog.Info("open", "url", u)
	}
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
}

type handler struct {
	store *Store
	hub   *Hub
	cfg   Config
}

func (h *handler) config(w http.ResponseWriter, _ *http.Request) {
	out := h.cfg.Public()
	out["storage"] = h.storageInfo()
	writeJSON(w, http.StatusOK, out)
}

func (h *handler) storage(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.storageInfo())
}

func (h *handler) storageInfo() map[string]any {
	used, err := h.store.DiskUsage()
	if err != nil {
		used = 0
	}
	quota := h.cfg.DataQuota
	pct := 0.0
	if quota > 0 {
		pct = float64(used) * 100 / float64(quota)
		if pct > 100 {
			pct = 100
		}
	}
	return map[string]any{
		"quota":   quota,
		"used":    used,
		"percent": math.Round(pct*10) / 10,
	}
}

func (h *handler) publishStorage() {
	h.hub.Broadcast("storage", h.storageInfo())
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items, err := h.store.List(q.Get("kind"), q.Get("sort"), q.Get("q"))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "读取列表失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	it, err := h.store.Get(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "读取失败")
		return
	}
	if it == nil {
		writeErr(w, http.StatusNotFound, "不存在或已过期")
		return
	}
	writeJSON(w, http.StatusOK, it)
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	maxBody := h.cfg.FileLimit*5 + 1<<20
	if maxBody < h.cfg.FileLimit+1<<20 {
		maxBody = h.cfg.FileLimit + 1<<20
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	mem := h.cfg.FileChunk
	if mem < 1<<20 {
		mem = 1 << 20
	}
	if err := r.ParseMultipartForm(mem); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeErr(w, http.StatusRequestEntityTooLarge, "体积超出限制")
			return
		}
		writeErr(w, http.StatusBadRequest, "无法解析上传内容")
		return
	}

	expireDays := h.cfg.FileExpire
	if days, err := strconv.Atoi(r.FormValue("expire_days")); err == nil && days >= 1 {
		expireDays = days
	}

	text := strings.TrimSpace(r.FormValue("text"))
	var created []*Item
	if text != "" {
		if runeLen(text) > h.cfg.TextLimit {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("文本长度不能超过 %d 字", h.cfg.TextLimit))
			return
		}
		it, err := h.store.CreateText(text, expireDays)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "保存文本失败")
			return
		}
		created = append(created, it)
	}
	if r.MultipartForm != nil {
		for _, fh := range r.MultipartForm.File["files"] {
			if fh.Size == 0 {
				writeErr(w, http.StatusBadRequest, "不能发送空文件")
				return
			}
			if fh.Size > h.cfg.FileLimit {
				writeErr(w, http.StatusRequestEntityTooLarge, fh.Filename+" 超出大小限制（"+fmtSize(h.cfg.FileLimit)+"）")
				return
			}
			f, err := fh.Open()
			if err != nil {
				writeErr(w, http.StatusBadRequest, "读取文件失败")
				return
			}
			name := filepath.Base(fh.Filename)
			if name == "." || name == string(filepath.Separator) || name == "" {
				name = "unnamed"
			}
			mime := fh.Header.Get("Content-Type")
			it, err := h.store.CreateFile(name, mime, expireDays, f, fh.Size)
			f.Close()
			if err != nil {
				writeErr(w, http.StatusInternalServerError, "保存文件失败")
				return
			}
			created = append(created, it)
		}
	}
	if len(created) == 0 {
		writeErr(w, http.StatusBadRequest, "写点内容，或加一个文件")
		return
	}
	for _, it := range created {
		h.hub.Broadcast("receive", it)
	}
	h.reap("upload")
	h.publishStorage()
	writeJSON(w, http.StatusCreated, map[string]any{"items": created})
}

func (h *handler) reap(reason string) {
	ids, err := h.store.Cleanup(h.cfg.DataQuota)
	if err != nil {
		slog.Error("cleanup", "err", err, "reason", reason)
		return
	}
	for _, id := range ids {
		h.hub.Broadcast("revoke", map[string]string{"id": id})
	}
	if len(ids) > 0 {
		slog.Info("cleaned expired", "n", len(ids), "reason", reason)
		h.publishStorage()
	}
}

func (h *handler) delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ok, err := h.store.Delete(id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "删除失败")
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "不存在")
		return
	}
	h.hub.Broadcast("revoke", map[string]string{"id": id})
	h.publishStorage()
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) file(w http.ResponseWriter, r *http.Request) {
	it, err := h.store.Get(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "读取失败")
		return
	}
	if it == nil || it.Kind == "text" {
		writeErr(w, http.StatusNotFound, "不存在或已过期")
		return
	}
	path := h.store.filePath(it.ID)
	mime := it.Mime
	inline := strings.HasPrefix(mime, "image/") && mime != "image/svg+xml"
	if mime == "" || mime == "text/html" || mime == "image/svg+xml" || mime == "application/xhtml+xml" {
		mime = "application/octet-stream"
		inline = false
	}
	disp := "attachment"
	if inline {
		disp = "inline"
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition", disp+"; filename*=UTF-8''"+percentEncode(it.Filename))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeFile(w, r, path)
}

func percentEncode(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.' || c == '-' || c == '_' {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func withRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("panic", "err", rec)
				writeErr(w, http.StatusInternalServerError, "服务器出错")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func abs(p string) string {
	a, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return a
}
