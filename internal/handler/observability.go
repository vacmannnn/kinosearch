package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type responseRecorder struct {
	http.ResponseWriter
	status      int
	bytes       int
	wroteHeader bool
}

type requestMetric struct {
	count       int64
	durationSum float64
	bytesSum    int64
}

type metricsStore struct {
	mu       sync.Mutex
	requests map[string]requestMetric
}

var httpMetrics = metricsStore{
	requests: make(map[string]requestMetric),
}

func (h *Handler) observeRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &responseRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(recorder, r)

		duration := time.Since(start)
		route := routePattern(r.URL.Path)
		httpMetrics.observe(r.Method, route, recorder.status, duration, recorder.bytes)

		h.logger.Info("http request",
			"method", r.Method,
			"path", r.URL.Path,
			"route", route,
			"status", recorder.status,
			"duration_ms", float64(duration.Microseconds())/1000,
			"bytes", recorder.bytes,
			"remote_addr", r.RemoteAddr,
			"user_agent", r.UserAgent(),
		)
	})
}

func (r *responseRecorder) WriteHeader(status int) {
	if r.wroteHeader {
		return
	}

	r.status = status
	r.wroteHeader = true
	r.ResponseWriter.WriteHeader(status)
}

func (r *responseRecorder) Write(data []byte) (int, error) {
	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}

	written, err := r.ResponseWriter.Write(data)
	r.bytes += written
	return written, err
}

func (m *metricsStore) observe(method, route string, status int, duration time.Duration, bytes int) {
	key := metricKey(method, route, status)

	m.mu.Lock()
	defer m.mu.Unlock()

	metric := m.requests[key]
	metric.count++
	metric.durationSum += duration.Seconds()
	metric.bytesSum += int64(bytes)
	m.requests[key] = metric
}

func (h *Handler) metrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")

	httpMetrics.mu.Lock()
	defer httpMetrics.mu.Unlock()

	fmt.Fprintln(w, "# HELP http_requests_total Total number of HTTP requests.")
	fmt.Fprintln(w, "# TYPE http_requests_total counter")
	for key, metric := range httpMetrics.requests {
		method, route, status := splitMetricKey(key)
		fmt.Fprintf(w, "http_requests_total{method=%q,route=%q,status=%q} %d\n",
			method, route, status, metric.count)
	}

	fmt.Fprintln(w, "# HELP http_request_duration_seconds Total request duration in seconds.")
	fmt.Fprintln(w, "# TYPE http_request_duration_seconds summary")
	for key, metric := range httpMetrics.requests {
		method, route, status := splitMetricKey(key)
		fmt.Fprintf(w, "http_request_duration_seconds_sum{method=%q,route=%q,status=%q} %.6f\n",
			method, route, status, metric.durationSum)
		fmt.Fprintf(w, "http_request_duration_seconds_count{method=%q,route=%q,status=%q} %d\n",
			method, route, status, metric.count)
	}

	fmt.Fprintln(w, "# HELP http_response_size_bytes Total response size in bytes.")
	fmt.Fprintln(w, "# TYPE http_response_size_bytes summary")
	for key, metric := range httpMetrics.requests {
		method, route, status := splitMetricKey(key)
		fmt.Fprintf(w, "http_response_size_bytes_sum{method=%q,route=%q,status=%q} %d\n",
			method, route, status, metric.bytesSum)
		fmt.Fprintf(w, "http_response_size_bytes_count{method=%q,route=%q,status=%q} %d\n",
			method, route, status, metric.count)
	}
}

func routePattern(path string) string {
	switch {
	case path == "/metrics":
		return "/metrics"
	case path == "/secret-last-comic":
		return "/secret-last-comic"
	case strings.HasPrefix(path, "/swagger/"):
		return "/swagger/"
	case strings.HasSuffix(path, "/info.0.json"):
		return "/{id}/info.0.json"
	default:
		return "not_found"
	}
}

func metricKey(method, route string, status int) string {
	return method + "\x00" + route + "\x00" + strconv.Itoa(status)
}

func splitMetricKey(key string) (string, string, string) {
	parts := strings.Split(key, "\x00")
	if len(parts) != 3 {
		return "unknown", "unknown", "unknown"
	}

	return parts[0], parts[1], parts[2]
}
