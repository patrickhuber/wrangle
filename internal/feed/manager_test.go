package feed_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/feed"
)

func TestManager(t *testing.T) {
	cfg := configv1.Config{
		Spec: configv1.Spec{
			Feeds: []configv1.Feed{
				{
					Name: "local",
				},
				{
					Name: "remote",
				},
			},
		},
	}
	mgr := feed.NewManager(cfg)
	feeds := mgr.List()
	require.Equal(t, 2, len(feeds))
}
