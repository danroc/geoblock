// Package main contains the main geoblock application.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/danroc/geoblock/internal/config"
	"github.com/danroc/geoblock/internal/ipinfo"
	"github.com/danroc/geoblock/internal/metrics"
	"github.com/danroc/geoblock/internal/rules"
	"github.com/danroc/geoblock/internal/server"
	"github.com/danroc/geoblock/internal/version"
)

// rfc3339Milli is the RFC3339 format with milliseconds precision.
const rfc3339Milli = "2006-01-02T15:04:05.000Z07:00"

// Auto-reload, auto-update, and shutdown intervals
const (
	autoReloadInterval = 5 * time.Second
	autoUpdateInterval = 24 * time.Hour
	maxCacheAge        = 12 * time.Hour
	shutdownTimeout    = 30 * time.Second
)

// Log levels
const (
	logLevelTrace = "trace"
	logLevelDebug = "debug"
	logLevelInfo  = "info"
	logLevelWarn  = "warn"
	logLevelError = "error"
	logLevelFatal = "fatal"
	logLevelPanic = "panic"
)

// Log formats
const (
	logFormatJSON = "json"
	logFormatText = "text"
)

// Default options
const (
	defaultCacheDir   = "/var/cache/geoblock"
	defaultConfigPath = "/etc/geoblock/config.yaml"
	defaultLogFormat  = logFormatJSON
	defaultLogLevel   = logLevelInfo
	defaultServerPort = "8080"
)

// Environment variable names
const (
	optionCacheDir   = "GEOBLOCK_CACHE_DIR"
	optionConfigPath = "GEOBLOCK_CONFIG_FILE"
	optionLogFormat  = "GEOBLOCK_LOG_FORMAT"
	optionLogLevel   = "GEOBLOCK_LOG_LEVEL"
	optionServerPort = "GEOBLOCK_PORT"
)

// envOrDefault retrieves the value of the environment variable key. If it is not set,
// it returns the fallback value.
func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// appOptions holds the application configuration from environment variables.
type appOptions struct {
	configPath string
	serverPort string
	logLevel   string
	logFormat  string
}

// loadOptions returns the application options from the environment variables.
func loadOptions() *appOptions {
	return &appOptions{
		configPath: envOrDefault(optionConfigPath, defaultConfigPath),
		serverPort: envOrDefault(optionServerPort, defaultServerPort),
		logLevel:   envOrDefault(optionLogLevel, defaultLogLevel),
		logFormat:  envOrDefault(optionLogFormat, defaultLogFormat),
	}
}

// cacheDir returns the database cache directory. Set env var to empty string to
// disable caching.
func cacheDir() string {
	if val, ok := os.LookupEnv(optionCacheDir); ok {
		return val
	}
	return defaultCacheDir
}

// cacheLogger implements ipinfo.CacheLogger using zerolog.
type cacheLogger struct{}

func (cacheLogger) Warn(msg, path string, err error) {
	log.Warn().Err(err).Str("path", path).Msg(msg)
}

// runEvery executes fn at the given interval until the context is canceled.
func runEvery(ctx context.Context, interval time.Duration, fn func()) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fn()
		}
	}
}

// updater is the interface for types that can update their databases.
type updater interface {
	Update(ctx context.Context) error
}

// updateDatabases updates the databases, retrying transient failures with
// backoff.
func updateDatabases(ctx context.Context, resolver updater, policy retryPolicy) error {
	return retryWithBackoff(ctx, policy, resolver.Update, warnRetry)
}

// updateAndLog updates the databases and logs the outcome.
func updateAndLog(ctx context.Context, resolver updater, policy retryPolicy) {
	if err := updateDatabases(ctx, resolver, policy); err != nil {
		log.Error().Err(err).Msg("Cannot update databases")
	} else {
		log.Info().Msg("Databases updated")
	}
}

// autoUpdate updates the databases at regular intervals, retrying transient
// failures with backoff. The previously loaded databases keep serving while an
// update is in progress or failing.
func autoUpdate(ctx context.Context, resolver updater) {
	autoUpdateWithInterval(ctx, resolver, autoUpdateInterval, defaultRetryPolicy)
}

// autoUpdateWithInterval is autoUpdate with injectable interval and policy for
// testing.
func autoUpdateWithInterval(
	ctx context.Context,
	resolver updater,
	interval time.Duration,
	policy retryPolicy,
) {
	runEvery(ctx, interval, func() {
		updateAndLog(ctx, resolver, policy)
	})
}

// warnRetry logs a failed database update attempt and the backoff delay before
// the next retry.
func warnRetry(err error, delay time.Duration) {
	log.Warn().Err(err).Dur("delay", delay).Msg("Cannot update databases, retrying")
}

// loadConfig reads the configuration file from the given path and returns it.
func loadConfig(path string) (*config.Configuration, error) {
	file, err := os.ReadFile(path) // #nosec G304
	if err != nil {
		return nil, err
	}
	return config.ReadConfig(bytes.NewReader(file))
}

// configUpdater is the interface for types that can update their configuration.
type configUpdater interface {
	UpdateConfig(config *config.AccessControl)
}

// configReloader watches a config file for changes.
type configReloader struct {
	path     string
	prevStat os.FileInfo

	// Swappable for testing
	stat func(string) (os.FileInfo, error)
	load func(string) (*config.Configuration, error)
}

// newConfigReloader creates a config reloader for the given path.
func newConfigReloader(path string) (*configReloader, error) {
	stat, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	return &configReloader{
		path:     path,
		prevStat: stat,
		stat:     os.Stat,
		load:     loadConfig,
	}, nil
}

