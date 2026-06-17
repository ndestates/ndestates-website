package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	_ "nd-estates-website/dist"
	"nd-estates-website/internal"
	"nd-estates-website/internal/content"
	"nd-estates-website/internal/database"
	"nd-estates-website/internal/env"
	"nd-estates-website/internal/feed"
	"nd-estates-website/internal/mailchimp"
	"nd-estates-website/internal/symbols"
	"net/http"
	"net/http/pprof"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/politepixels/politepages-piko/piko_provider"
	"piko.sh/piko"
	"piko.sh/piko/wdk/captcha/captcha_provider_turnstile"
	"piko.sh/piko/wdk/db"
	"piko.sh/piko/wdk/db/db_driver_sqlite_nocgo"
	"piko.sh/piko/wdk/db/db_engine_sqlite"
	orchestratorSchema "piko.sh/piko/wdk/db/db_schema_orchestrator_sqlite"
	registrySchema "piko.sh/piko/wdk/db/db_schema_registry_sqlite"
	"piko.sh/piko/wdk/email/email_provider_mailchimp_transactional"
	"piko.sh/piko/wdk/email/email_provider_stdout"
	"piko.sh/piko/wdk/interp/interp_provider_piko"
	"piko.sh/piko/wdk/logger"
	"piko.sh/piko/wdk/logger/logger_otel_sdk"
	monitoring_grpc "piko.sh/piko/wdk/monitoring/monitoring_transport_grpc"
	"piko.sh/piko/wdk/runtime"

	_ "nd-estates-website/internal/dto"
)

