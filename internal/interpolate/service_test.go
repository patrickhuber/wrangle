package interpolate

import (
	"fmt"
	"testing"

	"github.com/patrickhuber/go-cross"
	"github.com/patrickhuber/go-cross/arch"
	"github.com/patrickhuber/go-cross/platform"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/vaults"
	"github.com/patrickhuber/wrangle/internal/vaults/environment"
	memvault "github.com/patrickhuber/wrangle/internal/vaults/memory"
	"github.com/stretchr/testify/require"
)

type fakeConfigService struct {
	cfg configv1.Config
}

func (f *fakeConfigService) Get() (configv1.Config, error) {
	return f.cfg, nil
}

type fakeVaultService struct {
	vaults map[string]vaults.Vault
}

func (f *fakeVaultService) Get(name string) (vaults.Vault, error) {
	s, ok := f.vaults[name]
	if !ok {
		return nil, fmt.Errorf("vault '%s' not found", name)
	}
	return s, nil
}

func (f *fakeVaultService) List() ([]vaults.Vault, error) {
	var list []vaults.Vault
	for _, s := range f.vaults {
		list = append(list, s)
	}
	return list, nil
}

func TestInterpolate(t *testing.T) {
	target := cross.NewTest(platform.Linux, arch.AMD64)
	require.NoError(t, target.Env().Set("MY_TOKEN", "from-process-env"))
	require.NoError(t, target.Env().Set("TOKEN", "incorrect"))
	require.NoError(t, target.Env().Set("TOKEN2", "numeric-name"))
	environmentVault, err := environment.NewFactory(target.Env()).Create(nil)
	require.NoError(t, err)

	cases := []struct {
		name        string
		cfg         configv1.Config
		vaults      map[string]vaults.Vault
		wantEnv     map[string]string
		wantTools   []configv1.Tool
		wantErrLike string
	}{
		{
			name: "resolves environment variable vault",
			cfg: configv1.Config{Spec: configv1.Spec{
				Vaults:      []configv1.Vault{{Name: "env"}},
				Environment: map[string]string{"TOKEN": "((MY_TOKEN))"},
			}},
			vaults:  map[string]vaults.Vault{"env": environmentVault},
			wantEnv: map[string]string{"TOKEN": "from-process-env"},
		},
		{
			name: "resolves environment variable name containing a digit",
			cfg: configv1.Config{Spec: configv1.Spec{
				Vaults:      []configv1.Vault{{Name: "env"}},
				Environment: map[string]string{"TOKEN": "((TOKEN2))"},
			}},
			vaults:  map[string]vaults.Vault{"env": environmentVault},
			wantEnv: map[string]string{"TOKEN": "numeric-name"},
		},
		{
			name: "environment vault allows another provider to resolve paths",
			cfg: configv1.Config{Spec: configv1.Spec{
				Vaults:      []configv1.Vault{{Name: "env"}, {Name: "secrets"}},
				Environment: map[string]string{"PASSWORD": "((secret/password))"},
			}},
			vaults: func() map[string]vaults.Vault {
				key, err := vaults.ParseKey("secret/password")
				require.NoError(t, err)
				s := memvault.NewVault()
				require.NoError(t, s.Set(key, "secret-value"))
				return map[string]vaults.Vault{"env": environmentVault, "secrets": s}
			}(),
			wantEnv: map[string]string{"PASSWORD": "secret-value"},
		},
		{
			name: "resolves env variables",
			cfg: configv1.Config{Spec: configv1.Spec{
				Vaults:      []configv1.Vault{{Name: "secrets"}},
				Environment: map[string]string{"PASSWORD": "((secret/password))"},
			}},
			vaults: func() map[string]vaults.Vault {
				key, _ := vaults.ParseKey("secret/password")
				s := memvault.NewVault()
				_ = s.Set(key, "hunter2")
				return map[string]vaults.Vault{"secrets": s}
			}(),
			wantEnv: map[string]string{"PASSWORD": "hunter2"},
		},
		{
			name: "resolves non-env fields",
			cfg: configv1.Config{Spec: configv1.Spec{
				Vaults:      []configv1.Vault{{Name: "vars"}},
				Environment: map[string]string{"PLAIN": "nochange"},
				Tools:       []configv1.Tool{{Name: "app", Version: "((tool/version))"}},
			}},
			vaults: func() map[string]vaults.Vault {
				key, _ := vaults.ParseKey("tool/version")
				s := memvault.NewVault()
				_ = s.Set(key, "1.2.3")
				return map[string]vaults.Vault{"vars": s}
			}(),
			wantEnv:   map[string]string{"PLAIN": "nochange"},
			wantTools: []configv1.Tool{{Name: "app", Version: "1.2.3"}},
		},
		{
			name: "unresolved variables return error",
			cfg: configv1.Config{Spec: configv1.Spec{
				Vaults:      []configv1.Vault{{Name: "secrets"}},
				Environment: map[string]string{"PASSWORD": "((secret/missing))"},
			}},
			vaults: func() map[string]vaults.Vault {
				s := memvault.NewVault()
				return map[string]vaults.Vault{"secrets": s}
			}(),
			wantErrLike: "unable to resolve the following variables",
		},
		{
			name: "no vaults keeps template intact",
			cfg: configv1.Config{Spec: configv1.Spec{
				Environment: map[string]string{"PASSWORD": "((secret/password))"},
			}},
			vaults:  map[string]vaults.Vault{},
			wantEnv: map[string]string{"PASSWORD": "((secret/password))"},
		},
		{
			name: "respects vault dependencies",
			cfg: configv1.Config{Spec: configv1.Spec{
				Vaults: []configv1.Vault{
					{Name: "b"},
					{Name: "a", Dependencies: []string{"b"}},
				},
				Environment: map[string]string{"VAL": "((b/value))"},
			}},
			vaults: func() map[string]vaults.Vault {
				key, _ := vaults.ParseKey("b/value")
				s := memvault.NewVault()
				_ = s.Set(key, "from-b")
				return map[string]vaults.Vault{"a": memvault.NewVault(), "b": s}
			}(),
			wantEnv: map[string]string{"VAL": "from-b"},
		},
		{
			name: "detects dependency cycles",
			cfg: configv1.Config{Spec: configv1.Spec{
				Vaults: []configv1.Vault{
					{Name: "a", Dependencies: []string{"b"}},
					{Name: "b", Dependencies: []string{"a"}},
				},
				Environment: map[string]string{"VAL": "((a/value))"},
			}},
			vaults: func() map[string]vaults.Vault {
				return map[string]vaults.Vault{"a": memvault.NewVault(), "b": memvault.NewVault()}
			}(),
			wantErrLike: "vault dependency cycle detected",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewService(&fakeConfigService{cfg: tc.cfg}, &fakeVaultService{vaults: tc.vaults})
			result, err := svc.Execute()

			if tc.wantErrLike != "" {
				require.Error(t, err)
				require.Contains(t, err.Error(), tc.wantErrLike)
				return
			}

			require.NoError(t, err)

			if tc.wantEnv != nil {
				require.Equal(t, tc.wantEnv, result.Spec.Environment)
			}

			if tc.wantTools != nil {
				require.Equal(t, tc.wantTools, result.Spec.Tools)
			}
		})
	}
}