// hasChanged returns true if the file metadata differs from the previous stat.
func (r *configReloader) hasChanged(stat os.FileInfo) bool {
	var (
		sizeChanged    = r.prevStat.Size() != stat.Size()
		modTimeChanged = !r.prevStat.ModTime().Equal(stat.ModTime())
	)
	return sizeChanged || modTimeChanged
}

// reloadIfChanged checks if the config file changed and updates the engine if so.
// Returns (reloaded, rulesCount, error).
func (r *configReloader) reloadIfChanged(engine configUpdater) (bool, int, error) {
	stat, err := r.stat(r.path)
	if err != nil {
		return false, 0, fmt.Errorf("stat config file: %w", err)
	}

	if !r.hasChanged(stat) {
		return false, 0, nil
	}

	cfg, err := r.load(r.path)
	if err != nil {
		return false, 0, fmt.Errorf("load config file: %w", err)
	}

	engine.UpdateConfig(&cfg.AccessControl)

	// Update prevStat only after successful reload
	r.prevStat = stat
	return true, len(cfg.AccessControl.Rules), nil
}

// configReloadCollector collects metrics for config reloads.
type configReloadCollector interface {
	RecordConfigReload(success bool, rulesCount int)
}

// autoReload watches the configuration file for changes and updates the engine when it
// happens. It stops when the context is canceled.
func autoReload(
	ctx context.Context,
	engine configUpdater,
	path string,
	collector configReloadCollector,
) {
	reloader, err := newConfigReloader(path)
	if err != nil {
		log.Error().Err(err).Str("path", path).Msg("Cannot watch configuration file")
		return
	}

	runEvery(ctx, autoReloadInterval, func() {
		reloaded, rulesCount, err := reloader.reloadIfChanged(engine)
		if err != nil {
			log.Error().Err(err).Str("path", path).Msg("Cannot reload configuration")
			collector.RecordConfigReload(false, 0)
			return
		}
		if reloaded {
			log.Info().Msg("Configuration reloaded")
			collector.RecordConfigReload(true, rulesCount)
		}
	})
}

// shutdowner is the interface for types that can be shut down.
type shutdowner interface {
	Shutdown(context.Context) error
}

// stopServer waits for the context to be canceled and then shuts down the server.
func stopServer(ctx context.Context, srv shutdowner) {
	<-ctx.Done()
	log.Info().Msg("Shutting down server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("Server shutdown error")
	}
}

// parseLogLevel parses the log level from string to zerolog.Level. It defaults to info
// level if the provided level is invalid.
func parseLogLevel(level string) (zerolog.Level, error) {
	switch level {
	case logLevelTrace:
		return zerolog.TraceLevel, nil
	case logLevelDebug:
		return zerolog.DebugLevel, nil
	case logLevelInfo:
		return zerolog.InfoLevel, nil
	case logLevelWarn:
		return zerolog.WarnLevel, nil
	case logLevelError:
		return zerolog.ErrorLevel, nil
	case logLevelFatal:
		return zerolog.FatalLevel, nil
	case logLevelPanic:
		return zerolog.PanicLevel, nil
	default:
		return zerolog.InfoLevel, errors.New("invalid log level")
	}
}

// configureLogger configures the logger with the given log format and level.
func configureLogger(logFormat, level string) {
	// Configure log format before emitting any log messages.
	switch logFormat {
	case logFormatJSON:
		zerolog.TimeFieldFormat = rfc3339Milli
	case logFormatText:
		log.Logger = log.Output(
			zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339},
		)
	default:
		log.Logger = log.Output(
			zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339},
		)
		log.Warn().Str("format", logFormat).Msg("Invalid log format")
	}

	// If the log level is invalid, default to info level.
	if parsedLevel, err := parseLogLevel(level); err != nil {
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
		log.Warn().Str("level", level).Msg("Invalid log level")
	} else {
		zerolog.SetGlobalLevel(parsedLevel)
	}
}

func main() {
	options := loadOptions()
	configureLogger(options.logFormat, options.logLevel)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	log.Info().
		Str("version", version.Version).
		Str("commit", version.Commit).
		Msg("Starting Geoblock")
	log.Info().Msg("Loading configuration file")
	cfg, err := loadConfig(options.configPath)
	if err != nil {
		log.Fatal().Err(err).Str("path", options.configPath).Msg(
			"Cannot read configuration file",
		)
	}

	collector := metrics.NewCollector()
	collector.RecordConfigReload(true, len(cfg.AccessControl.Rules))

	log.Info().Msg("Initializing database")
	resolver := ipinfo.NewResolver(
		collector,
		ipinfo.NewCachedFetcher(
			cacheDir(),
			maxCacheAge,
			ipinfo.NewHTTPFetcher(),
			cacheLogger{},
		),
	)

	if err := updateDatabases(ctx, resolver, defaultRetryPolicy); err != nil {
		log.Fatal().Err(err).Msg("Cannot initialize database")
	}

	var (
		address = ":" + options.serverPort
		engine  = rules.NewEngine(&cfg.AccessControl)
		srv     = server.New(address, engine, resolver, collector, collector.Handler())
	)

	// Start background tasks to update databases, reload configuration, and gracefully
	// shut down the server.
	go autoUpdate(ctx, resolver)
	go autoReload(ctx, engine, options.configPath, collector)
	go stopServer(ctx, srv)

	log.Info().Str("address", srv.Addr).Msg("Starting server")

	// ErrServerClosed is expected on graceful shutdown, so only log fatal for
	// unexpected errors.
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal().Err(err).Msg("Server stopped")
	}
}