func main() {

	os.Setenv("POLITEPAGES_DEV_MODE", "true")

	if os.Getenv("STATIC_MODE") == "true" {
		content.SetGlobalStaticMode(true)
		log.Println("Global static mode enabled via STATIC_MODE environment variable")
	}

	logger.AddPrettyOutput()

	command := internal.RunModeDev
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	if command == internal.RunModeDev || command == internal.RunModeDevInterpreted {
		pprofMux := http.NewServeMux()
		pprofMux.HandleFunc("/debug/pprof/", pprof.Index)
		pprofMux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
		pprofMux.HandleFunc("/debug/pprof/profile", pprof.Profile)
		pprofMux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
		pprofMux.HandleFunc("/debug/pprof/trace", pprof.Trace)

		go func() {
			log.Println("Starting pprof server on http://localhost:6060/debug/pprof/")
			if err := http.ListenAndServe("localhost:6060", pprofMux); err != nil {
				log.Printf("pprof server failed: %v", err)
			}
		}()
	}

	if err := syncBlueprintsToPolitepages(); err != nil {
		log.Printf("Warning: Failed to sync blueprints to Politepages: %v", err)

	}

	registryDatabase, err := db_driver_sqlite_nocgo.Open(".piko/metadata.db", db_driver_sqlite_nocgo.Config{})
	if err != nil {
		panic("failed to open registry database: " + err.Error())
	}

	orchestratorDatabase, err := db_driver_sqlite_nocgo.Open(".piko/task_store.db", db_driver_sqlite_nocgo.Config{})
	if err != nil {
		panic("failed to open orchestrator database: " + err.Error())
	}

	profileDirectory := "/tmp/piko/ndestates-watchdog"
	if val, ok := os.LookupEnv("WATCHDOG_PATH"); ok {
		profileDirectory = val
	}

	var extras []internal.Option
	extras = append(extras,
		piko.WithMonitoring(
			piko.WithMonitoringAddress(":9099"),
			piko.WithMonitoringOtelFactories(logger_otel_sdk.OtelServiceFactories()),
			piko.WithMonitoringTransport(monitoring_grpc.Transport()),
			piko.WithMonitoringProfiling(),
			piko.WithMonitoringWatchdog(
				piko.WithWatchdogProfileDirectory(profileDirectory),
				piko.WithWatchdogContinuousProfiling(),
				piko.WithWatchdogContinuousProfilingInterval(60*time.Second),
				piko.WithWatchdogContinuousProfilingTypes("heap", "goroutine", "allocs"),
				piko.WithWatchdogContentionDiagnosticAutoFire(),
				piko.WithWatchdogSchedulerLatencyP99Threshold(5*time.Millisecond),
				piko.WithWatchdogFDPressureThresholdPercent(0.70),
			),
			watchdogSlackOption("nd-estates-piko"),
		),
		db.WithDatabase(db.DatabaseNameRegistry, &db.DatabaseRegistration{
			DB:                 registryDatabase,
			EngineConfig:       db_engine_sqlite.SQLite(),
			MigrationFS:        registrySchema.Migrations,
			MigrationDirectory: "migrations",
		}),
		db.WithDatabase(db.DatabaseNameOrchestrator, &db.DatabaseRegistration{
			DB:                 orchestratorDatabase,
			EngineConfig:       db_engine_sqlite.SQLite(),
			MigrationFS:        orchestratorSchema.Migrations,
			MigrationDirectory: "migrations",
		}),

		piko.WithCSP(func(b *piko.CSPBuilder) {
			b.DefaultSrc(piko.CSPSelf).
				StyleSrc(piko.CSPSelf, piko.CSPUnsafeInline, piko.CSPHost("https://fonts.googleapis.com")).
				ScriptSrc(piko.CSPSelf, piko.CSPUnsafeInline, piko.CSPUnsafeEval,
					piko.CSPHost("https://www.googletagmanager.com"),
					piko.CSPHost("https://tagmanager.google.com"),
					piko.CSPHost("https://connect.facebook.net"),
					piko.CSPHost("https://googleads.g.doubleclick.net"),
					piko.CSPHost("https://www.googleadservices.com"),
					piko.CSPHost("https://capi-automation.s3.us-east-2.amazonaws.com"),
				).
				ScriptSrcAttr(piko.CSPUnsafeInline).
				FontSrc(piko.CSPSelf, piko.CSPHost("https://fonts.gstatic.com"), piko.CSPData).
				ImgSrc(piko.CSPSelf, piko.CSPData, piko.CSPBlob, piko.CSPHTTPS,
					piko.CSPHost("http://localhost:8080"),
					piko.CSPHost("https://ndestates-cms.politepixels.io"),
					piko.CSPHost("https://politepages.ndestates.com"),
				).
				ConnectSrc(piko.CSPSelf,
					piko.CSPHost("https://www.google-analytics.com"),
					piko.CSPHost("https://*.google-analytics.com"),
					piko.CSPHost("https://*.analytics.google.com"),
					piko.CSPHost("https://*.googletagmanager.com"),
					piko.CSPHost("https://www.google.com"),
					piko.CSPHost("https://www.google.je"),
					piko.CSPHost("https://sgtm.ndestates.com"),
					piko.CSPHost("https://g51bba11c64187-oemsqrnvna-ew.a.run.app"),
					piko.CSPHost("https://www.facebook.com"),
					piko.CSPHost("https://*.facebook.com"),
				).
				FrameSrc(piko.CSPSelf,
					piko.CSPHost("https://sgtm.ndestates.com"),
				)
		}),

		piko.WithFrontendModule(piko.ModuleToasts),

		piko.WithFrontendModule(piko.ModuleAnalytics, piko.AnalyticsConfig{
			GTMContainerID: "GTM-PCRXLD",
			DebugMode:      false,
		}),
	)

	cfg := env.Get()
	if cfg.MandrillAPIKey != "" && cfg.MandrillFromEmail != "" {
		mandrillProvider, err := email_provider_mailchimp_transactional.NewMailchimpTransactionalProvider(
			context.Background(),
			email_provider_mailchimp_transactional.MailchimpTransactionalProviderArgs{
				APIKey:    cfg.MandrillAPIKey,
				FromEmail: cfg.MandrillFromEmail,
			},
		)
		if err != nil {
			log.Printf("Warning: Failed to create Mandrill email provider: %v", err)
			log.Println("Falling back to stdout email provider")
			emailProvider, _ := email_provider_stdout.NewStdoutProvider(context.Background())
			extras = append(extras, piko.WithEmailProvider("default", emailProvider))
		} else {
			log.Println("Using Mandrill (Mailchimp Transactional) email provider")
			extras = append(extras, piko.WithEmailProvider("default", mandrillProvider))
		}
	} else {
		emailProvider, _ := email_provider_stdout.NewStdoutProvider(context.Background())
		log.Println("Using stdout email provider for development (set MANDRILL_API_KEY and MANDRILL_FROM_EMAIL for production)")
		extras = append(extras, piko.WithEmailProvider("default", emailProvider))
	}

	turnstileSiteKey := os.Getenv("TURNSTILE_SITE_KEY")
	turnstileSecretKey := os.Getenv("TURNSTILE_SECRET_KEY")
	if turnstileSiteKey == "" {
		turnstileSiteKey = "1x00000000000000000000AA"
		turnstileSecretKey = "1x0000000000000000000000000000000AA"
		log.Println("Using Turnstile test keys (set TURNSTILE_SITE_KEY and TURNSTILE_SECRET_KEY for production)")
	}
	turnstileProvider, err := captcha_provider_turnstile.NewProvider(captcha_provider_turnstile.Config{
		SiteKey:   turnstileSiteKey,
		SecretKey: turnstileSecretKey,
	})
	if err != nil {
		log.Printf("Warning: Failed to create Turnstile captcha provider: %v", err)
	} else {
		extras = append(extras,
			piko.WithCaptchaProvider("turnstile", turnstileProvider),
			piko.WithDefaultCaptchaProvider("turnstile"),
		)
	}

	if err := mailchimp.Init(); err != nil {
		log.Printf("Warning: Mailchimp not configured: %v", err)
	}

	ssr := internal.NewServer(command, extras...)

	provider := interp_provider_piko.NewProvider()

	provider.RegisterSymbols(piko.SymbolExports(symbols.Symbols))

	ssr.AppRouter.Get("/feeds/placesfile.xml", func(w http.ResponseWriter, r *http.Request) {
		properties := database.GetPropertiesWithContext(r.Context())

		xmlData, err := feed.BuildPlacesFile(properties)
		if err != nil {
			log.Printf("Error generating placesfile.xml: %v", err)
			http.Error(w, "Failed to generate feed", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
		w.Header().Del("X-Frame-Options")
		w.Write(xmlData)
	})

	ssr.AppRouter.Get("/feeds/ndefeed.xml", func(w http.ResponseWriter, r *http.Request) {
		properties := database.GetPropertiesWithContext(r.Context())

		xmlData, err := feed.BuildNDEFeed(properties)
		if err != nil {
			log.Printf("Error generating ndefeed.xml: %v", err)
			http.Error(w, "Failed to generate feed", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
		w.Header().Del("X-Frame-Options")
		w.Write(xmlData)
	})

	if err := ssr.Run(command); err != nil {
		panic(err)
	}
}

// Dev mode defaults - used when POLITEPAGES_DEV_MODE is enabled
const (
	devModeEndpoint = "localhost:50051"

	devModeAPIKey = "pp_sk_dev_bypass"

	devModeEnvironmentID = "86194b87-2716-4f43-837c-8b38f4124bb7"
)

// syncBlueprintsToPolitepages syncs all registered blueprints to the Politepages CMS.
// This is called on startup to ensure the CMS has the latest schema definitions.
// In dev mode (POLITEPAGES_DEV_MODE=true), uses hardcoded defaults for easy setup.
// Otherwise, requires environment variables to be set.
func syncBlueprintsToPolitepages() error {
	devMode := os.Getenv("POLITEPAGES_DEV_MODE") == "true"

	endpoint := os.Getenv("POLITEPAGES_GRPC_ENDPOINT")
	apiKey := os.Getenv("POLITEPAGES_API_KEY")
	environmentID := os.Getenv("POLITEPAGES_ENVIRONMENT_ID")

	if devMode {
		if endpoint == "" {
			endpoint = devModeEndpoint
		}
		if apiKey == "" {
			apiKey = devModeAPIKey
		}
		if environmentID == "" {
			environmentID = devModeEnvironmentID
		}
	}

	if endpoint == "" || apiKey == "" {
		log.Println("Politepages not configured (missing POLITEPAGES_GRPC_ENDPOINT or POLITEPAGES_API_KEY)")
		log.Println("Tip: Set POLITEPAGES_DEV_MODE=true to use dev defaults")
		return nil
	}

	useTLS := os.Getenv("POLITEPAGES_TLS") != "false"
	skipVerify := os.Getenv("POLITEPAGES_TLS_SKIP_VERIFY") == "true"
	if devMode && endpoint == devModeEndpoint {
		useTLS = false
	}

	config := (&piko_provider.Config{
		Endpoint:      endpoint,
		APIKey:        apiKey,
		EnvironmentID: environmentID,
		TLS:           useTLS,
		TLSSkipVerify: skipVerify,
	}).WithDefaults()

	provider, err := piko_provider.New(config)
	if err != nil {
		return err
	}

	content.InitFromProvider(provider, config)
	log.Println("Content service initialised for CMS data fetching")

	runtimeProvider := piko_provider.NewRuntimeProviderFromProvider(provider)
	if err := runtime.RegisterRuntimeProvider(runtimeProvider); err != nil {
		log.Printf("Warning: Failed to register runtime provider: %v", err)
	} else {
		log.Println("Politepages runtime provider registered with Piko collection system")
	}

	ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
	defer cancel()

	results, err := provider.SyncBlueprints(ctx)
	if err != nil {

		provider.Close()
		return err
	}

	for _, result := range results {
		switch result.Action {
		case piko_provider.SyncActionCreated:
			log.Printf("Created blueprint %q (id: %s)", result.Slug, result.BlueprintID)
		case piko_provider.SyncActionUpdated:
			log.Printf("Updated blueprint %q (version: %s)", result.Slug, result.VersionID)
		case piko_provider.SyncActionUnchanged:
			log.Printf("Blueprint %q unchanged", result.Slug)
		case piko_provider.SyncActionError:
			log.Printf("Error syncing blueprint %q: %s", result.Slug, result.Message)
		}
	}

	return nil
}

// watchdogSlackOption returns a piko.MonitoringOption that wires a Slack
// webhook notifier when SLACK_WATCHDOG_WEBHOOK_URL is set in the environment.
// When unset (e.g. in development), the watchdog still logs events to stdout
// and writes sidecar JSON; only the Slack delivery is skipped.
//
// Takes appName (string) which is the human-readable application name used
// to disambiguate alerts when multiple piko apps share a Slack channel.
//
// Returns piko.MonitoringOption which configures the watchdog notifier or a
// no-op when no webhook URL is configured.
func watchdogSlackOption(appName string) piko.MonitoringOption {
	webhookURL := os.Getenv("SLACK_WATCHDOG_WEBHOOK_URL")
	if webhookURL == "" {
		return piko.WithWatchdogNotifier(nil)
	}

	hostname, _ := os.Hostname()
	return piko.WithWatchdogNotifier(&slackWatchdogNotifier{
		webhookURL: webhookURL,
		appName:    appName,
		hostname:   hostname,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	})
}

// slackWatchdogNotifier delivers piko watchdog events to a Slack webhook.
// Normal-priority events (e.g. routine_profile_captured) are dropped to
// avoid alert fatigue; only high and critical events are forwarded.
type slackWatchdogNotifier struct {
	httpClient *http.Client

	webhookURL string

	appName string

	hostname string
}

// Notify delivers a watchdog event to Slack. The watchdog already runs
// Notify in a detached goroutine with a 30s timeout so this method can
// block on HTTP without delaying the watchdog evaluation loop.
//
// Takes ctx (context.Context) which is the detached background context
// supplied by the watchdog.
// Takes event (piko.WatchdogEvent) which describes the runtime condition.
//
// Returns error when the webhook POST fails or the response is non-2xx.
func (s *slackWatchdogNotifier) Notify(ctx context.Context, event piko.WatchdogEvent) error {
	if event.Priority == piko.WatchdogPriorityNormal {
		return nil
	}

	payload, err := json.Marshal(map[string]any{
		"text": s.formatMessage(event),
	})
	if err != nil {
		return fmt.Errorf("marshalling slack payload: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, s.webhookURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("building slack request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := s.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("posting to slack: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode >= 300 {
		return fmt.Errorf("slack webhook returned status %d", response.StatusCode)
	}
	return nil
}

// formatMessage renders a watchdog event as a Slack mrkdwn string. Fields
// are sorted to keep the rendering stable across deliveries.
//
// Takes event (piko.WatchdogEvent) which provides the message and fields.
//
// Returns string which is the formatted Slack message body.
func (s *slackWatchdogNotifier) formatMessage(event piko.WatchdogEvent) string {
	var emoji string
	switch event.Priority {
	case piko.WatchdogPriorityCritical:
		emoji = ":rotating_light:"
	case piko.WatchdogPriorityHigh:
		emoji = ":warning:"
	default:
		emoji = ":information_source:"
	}

	var builder strings.Builder
	fmt.Fprintf(&builder, "%s *[%s]* `%s` on `%s`\n", emoji, s.appName, event.EventType, s.hostname)
	builder.WriteString(event.Message)

	if len(event.Fields) > 0 {
		keys := make([]string, 0, len(event.Fields))
		for key := range event.Fields {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		builder.WriteString("\n```")
		for _, key := range keys {
			fmt.Fprintf(&builder, "\n%s = %s", key, event.Fields[key])
		}
		builder.WriteString("\n```")
	}
	return builder.String()
}