func TestInterpolateNoVaultsSkipsResolution(t *testing.T) {
	cfg := configv1.Config{
		Spec: configv1.Spec{
			Vaults: []configv1.Vault{},
			Environment: map[string]string{
				"PASSWORD": "((secret/password))",
			},
		},
	}

	svc := NewService(&fakeConfigService{cfg: cfg}, &fakeVaultService{vaults: map[string]vaults.Vault{}})

	result, err := svc.Execute()
	require.NoError(t, err)
	require.Equal(t, "((secret/password))", result.Spec.Environment["PASSWORD"])
}

func TestInterpolateArbitraryValueUsesConfiguredVaults(t *testing.T) {
	key, err := vaults.ParseKey("secret/password")
	require.NoError(t, err)
	vault := memvault.NewVault()
	require.NoError(t, vault.Set(key, "resolved"))

	svc := NewService(
		&fakeConfigService{cfg: configv1.Config{Spec: configv1.Spec{
			Vaults: []configv1.Vault{{Name: "secrets"}},
		}}},
		&fakeVaultService{vaults: map[string]vaults.Vault{"secrets": vault}},
	)
	value, err := svc.Interpolate(map[string]any{"access_token": "((secret/password))"})
	require.NoError(t, err)
	require.Equal(t, map[string]any{"access_token": "resolved"}, value)
}

func TestInterpolateArbitraryValueFailsForUnresolvedVariable(t *testing.T) {
	svc := NewService(
		&fakeConfigService{cfg: configv1.Config{}},
		&fakeVaultService{vaults: map[string]vaults.Vault{}},
	)
	_, err := svc.Interpolate(map[string]any{"access_token": "((GITHUB_TOKEN))"})
	require.ErrorContains(t, err, "GITHUB_TOKEN")
}
