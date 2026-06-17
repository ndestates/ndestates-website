// Package internal centralises nd-estates-website's Piko framework
// configuration. Every binary (cmd/main, cmd/generator) calls NewServer so
// they share a single source of configuration truth.
//
// Edit this file to add framework options; the binaries stay tiny. Pass
// binary- or mode-specific options as extras to NewServer.
package internal

import (
	"piko.sh/piko"
	sonicjson "piko.sh/piko/wdk/json/json_provider_sonic"
	"piko.sh/piko/wdk/media/image_provider_imaging"
	automemlimit "piko.sh/piko/wdk/system/system_memlimit_automemlimit"
)

// Run modes re-exported so callers don't need to import the framework.
const (
	RunModeDev            = piko.RunModeDev

	RunModeDevInterpreted = piko.RunModeDevInterpreted

	RunModeProd           = piko.RunModeProd
)

// Generate modes re-exported for the generator binary.
const (
	GenerateModeAll      = piko.GenerateModeAll

	GenerateModeManifest = piko.GenerateModeManifest

	GenerateModeAssets   = piko.GenerateModeAssets

	GenerateModeSQL      = piko.GenerateModeSQL
)

// Server is the framework's runtime SSR server, re-exported so callers do
// not need to alias the framework themselves.
type Server = piko.SSRServer

// Option is the framework's bootstrap option type, re-exported so callers
// can pass binary- or mode-specific extras into NewServer.
type Option = piko.Option

// baseOptions returns the run-mode-agnostic options shared by every binary
// that constructs a Piko SSR server. NewServer and NewGenerator both wrap
// this so the shared configuration lives in one place.
func baseOptions() []Option {
	return []Option{
		piko.WithJSONProvider(sonicjson.New()),
		piko.WithAutoMemoryLimit(automemlimit.Provider()),
		piko.WithCSSReset(piko.WithCSSResetComplete()),
		piko.WithImageProvider("imaging", image_provider_imaging.NewProvider(image_provider_imaging.Config{})),
		piko.WithAutoNextPort(true),
		piko.WithTrustedProxies("192.168.0.0/24", "192.168.3.0/24"),
		piko.WithWebsiteConfig(websiteConfig()),
		piko.WithAssets(assetsConfig()),
	}
}

// NewServer returns a Piko SSR server pre-configured for
// nd-estates-website's runtime use case (cmd/main). The mode argument is
// the user-supplied run mode; it is used here only to enable runtime-only
// behaviour such as forcing HTTPS in production.
//
// Pass extras to add binary-specific options.
func NewServer(mode string, extras ...Option) *Server {
	opts := baseOptions()
	if mode == RunModeProd {
		opts = append(opts, piko.WithForceHTTPS(true))
	}
	opts = append(opts, extras...)
	return piko.New(opts...)
}

// NewGenerator returns a Piko SSR server configured for build-time tools
// (cmd/generator). It uses the shared base but skips runtime-only options
// like ForceHTTPS that have no meaning for generation.
func NewGenerator(extras ...Option) *Server {
	opts := append(baseOptions(), extras...)
	return piko.New(opts...)
}

// websiteConfig holds the theme, fonts, and favicons shared across binaries.
// Migrated from the now-deleted config.json.
func websiteConfig() piko.WebsiteConfig {
	return piko.WebsiteConfig{
		Fonts: []piko.FontDefinition{
			{
				Type: "google",
				URL:  "https://fonts.googleapis.com/css2?family=Instrument+Sans:ital,wght@0,400..700;1,400..700&display=swap",
			},
		},
		Favicons: []piko.FaviconDefinition{
			{Rel: "icon", Src: "@/lib/img/favicon.png", Type: "image/png"},
		},
		Theme: map[string]string{
			"font-family":         `"Instrument Sans", sans-serif`,
			"color-bg":            "#FFFFFF",
			"color-bg-glass":      "rgba(255, 255, 255, 0.8)",
			"color-gray-1":        "#323C48",
			"color-gray-2":        "#495666",
			"color-gray-3":        "#7C8EA2",
			"color-gray-4":        "#ABB6C4",
			"color-gray-5":        "#DBDFE6",
			"color-gray-6":        "#F3F5F7",
			"color-prim-blue-1":   "#012346",
			"color-prim-blue-2":   "#013D79",
			"color-prim-blue-3":   "#0157AC",
			"color-prim-blue-4":   "#4987C5",
			"color-prim-blue-5":   "#9DBAD7",
			"color-prim-blue-6":   "#E6ECF2",
			"color-sec-blue-1":    "#1B5869",
			"color-sec-blue-2":    "#309BBA",
			"color-sec-blue-3":    "#4EB3D1",
			"color-sec-blue-4":    "#8ACDE0",
			"color-sec-blue-5":    "#BEE8F4",
			"color-sec-blue-6":    "#EAF5F8",
			"radius-xs":           "6px",
			"radius-sm":           "10px",
			"radius-md":           "15px",
			"radius-lg":           "20px",
			"radius-max":          "9999px",
			"shadow-sm":           "0 1px 4px -2px rgba(1, 61, 121, .5), 0 2px 8px -2px rgba(1, 61, 121, .3)",
			"shadow-text-on-prim": "0 2px 10px rgba(1, 35, 70, .5)",
			"transition-base":     "0.2s",
			"blur-frosted-glass":  "5px",
			"menu-height-desk":    "80px",
			"menu-height-mob":     "60px",
		},
	}
}

// assetsConfig holds the responsive image transformation profiles shared
// between web (<piko:img>) and email (<pml-img>) tags. Migrated from the
// now-deleted piko.yaml `assets:` block.
func assetsConfig() piko.AssetsConfig {
	transform := func(params map[string]string) []piko.AssetTransformationStep {
		return []piko.AssetTransformationStep{
			{Capability: "image-transform", Params: params},
		}
	}
	return piko.AssetsConfig{
		Image: piko.ImageAssetsConfig{
			DefaultDensities: []string{"x1", "x2"},
			Screens: map[string]int{
				"sm":  640,
				"md":  768,
				"lg":  1024,
				"xl":  1280,
				"2xl": 1536,
			},
			Profiles: map[string][]piko.AssetTransformationStep{
				"web-hero":      transform(map[string]string{"width": "1200", "format": "webp", "quality": "85"}),
				"web-thumbnail": transform(map[string]string{"width": "150", "height": "150", "fit": "cover", "format": "webp", "quality": "75"}),
				"web-content":   transform(map[string]string{"width": "800", "format": "webp", "quality": "80"}),
				"web-avatar":    transform(map[string]string{"width": "200", "height": "200", "fit": "cover", "format": "webp", "quality": "85"}),
				"web-hero-2x":   transform(map[string]string{"width": "2400", "format": "webp", "quality": "80"}),
				"email-default": transform(map[string]string{"width": "600", "format": "jpeg", "quality": "85"}),
				"email-outlook": transform(map[string]string{"width": "600", "format": "png", "quality": "90"}),
				"email-mobile":  transform(map[string]string{"width": "400", "format": "jpeg", "quality": "80"}),
				"email-logo":    transform(map[string]string{"width": "300", "format": "png", "quality": "95"}),
			},
		},
	}
}
