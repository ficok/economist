package httpx

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"regexp"
	"runtime"
	"strings"
	"time"

	"api/internal/logging"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const (
	requestIDHeader = "X-Request-ID"
	clientIDHeader  = "X-Client-ID"
)

var correlationID = regexp.MustCompile(`^[0-9a-f]{32}$`)

func AccessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get(requestIDHeader)
		if !correlationID.MatchString(requestID) {
			requestID = newCorrelationID()
		}
		clientID := r.Header.Get(clientIDHeader)
		if !correlationID.MatchString(clientID) {
			clientID = ""
		}

		ctx := logging.WithRequest(r.Context(), requestID, clientID)
		w.Header().Set(requestIDHeader, requestID)
		writer := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		start := time.Now()

		defer func() {
			recovered := recover()
			if recovered == http.ErrAbortHandler {
				logging.Event(ctx, slog.LevelWarn, "http.handler", "request", "aborted",
					slog.Int64("duration_ms", time.Since(start).Milliseconds()))
				panic(recovered)
			}
			if recovered != nil {
				logging.Event(ctx, slog.LevelError, "http.handler", "panic", "failed",
					slog.String("stack", stackFrames()))
				if writer.Status() < http.StatusOK {
					http.Error(writer, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				}
			}

			status := writer.Status()
			if status == 0 {
				status = http.StatusOK
			}
			level, outcome := slog.LevelInfo, "ok"
			switch {
			case recovered != nil || status >= http.StatusInternalServerError:
				level, outcome = slog.LevelError, "failed"
			case status >= http.StatusBadRequest:
				level, outcome = slog.LevelWarn, "rejected"
			}

			route := "(unmatched)"
			if routeContext := chi.RouteContext(ctx); routeContext != nil {
				if pattern := routeContext.RoutePattern(); pattern != "" {
					route = pattern
				}
			}
			logging.Event(ctx, level, "http.handler", "request", outcome,
				slog.String("method", r.Method), slog.String("route", route), slog.Int("status", status),
				slog.Int64("duration_ms", time.Since(start).Milliseconds()))
		}()

		next.ServeHTTP(writer, r.WithContext(ctx))
	})
}

func newCorrelationID() string {
	var id [16]byte
	_, _ = rand.Read(id[:])
	return hex.EncodeToString(id[:])
}

func stackFrames() string {
	var pcs [24]uintptr
	frames := runtime.CallersFrames(pcs[:runtime.Callers(3, pcs[:])])
	var stack strings.Builder
	for {
		frame, more := frames.Next()
		stack.WriteString(frame.Function)
		if !more {
			return stack.String()
		}
		stack.WriteByte('\n')
	}
}
