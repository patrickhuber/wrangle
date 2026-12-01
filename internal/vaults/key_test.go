package vaults_test

import (
	"testing"

	"github.com/patrickhuber/go-dataptr"
	"github.com/patrickhuber/wrangle/internal/vaults"
	"github.com/stretchr/testify/require"
)

func TestKeyParse(t *testing.T) {
	type test struct {
		name string
		str  string
		key  vaults.Key
	}
	tests := []test{
		{
			"name",
			"name", vaults.Key{
				Data: vaults.Data{
					Name: "name",
					Version: vaults.Version{
						Latest: true, // latest is true if the value is empty
						Value:  "",
					},
				},
				Path: dataptr.DataPointer{},
			}},
		{
			"name underscore",
			"name_part",
			vaults.Key{
				Data: vaults.Data{
					Name: "name_part",
					Version: vaults.Version{
						Latest: true, // latest is true if the value is empty
						Value:  "",
					},
				},
			}},
		{
			"name with digits version and path",
			"TOKEN2_value3@v1.0.0/test",
			vaults.Key{
				Data: vaults.Data{
					Name: "TOKEN2_value3",
					Version: vaults.Version{
						Value: "v1.0.0",
					},
				},
				Path: dataptr.DataPointer{
					Segments: []dataptr.Segment{dataptr.Key{Key: "test"}},
				},
			}},
		{
			"name version",
			"name@v1.0.0", vaults.Key{
				Data: vaults.Data{
					Name: "name",
					Version: vaults.Version{
						Value:  "v1.0.0",
						Latest: false,
					},
				},
				Path: dataptr.DataPointer{},
			}},
		{
			"name path",
			"name/test", vaults.Key{
				Data: vaults.Data{
					Name: "name",
					Version: vaults.Version{
						Latest: true, // latest is true if the value is empty
						Value:  "",
					},
				},
				Path: dataptr.DataPointer{
					Segments: []dataptr.Segment{
						dataptr.Key{
							Key: "test",
						},
					},
				},
			}},
		{
			"name version path",
			"name@v1.0.0/test", vaults.Key{
				Data: vaults.Data{
					Name: "name",
					Version: vaults.Version{
						Value:  "v1.0.0",
						Latest: false,
					},
				},
				Path: dataptr.DataPointer{
					Segments: []dataptr.Segment{
						dataptr.Key{
							Key: "test",
						},
					},
				},
			}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p, err := vaults.ParseKey(test.str)
			require.NoError(t, err)
			require.NotNil(t, p)
			require.Equal(t, test.key, p)
		})
	}
}
