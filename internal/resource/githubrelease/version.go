package githubrelease

// Version defines a github release version
type Version struct {
	ID         string `json:"id" yaml:"id"`
	Prerelease bool   `json:"prerelease" yaml:"prerelease"`
}
