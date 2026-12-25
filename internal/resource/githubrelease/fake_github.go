package githubrelease

type FakeGitHub struct {
	Releases []*Release
	Err      error
}

func (g *FakeGitHub) ListReleases(request *ListRequest) ([]*Release, error) {
	return g.Releases, g.Err
}
