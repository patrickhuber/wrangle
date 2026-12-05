package v1

// Tool defines a software tool and how it is installed
type Tool struct {
	Name     string
	Versions []*Version
}

// Version returns the version of a tool
type Version struct {
	Version  string
	Manifest *Manifest
}
