package observability

import (
	"crypto/subtle"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net"
	"net/http"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"

	"hercules/backend/internal/shared/response"
)

// DBPoolSnapshot recull les estadístiques del pool PostgreSQL (pgxpool).
type DBPoolSnapshot struct {
	AcquiredConns        int32 `json:"acquired_conns"`
	IdleConns            int32 `json:"idle_conns"`
	TotalConns           int32 `json:"total_conns"`
	MaxConns             int32 `json:"max_conns"`
	AcquireCount         int64 `json:"acquire_count"`
	EmptyAcquireCount    int64 `json:"empty_acquire_count"`
	CanceledAcquireCount int64 `json:"canceled_acquire_count"`
}

// WorkerPoolSnapshot recull l'estat del worker pool de tasques asíncrones.
type WorkerPoolSnapshot struct {
	Queued    int   `json:"queued"`
	Capacity  int   `json:"capacity"`
	Submitted int64 `json:"submitted"`
	Fallbacks int64 `json:"fallbacks"`
	Panics    int64 `json:"panics"`
}

type routeMetricKey struct {
	method      string
	route       string
	statusClass string
}

type routeAgg struct {
	route     string
	method    string
	requests  int64
	errors5xx int64
}

var durationBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}

// Registry acumula mètriques RED HTTP, runtime Go, pgxpool i WorkerPool en memòria
// sense dependències externes.
type Registry struct {
	service   string
	env       string
	startedAt time.Time

	inFlight atomic.Int64

	mu                 sync.Mutex
	requestsTotal      map[routeMetricKey]int64
	durationBucketCnt  []int64
	durationCount      int64
	durationSumSeconds float64
	dbPoolProvider     func() DBPoolSnapshot
	workerPoolProvider func() WorkerPoolSnapshot
}

// NewRegistry crea un nou registre de mètriques en memòria.
func NewRegistry(service, env string) *Registry {
	return &Registry{
		service:           service,
		env:               env,
		startedAt:         time.Now(),
		requestsTotal:     make(map[routeMetricKey]int64),
		durationBucketCnt: make([]int64, len(durationBuckets)+1), // +Inf al final
	}
}

func (r *Registry) SetDBPoolProvider(fn func() DBPoolSnapshot) {
	r.mu.Lock()
	r.dbPoolProvider = fn
	r.mu.Unlock()
}

func (r *Registry) SetWorkerPoolProvider(fn func() WorkerPoolSnapshot) {
	r.mu.Lock()
	r.workerPoolProvider = fn
	r.mu.Unlock()
}

func (r *Registry) UptimeSeconds() float64 {
	return math.Round(time.Since(r.startedAt).Seconds()*100) / 100
}

func statusClassOf(status int) string {
	switch {
	case status >= 500:
		return "5xx"
	case status >= 400:
		return "4xx"
	case status >= 300:
		return "3xx"
	default:
		return "2xx"
	}
}

func isMetricsPath(path string) bool {
	return path == "/metrics" || path == "/api/metrics"
}

func isQuietAccessLogPath(path string) bool {
	return path == "/health" || path == "/api/health" || path == "/metrics" || path == "/api/metrics"
}

func (r *Registry) recordRequest(method, route string, status int, dur time.Duration) {
	if route == "" {
		route = "unmatched"
	}
	sc := statusClassOf(status)
	secs := dur.Seconds()

	r.mu.Lock()
	r.requestsTotal[routeMetricKey{method: method, route: route, statusClass: sc}]++
	r.durationCount++
	r.durationSumSeconds += secs
	for i, bound := range durationBuckets {
		if secs <= bound {
			r.durationBucketCnt[i]++
		}
	}
	r.durationBucketCnt[len(durationBuckets)]++
	r.mu.Unlock()
}

