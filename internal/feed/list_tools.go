package feed

import (
	"fmt"

	"github.com/patrickhuber/go-iter"
	"github.com/patrickhuber/wrangle/internal/config"
)

type ListToolsRequest struct {
	Names []string
}

type ListToolsItem struct {
	Tool   string
	Latest string
}

type ListToolsResponse struct {
	Items []ListToolsItem
}

type ListTools interface {
	Execute(r *ListToolsRequest) (*ListToolsResponse, error)
}

type listTools struct {
	serviceFactory ServiceFactory
	configuration  config.Service
}

func NewListTools(
	serviceFactory ServiceFactory,
	configuration config.Service) ListTools {
	return &listTools{
		serviceFactory: serviceFactory,
		configuration:  configuration,
	}
}

func (svc *listTools) Execute(r *ListToolsRequest) (*ListToolsResponse, error) {
	cfg, err := svc.configuration.Get()
	if err != nil {
		return nil, err
	}
	if len(cfg.Spec.Feeds) == 0 {
		return nil, fmt.Errorf("the global config file contains no feeds")
	}

	var items []ListToolsItem
	query := svc.query(r)

	for _, f := range cfg.Spec.Feeds {
		feedSvc, err := svc.serviceFactory.Create(f)
		if err != nil {
			return nil, fmt.Errorf("create feed %q: %w", f.Name, err)
		}

		response, err := feedSvc.List(query)
		if err != nil {
			return nil, fmt.Errorf("list tools in feed %q: %w", f.Name, err)
		}
		if len(response.Items) == 0 {
			continue
		}
		for _, item := range response.Items {
			var ver string
			if len(item.Tool.Versions) == 0 {
				ver = ""
			} else {
				ver = item.Tool.Versions[0].Version
			}
			items = append(items, ListToolsItem{
				Tool:   item.Tool.Name,
				Latest: ver,
			})
		}
		break
	}

	return &ListToolsResponse{
		Items: items,
	}, nil
}

func (*listTools) query(r *ListToolsRequest) *ListRequest {
	names := iter.FromSlice(r.Names)
	request := &ListRequest{
		Where: []*ItemReadAnyOf{
			{
				AnyOf: iter.ToSlice(iter.Select(names, func(name string) *ItemReadAllOf {
					return &ItemReadAllOf{
						AllOf: []*ItemReadPredicate{
							{
								Name: name,
							},
						},
					}
				})),
			},
		},
		Expand: &ItemReadExpand{
			Tool: &ItemReadExpandTool{
				Where: []*ItemReadExpandToolAnyOf{
					{
						AnyOf: []*ItemReadExpandToolAllOf{
							{
								AllOf: []*ItemReadExpandToolPredicate{
									{
										Latest: true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
	return request
}
