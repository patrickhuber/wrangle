package githubrelease

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/Masterminds/semver/v3"
	"github.com/google/go-github/v62/github"
	"github.com/patrickhuber/go-log"
)

// Service defines a github release service
type Service interface {
	// Check Returns a list of all versions that are greater than or equal to the current release
	Check(request *CheckRequest) (*CheckResponse, error)
}

type service struct {
	client GitHub
	logger log.Logger
}

// NewService creates a new githubrelease service
func NewService(client GitHub, logger log.Logger) Service {
	return &service{
		client: client,
		logger: logger,
	}
}

func (s *service) Check(request *CheckRequest) (*CheckResponse, error) {
	listRequest := &ListRequest{
		Owner:      request.Source.Owner,
		Repository: request.Source.Repository,
	}
	githubReleases, err := s.client.ListReleases(listRequest)
	if err != nil {
		var response *github.ErrorResponse
		if errors.As(err, &response) && response.Response != nil && response.Response.StatusCode == http.StatusNotFound {
			s.logger.Warnf("skipping GitHub release source %s/%s: repository not found (404)", request.Source.Owner, request.Source.Repository)
			return &CheckResponse{Versions: []*Version{}}, nil
		}
		return nil, err
	}

	versions := []*Version{}

	// check for empty results, return empty list of versions
	if len(githubReleases) == 0 {
		return &CheckResponse{
			Versions: versions,
		}, nil
	}

	requestVersion, err := s.getVersion(request.Version.ID)
	if err != nil {
		return nil, err
	}

	// use VersionRegex if TagFilter is not set
	tagFilter := request.Source.TagFilter
	if tagFilter == "" {
		tagFilter = request.Source.VersionRegex
	}
	if tagFilter == "" {
		tagFilter = ".*"
	}

	re, err := regexp.Compile(tagFilter)
	if err != nil {
		return nil, err
	}
	var versionRegex *regexp.Regexp
	if request.Source.VersionRegex != "" {
		versionRegex, err = regexp.Compile(request.Source.VersionRegex)
		if err != nil {
			return nil, err
		}
	}

	// iterate over the releases, convert to versions
	// once converted, check if it is greater than the request version
	for _, release := range githubReleases {
		if release.TagName == "" {
			continue
		}

		releaseVersionString := release.TagName
		if !re.MatchString(releaseVersionString) {
			continue
		}

		v, err := semver.NewVersion(releaseVersionString)
		versionID := ""
		if err != nil && versionRegex != nil {
			match := versionRegex.FindStringIndex(releaseVersionString)
			if match != nil && match[1] == len(releaseVersionString) {
				versionID = releaseVersionString[match[0]:match[1]]
				v, err = semver.NewVersion(versionID)
			}
		}
		if err != nil {
			continue
		}
		if versionID == "" {
			versionID = v.String()
		}

		// current version >= new version
		if v.LessThan(requestVersion) {
			continue
		}

		version := &Version{ID: versionID, Assets: release.Assets}
		versions = append(versions, version)
	}

	return &CheckResponse{
		Versions: versions,
	}, nil
}

func (s *service) getVersion(version string) (*semver.Version, error) {

	var semverVersion *semver.Version
	var err error

	// if current version is empty, initialize to zero
	if len(strings.TrimSpace(version)) == 0 {
		semverVersion, err = semver.NewVersion("0.0.0")
		return semverVersion, err
	}

	// otherwise parse the current version
	semverVersion, err = semver.NewVersion(version)
	if err != nil {
		return nil, err
	}

	return semverVersion, nil
}