// GinRecovery recupera panics, emet un log estructurat slog amb request_id i retorna un 500 estàndard.
func GinRecovery(logger *slog.Logger) gin.HandlerFunc {
	if logger == nil {
		logger = slog.Default()
	}
	return gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered any) {
		reqID := c.GetString("request_id")
		if reqID == "" {
			reqID = "-"
		}
		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		logger.Error("http_panic",
			slog.String("request_id", reqID),
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.String("route", route),
			slog.Any("panic", recovered),
		)
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred")
		c.Abort()
	})
}

// GinMiddleware registra mètriques HTTP RED i emet logs estructurats JSON amb slog per petició.
func (r *Registry) GinMiddleware(logger *slog.Logger) gin.HandlerFunc {
	if logger == nil {
		logger = slog.Default()
	}
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		skipMetrics := isMetricsPath(path)
		if !skipMetrics {
			r.inFlight.Add(1)
			defer r.inFlight.Add(-1)
		}

		start := time.Now()
		c.Next()
		dur := time.Since(start)

		status := c.Writer.Status()
		route := c.FullPath()
		if !skipMetrics {
			r.recordRequest(c.Request.Method, route, status, dur)
		}

		if status < 400 && isQuietAccessLogPath(path) {
			return
		}

		reqID := c.GetString("request_id")
		if reqID == "" {
			reqID = "-"
		}
		if route == "" {
			route = "unmatched"
		}
		latencyMs := math.Round(float64(dur.Microseconds())/10.0) / 100.0
		attrs := []any{
			slog.String("request_id", reqID),
			slog.String("method", c.Request.Method),
			slog.String("path", path),
			slog.String("route", route),
			slog.Int("status", status),
			slog.Float64("latency_ms", latencyMs),
			slog.Int("bytes", max(0, c.Writer.Size())),
			slog.String("client_ip", c.ClientIP()),
			slog.String("user_agent", c.Request.UserAgent()),
		}

		switch {
		case status >= 500:
			logger.Error("http_request", attrs...)
		case status >= 400:
			logger.Warn("http_request", attrs...)
		default:
			logger.Info("http_request", attrs...)
		}
	}
}

type metricsSnapshot struct {
	service       string
	env           string
	uptimeSeconds float64
	inFlight      int64
	requests      map[routeMetricKey]int64
	buckets       []int64
	durationCount int64
	durationSum   float64
	dbPool        *DBPoolSnapshot
	workerPool    *WorkerPoolSnapshot
	goroutines    int
	memAllocBytes uint64
	memSysBytes   uint64
	gcCycles      uint32
}

func (r *Registry) snapshot() metricsSnapshot {
	r.mu.Lock()
	reqs := make(map[routeMetricKey]int64, len(r.requestsTotal))
	for k, v := range r.requestsTotal {
		reqs[k] = v
	}
	buckets := make([]int64, len(r.durationBucketCnt))
	copy(buckets, r.durationBucketCnt)
	cnt := r.durationCount
	sum := r.durationSumSeconds
	dbFn := r.dbPoolProvider
	wpFn := r.workerPoolProvider
	r.mu.Unlock()

	var dbSnap *DBPoolSnapshot
	if dbFn != nil {
		v := dbFn()
		dbSnap = &v
	}
	var wpSnap *WorkerPoolSnapshot
	if wpFn != nil {
		v := wpFn()
		wpSnap = &v
	}

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	return metricsSnapshot{
		service:       r.service,
		env:           r.env,
		uptimeSeconds: r.UptimeSeconds(),
		inFlight:      r.inFlight.Load(),
		requests:      reqs,
		buckets:       buckets,
		durationCount: cnt,
		durationSum:   sum,
		dbPool:        dbSnap,
		workerPool:    wpSnap,
		goroutines:    runtime.NumGoroutine(),
		memAllocBytes: mem.Alloc,
		memSysBytes:   mem.Sys,
		gcCycles:      mem.NumGC,
	}
}

func (s metricsSnapshot) estimateP95Ms() float64 {
	if s.durationCount == 0 {
		return 0
	}
	target := float64(s.durationCount) * 0.95
	for i, bound := range durationBuckets {
		if float64(s.buckets[i]) >= target {
			return math.Round(bound*1000*100) / 100
		}
	}
	return math.Round(durationBuckets[len(durationBuckets)-1]*1000*100) / 100
}

