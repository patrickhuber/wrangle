package feed

import toolsv1 "github.com/patrickhuber/wrangle/internal/api/tools/v1"

type VersionRepository interface {
	Save(name string, version *toolsv1.Version) error
	SaveRaw(name string, version string, data []byte) error
	Get(name string, version string) (*toolsv1.Version, error)
	Exists(name string, version string) (bool, error)
	List(name string) ([]*toolsv1.Version, error)
	Remove(name string, version string) error
}
