package feed

import configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"

type Provider interface {
	Type() string
	Create(f configv1.Feed) (Service, error)
}
