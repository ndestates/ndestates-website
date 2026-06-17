package main

import (
	"context"
	"os"

	"nd-estates-website/internal"
	"piko.sh/piko"
	"piko.sh/piko/wdk/captcha/captcha_provider_turnstile"
	"piko.sh/piko/wdk/db"
	"piko.sh/piko/wdk/db/db_driver_sqlite_nocgo"
	"piko.sh/piko/wdk/db/db_engine_sqlite"
	orchestratorSchema "piko.sh/piko/wdk/db/db_schema_orchestrator_sqlite"
	registrySchema "piko.sh/piko/wdk/db/db_schema_registry_sqlite"
	"piko.sh/piko/wdk/logger"
)

func main() {
	logger.AddPrettyOutput()

	command := internal.GenerateModeManifest
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	registryDatabase, err := db_driver_sqlite_nocgo.Open(".piko/metadata.db", db_driver_sqlite_nocgo.Config{})
	if err != nil {
		panic("failed to open registry database: " + err.Error())
	}

	orchestratorDatabase, err := db_driver_sqlite_nocgo.Open(".piko/task_store.db", db_driver_sqlite_nocgo.Config{})
	if err != nil {
		panic("failed to open orchestrator database: " + err.Error())
	}

	turnstileProvider, err := captcha_provider_turnstile.NewProvider(captcha_provider_turnstile.Config{
		SiteKey:   "1x00000000000000000000AA",
		SecretKey: "1x0000000000000000000000000000000AA",
	})
	if err != nil {
		panic("failed to create Turnstile provider for generator: " + err.Error())
	}

	ssr := internal.NewGenerator(
		piko.WithCaptchaProvider("turnstile", turnstileProvider),
		piko.WithDefaultCaptchaProvider("turnstile"),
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
	)

	if err := ssr.Generate(context.Background(), command); err != nil {
		panic(err)
	}
}
