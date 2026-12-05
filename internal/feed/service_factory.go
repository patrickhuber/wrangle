package feed

import (
	"fmt"

	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
)

type ServiceFactory interface {
	Create(f configv1.Feed) (Service, error)
}

type LocalServiceFactory interface {
	Create(directory string) (Service, error)
}

type serviceFactory struct {
	providers []Provider
}

func NewServiceFactory(providers ...Provider) ServiceFactory {
	return &serviceFactory{
		providers: providers,
	}
}

func (factory *serviceFactory) Create(f configv1.Feed) (Service, error) {
	for _, p := range factory.providers {
		if p.Type() == f.Type {
			return p.Create(f)
		}
	}
	return nil, fmt.Errorf("there is no provider registered to create feed.Service of type '%s'", f.Type)
}
