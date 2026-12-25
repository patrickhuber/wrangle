package githubrelease

// Version defines a github release version
type Version struct {
	ID     string
	Assets []Asset
}
