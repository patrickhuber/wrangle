package config

import (
	"testing"

	"github.com/patrickhuber/go-cross/filepath"
	"github.com/patrickhuber/go-cross/os"
	"github.com/patrickhuber/go-cross/platform"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/stretchr/testify/require"
)

func TestSystemDefaultProviderFeed(t *testing.T) {
	path := filepath.NewProviderFromOS(os.NewMemory(os.WithPlatform(platform.Linux)))
	cfg := NewSystemDefaultProvider(path).GetDefault("/opt/wrangle")

	require.Equal(t, []configv1.Feed{{
		Name: "default",
		Type: "git",
		URI:  "https://github.com/patrickhuber/wrangle-feed",
	}}, cfg.Spec.Feeds)
}