func promEscape(v string) string {
	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, `"`, `\"`)
	v = strings.ReplaceAll(v, "\n", `\n`)
	return v
}

func (s metricsSnapshot) toPrometheus() string {
	var b strings.Builder
	writef := func(format string, args ...any) {
		_, _ = fmt.Fprintf(&b, format, args...)
	}

	writef("# HELP hercules_process_uptime_seconds Temps actiu del procés en segons.\n")
	writef("# TYPE hercules_process_uptime_seconds gauge\n")
	writef("hercules_process_uptime_seconds %.2f\n", s.uptimeSeconds)

	writef("# HELP hercules_go_goroutines Nombre de goroutines actives.\n")
	writef("# TYPE hercules_go_goroutines gauge\n")
	writef("hercules_go_goroutines %d\n", s.goroutines)

	writef("# HELP hercules_go_mem_alloc_bytes Memòria heap assignada en bytes.\n")
	writef("# TYPE hercules_go_mem_alloc_bytes gauge\n")
	writef("hercules_go_mem_alloc_bytes %d\n", s.memAllocBytes)

	writef("# HELP hercules_go_mem_sys_bytes Memòria total reservada pel runtime Go en bytes.\n")
	writef("# TYPE hercules_go_mem_sys_bytes gauge\n")
	writef("hercules_go_mem_sys_bytes %d\n", s.memSysBytes)

	writef("# HELP hercules_go_gc_cycles_total Total de cicles de garbage collection completats.\n")
	writef("# TYPE hercules_go_gc_cycles_total counter\n")
	writef("hercules_go_gc_cycles_total %d\n", s.gcCycles)

	writef("# HELP hercules_http_in_flight_requests Peticions HTTP en curs.\n")
	writef("# TYPE hercules_http_in_flight_requests gauge\n")
	writef("hercules_http_in_flight_requests %d\n", s.inFlight)

	keys := make([]routeMetricKey, 0, len(s.requests))
	for k := range s.requests {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].route != keys[j].route {
			return keys[i].route < keys[j].route
		}
		if keys[i].method != keys[j].method {
			return keys[i].method < keys[j].method
		}
		return keys[i].statusClass < keys[j].statusClass
	})

	writef("# HELP hercules_http_requests_total Total de peticions HTTP per mètode, ruta i classe d'estat.\n")
	writef("# TYPE hercules_http_requests_total counter\n")
	for _, k := range keys {
		writef("hercules_http_requests_total{method=\"%s\",route=\"%s\",status_class=\"%s\"} %d\n",
			promEscape(k.method), promEscape(k.route), promEscape(k.statusClass), s.requests[k])
	}

	writef("# HELP hercules_http_request_duration_seconds Histograma de latència HTTP en segons.\n")
	writef("# TYPE hercules_http_request_duration_seconds histogram\n")
	for i, bound := range durationBuckets {
		writef("hercules_http_request_duration_seconds_bucket{le=\"%g\"} %d\n", bound, s.buckets[i])
	}
	writef("hercules_http_request_duration_seconds_bucket{le=\"+Inf\"} %d\n", s.buckets[len(durationBuckets)])
	writef("hercules_http_request_duration_seconds_sum %.6f\n", s.durationSum)
	writef("hercules_http_request_duration_seconds_count %d\n", s.durationCount)

	if s.dbPool != nil {
		writef("# HELP hercules_db_pool_acquired_conns Connexions PostgreSQL actualment adquirides.\n")
		writef("# TYPE hercules_db_pool_acquired_conns gauge\n")
		writef("hercules_db_pool_acquired_conns %d\n", s.dbPool.AcquiredConns)
		writef("# HELP hercules_db_pool_idle_conns Connexions PostgreSQL inactives al pool.\n")
		writef("# TYPE hercules_db_pool_idle_conns gauge\n")
		writef("hercules_db_pool_idle_conns %d\n", s.dbPool.IdleConns)
		writef("# HELP hercules_db_pool_total_conns Connexions PostgreSQL totals al pool.\n")
		writef("# TYPE hercules_db_pool_total_conns gauge\n")
		writef("hercules_db_pool_total_conns %d\n", s.dbPool.TotalConns)
		writef("# HELP hercules_db_pool_max_conns Límit màxim de connexions del pool PostgreSQL.\n")
		writef("# TYPE hercules_db_pool_max_conns gauge\n")
		writef("hercules_db_pool_max_conns %d\n", s.dbPool.MaxConns)
		writef("# HELP hercules_db_pool_acquire_total Total d'adquisicions de connexió PostgreSQL.\n")
		writef("# TYPE hercules_db_pool_acquire_total counter\n")
		writef("hercules_db_pool_acquire_total %d\n", s.dbPool.AcquireCount)
		writef("# HELP hercules_db_pool_empty_acquire_total Adquisicions que han hagut d'esperar una connexió lliure.\n")
		writef("# TYPE hercules_db_pool_empty_acquire_total counter\n")
		writef("hercules_db_pool_empty_acquire_total %d\n", s.dbPool.EmptyAcquireCount)
		writef("# HELP hercules_db_pool_canceled_acquire_total Adquisicions de connexió cancel·lades.\n")
		writef("# TYPE hercules_db_pool_canceled_acquire_total counter\n")
		writef("hercules_db_pool_canceled_acquire_total %d\n", s.dbPool.CanceledAcquireCount)
	}

	if s.workerPool != nil {
		writef("# HELP hercules_worker_pool_queued Tasques pendents a la cua del worker pool.\n")
		writef("# TYPE hercules_worker_pool_queued gauge\n")
		writef("hercules_worker_pool_queued %d\n", s.workerPool.Queued)
		writef("# HELP hercules_worker_pool_capacity Capacitat màxima de la cua del worker pool.\n")
		writef("# TYPE hercules_worker_pool_capacity gauge\n")
		writef("hercules_worker_pool_capacity %d\n", s.workerPool.Capacity)
		writef("# HELP hercules_worker_pool_submitted_total Total de tasques enviades al worker pool.\n")
		writef("# TYPE hercules_worker_pool_submitted_total counter\n")
		writef("hercules_worker_pool_submitted_total %d\n", s.workerPool.Submitted)
		writef("# HELP hercules_worker_pool_fallbacks_total Execucions en fallback per cua plena.\n")
		writef("# TYPE hercules_worker_pool_fallbacks_total counter\n")
		writef("hercules_worker_pool_fallbacks_total %d\n", s.workerPool.Fallbacks)
		writef("# HELP hercules_worker_pool_panics_total Panics recuperats dins del worker pool.\n")
		writef("# TYPE hercules_worker_pool_panics_total counter\n")
		writef("hercules_worker_pool_panics_total %d\n", s.workerPool.Panics)
	}

	return b.String()
}

