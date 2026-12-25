package feed

import (
	"bytes"
	"fmt"
	"text/template"

	toolsv1 "github.com/patrickhuber/wrangle/internal/api/tools/v1"
)

type GenerateRequest struct {
	Items []*GenerateItem
}

type GenerateItem struct {
	Tool      *GenerateTool
	Platforms []*GeneratePlatform
	Template  string
	Hashes    map[string]string
}

type GenerateTool struct {
	Name     string
	Versions []string
}

type GeneratePlatform struct {
	Name          string
	Architectures []string
}

type GenerateResponse struct {
	Tools []*toolsv1.Tool
}

type GenerateVersion struct {
	Version   string
	Platforms []*GeneratePlatform
}

func Generate(request *GenerateRequest) (*GenerateResponse, error) {
	if request == nil {
		return nil, fmt.Errorf("request is nil")
	}
	if len(request.Items) == 0 {
		return &GenerateResponse{}, nil
	}
	toolList := []*toolsv1.Tool{}
	for _, i := range request.Items {
		templateString := i.Template
		tmpl := template.New("template")
		tmpl, err := tmpl.Parse(templateString)
		if err != nil {
			return nil, err
		}

		versionList := []*toolsv1.Version{}
		for _, v := range i.Tool.Versions {

			writer := &bytes.Buffer{}
			data := map[string]any{
				"version":   v,
				"platforms": i.Platforms,
				"hashes":    i.Hashes,
			}
			err := tmpl.Execute(writer, data)
			if err != nil {
				return nil, err
			}
			version := &toolsv1.Version{
				Version: v,
			}
			versionList = append(versionList, version)
		}

		tool := &toolsv1.Tool{
			Name:     i.Tool.Name,
			Versions: versionList,
		}
		toolList = append(toolList, tool)
	}
	return &GenerateResponse{
		Tools: toolList,
	}, nil
}
