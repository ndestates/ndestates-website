package env

import (
	"context"
	"fmt"
	"sync"

	"github.com/sethvargo/go-envconfig"
)

type Env struct {
	// ND Estates sales team email
	NDEstatesSalesEmail string `env:"NDESTATES_SALES_EMAIL,default=sales@ndestates.com"`

	// ND Estates lettings team email
	NDEstatesLettingsEmail string `env:"NDESTATES_LETTINGS_EMAIL,default=lettings@ndestates.com"`

	// Mandrill (Mailchimp Transactional) API key for sending emails
	MandrillAPIKey string `env:"MANDRILL_API_KEY"`

	// Sender email address for outgoing transactional emails
	MandrillFromEmail string `env:"MANDRILL_FROM_EMAIL"`
}

var envInstance *Env
var onceEnv sync.Once

func Get() *Env {
	onceEnv.Do(func() {
		var envs Env
		if err := envconfig.Process(context.Background(), &envs); err != nil {
			fmt.Printf("Error processing environments: %v\n", err)
			panic(0)
		}
		envInstance = &envs
	})

	return envInstance
}