type routeSummaryJSON struct {
	Method    string `json:"method"`
	Route     string `json:"route"`
	Requests  int64  `json:"requests"`
	Errors5xx int64  `json:"errors_5xx"`
}

func (s metricsSnapshot) toJSONMap() gin.H {
	var total, s2, s3, s4, s5 int64
	byRoute := make(map[string]*routeAgg)
	for k, cnt := range s.requests {
		total += cnt
		switch k.statusClass {
		case "2xx":
			s2 += cnt
		case "3xx":
			s3 += cnt
		case "4xx":
			s4 += cnt
		case "5xx":
			s5 += cnt
		}
		rk := k.method + " " + k.route
		agg, ok := byRoute[rk]
		if !ok {
			agg = &routeAgg{method: k.method, route: k.route}
			byRoute[rk] = agg
		}
		agg.requests += cnt
		if k.statusClass == "5xx" {
			agg.errors5xx += cnt
		}
	}

	topRoutes := make([]routeSummaryJSON, 0, len(byRoute))
	for _, a := range byRoute {
		topRoutes = append(topRoutes, routeSummaryJSON{
			Method:    a.method,
			Route:     a.route,
			Requests:  a.requests,
			Errors5xx: a.errors5xx,
		})
	}
	sort.Slice(topRoutes, func(i, j int) bool {
		if topRoutes[i].Requests != topRoutes[j].Requests {
			return topRoutes[i].Requests > topRoutes[j].Requests
		}
		if topRoutes[i].Route != topRoutes[j].Route {
			return topRoutes[i].Route < topRoutes[j].Route
		}
		return topRoutes[i].Method < topRoutes[j].Method
	})
	if len(topRoutes) > 10 {
		topRoutes = topRoutes[:10]
	}

	avgMs := 0.0
	if s.durationCount > 0 {
		avgMs = math.Round((s.durationSum/float64(s.durationCount))*1000*100) / 100
	}

	return gin.H{
		"service":        s.service,
		"env":            s.env,
		"timestamp":      time.Now().UTC().Format(time.RFC3339),
		"uptime_seconds": s.uptimeSeconds,
		"http": gin.H{
			"total":           total,
			"status_2xx":      s2,
			"status_3xx":      s3,
			"status_4xx":      s4,
			"status_5xx":      s5,
			"in_flight":       s.inFlight,
			"avg_latency_ms":  avgMs,
			"p95_estimate_ms": s.estimateP95Ms(),
			"top_routes":      topRoutes,
		},
		"db_pool":     s.dbPool,
		"worker_pool": s.workerPool,
		"runtime": gin.H{
			"goroutines":      s.goroutines,
			"mem_alloc_bytes": s.memAllocBytes,
			"mem_sys_bytes":   s.memSysBytes,
			"gc_cycles":       s.gcCycles,
		},
	}
}

func extractMetricsToken(req *http.Request) string {
	if tok := strings.TrimSpace(req.Header.Get("X-Metrics-Token")); tok != "" {
		return tok
	}
	authz := strings.TrimSpace(req.Header.Get("Authorization"))
	if len(authz) > 7 && strings.EqualFold(authz[:7], "Bearer ") {
		return strings.TrimSpace(authz[7:])
	}
	return ""
}

func isDirectPrivateRequest(req *http.Request) bool {
	if strings.TrimSpace(req.Header.Get("X-Forwarded-For")) != "" {
		return false
	}
	host, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil {
		host = req.RemoteAddr
	}
	ip := net.ParseIP(strings.TrimSpace(host))
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || ip.IsPrivate()
}

// Handler serveix /metrics en format Prometheus (text/plain; version=0.0.4) o JSON (?format=json / Accept: application/json)
// protegit per METRICS_TOKEN (constant-time) o xarxa interna directa si el token no està definit.
func (r *Registry) Handler(metricsToken string) gin.HandlerFunc {
	expected := strings.TrimSpace(metricsToken)

	return func(c *gin.Context) {
		if expected != "" {
			got := extractMetricsToken(c.Request)
			if subtle.ConstantTimeCompare([]byte(got), []byte(expected)) != 1 {
				response.Error(c, http.StatusUnauthorized, "METRICS_UNAUTHORIZED", "Invalid or missing metrics token")
				return
			}
		} else if !isDirectPrivateRequest(c.Request) {
			response.Error(c, http.StatusForbidden, "METRICS_FORBIDDEN", "Metrics access is restricted to internal network; configure METRICS_TOKEN for external scraping")
			return
		}

		snap := r.snapshot()
		if c.Query("format") == "json" || strings.Contains(strings.ToLower(c.GetHeader("Accept")), "application/json") {
			c.JSON(http.StatusOK, snap.toJSONMap())
			return
		}
		c.Data(http.StatusOK, "text/plain; version=0.0.4; charset=utf-8", []byte(snap.toPrometheus()))
	}
}
