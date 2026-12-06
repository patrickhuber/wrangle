package config_test

import (
	"path/filepath"
	"testing"

	"github.com/patrickhuber/go-cross"
	"github.com/patrickhuber/go-cross/arch"
	crossfs "github.com/patrickhuber/go-cross/fs"
	"github.com/patrickhuber/go-cross/platform"
	"github.com/stretchr/testify/require"

	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/config"
)

type staleExistenceFS struct {
	crossfs.FS
}

func (s staleExistenceFS) Exists(string) (bool, error) {
	return false, nil
}

func TestReadFile(t *testing.T) {
	t.Run("can read yaml file", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := h.FS()

		// Write a test file first
		cfg := configv1.Config{
			ApiVersion: configv1.ApiVersion,
			Kind:       configv1.Kind,
			Spec: configv1.Spec{
				Environment: map[string]string{
					"TEST": "value",
				},
			},
		}

		filePath := "/tmp/test_read.yml"
		err := config.WriteFile(fs, filePath, cfg)
		require.NoError(t, err)

		readCfg, err := config.ReadFile(fs, filePath)
		require.NoError(t, err)
		require.Equal(t, cfg.ApiVersion, readCfg.ApiVersion)
		require.Equal(t, cfg.Kind, readCfg.Kind)
		require.Equal(t, cfg.Spec.Environment, readCfg.Spec.Environment)
	})

	t.Run("returns error for non-existent file", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := h.FS()

		_, err := config.ReadFile(fs, "/tmp/non_existent.yml")
		require.Error(t, err)
	})
}

func TestToolConfigurationFormats(t *testing.T) {
	for _, test := range []struct {
		name string
		file string
		want string
	}{
		{name: "yaml", file: "/tmp/config.yml", want: "tools:"},
		{name: "json", file: "/tmp/config.json", want: `"tools":`},
		{name: "toml", file: "/tmp/config.toml", want: "[[spec.tools]]"},
	} {
		t.Run(test.name, func(t *testing.T) {
			filesystem := cross.NewTest(platform.Linux, arch.AMD64).FS()
			cfg := configv1.Empty()
			cfg.Spec.Tools = []configv1.Tool{{Name: "jq", Version: "1.0"}}
			require.NoError(t, config.WriteFile(filesystem, test.file, cfg))
			data, err := filesystem.ReadFile(test.file)
			require.NoError(t, err)
			require.Contains(t, string(data), test.want)
			require.NotContains(t, string(data), "packages")
			loaded, err := config.ReadFile(filesystem, test.file)
			require.NoError(t, err)
			require.Equal(t, cfg.Spec.Tools, loaded.Spec.Tools)
		})
	}
}

func TestFeedBranchConfigurationFormats(t *testing.T) {
	for _, file := range []string{"/tmp/config.yml", "/tmp/config.json", "/tmp/config.toml"} {
		t.Run(file, func(t *testing.T) {
			filesystem := cross.NewTest(platform.Linux, arch.AMD64).FS()
			cfg := configv1.Empty()
			cfg.Spec.Feeds = []configv1.Feed{{Name: "preview", Type: "git", URI: "https://example.com/feed.git", Branch: "feature/preview"}}
			require.NoError(t, config.WriteFile(filesystem, file, cfg))
			loaded, err := config.ReadFile(filesystem, file)
			require.NoError(t, err)
			require.Equal(t, cfg.Spec.Feeds, loaded.Spec.Feeds)
		})
	}
}

func TestVaultConfigurationFormats(t *testing.T) {
	for _, test := range []struct {
		name string
		file string
		want string
	}{
		{name: "yaml", file: "/tmp/config.yml", want: "vaults:"},
		{name: "json", file: "/tmp/config.json", want: `"vaults":`},
		{name: "toml", file: "/tmp/config.toml", want: "[[spec.vaults]]"},
	} {
		t.Run(test.name, func(t *testing.T) {
			filesystem := cross.NewTest(platform.Linux, arch.AMD64).FS()
			cfg := configv1.Empty()
			cfg.Spec.Vaults = []configv1.Vault{{
				Name:         "env",
				Type:         "env",
				Properties:   map[string]any{"example": "value"},
				Dependencies: []string{"other"},
			}}
			require.NoError(t, config.WriteFile(filesystem, test.file, cfg))
			data, err := filesystem.ReadFile(test.file)
			require.NoError(t, err)
			require.Contains(t, string(data), test.want)
			require.NotContains(t, string(data), "stores")
			loaded, err := config.ReadFile(filesystem, test.file)
			require.NoError(t, err)
			require.Equal(t, cfg.Spec.Vaults, loaded.Spec.Vaults)
		})
	}
}

func TestWriteFile(t *testing.T) {
	t.Run("can write yaml file", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := h.FS()

		cfg := configv1.Config{
			ApiVersion: configv1.ApiVersion,
			Kind:       configv1.Kind,
			Spec: configv1.Spec{
				Tools: []configv1.Tool{
					{
						Name:    "test-tool",
						Version: "1.0.0",
					},
				},
			},
		}

		filePath := "/tmp/test_write.yml"
		err := config.WriteFile(fs, filePath, cfg)
		require.NoError(t, err)

		exists, err := fs.Exists(filePath)
		require.NoError(t, err)
		require.True(t, exists)

		// Verify content
		readCfg, err := config.ReadFile(fs, filePath)
		require.NoError(t, err)
		require.Equal(t, cfg.ApiVersion, readCfg.ApiVersion)
		require.Equal(t, len(cfg.Spec.Tools), len(readCfg.Spec.Tools))
		require.Equal(t, cfg.Spec.Tools[0].Name, readCfg.Spec.Tools[0].Name)
	})

	t.Run("can write json file", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := h.FS()

		cfg := configv1.Config{
			ApiVersion: configv1.ApiVersion,
			Kind:       configv1.Kind,
			Spec: configv1.Spec{
				Tools: []configv1.Tool{
					{
						Name:    "test-tool",
						Version: "1.0.0",
					},
				},
			},
		}

		filePath := "/tmp/test_write.json"
		err := config.WriteFile(fs, filePath, cfg)
		require.NoError(t, err)

		exists, err := fs.Exists(filePath)
		require.NoError(t, err)
		require.True(t, exists)

		// Verify content
		readCfg, err := config.ReadFile(fs, filePath)
		require.NoError(t, err)
		require.Equal(t, cfg.ApiVersion, readCfg.ApiVersion)
		require.Equal(t, len(cfg.Spec.Tools), len(readCfg.Spec.Tools))
		require.Equal(t, cfg.Spec.Tools[0].Name, readCfg.Spec.Tools[0].Name)
	})
}

func TestWriteFileIfNotExists(t *testing.T) {
	t.Run("creates file when it doesn't exist", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := h.FS()

		filePath := "/tmp/write_if_not_exists.yml"
		defaultFactory := func() (configv1.Config, error) {
			return configv1.Config{
				ApiVersion: configv1.ApiVersion,
				Kind:       configv1.Kind,
				Spec: configv1.Spec{
					Environment: map[string]string{
						"NEW": "value",
					},
				},
			}, nil
		}

		err := config.WriteFileIfNotExists(fs, filePath, defaultFactory)
		require.NoError(t, err)

		exists, err := fs.Exists(filePath)
		require.NoError(t, err)
		require.True(t, exists)

		readCfg, err := config.ReadFile(fs, filePath)
		require.NoError(t, err)
		require.Equal(t, "value", readCfg.Spec.Environment["NEW"])
	})

	t.Run("doesn't overwrite existing file", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := h.FS()

		filePath := "/tmp/existing_write_if_not_exists.yml"
		originalCfg := configv1.Config{
			ApiVersion: configv1.ApiVersion,
			Kind:       configv1.Kind,
			Spec: configv1.Spec{
				Environment: map[string]string{
					"ORIGINAL": "value",
				},
			},
		}

		// Write original file
		err := config.WriteFile(fs, filePath, originalCfg)
		require.NoError(t, err)

		defaultFactory := func() (configv1.Config, error) {
			return configv1.Config{
				ApiVersion: configv1.ApiVersion,
				Kind:       configv1.Kind,
				Spec: configv1.Spec{
					Environment: map[string]string{
						"DEFAULT": "value",
					},
				},
			}, nil
		}

		err = config.WriteFileIfNotExists(fs, filePath, defaultFactory)
		require.NoError(t, err)

		// Verify original content is preserved
		readCfg, err := config.ReadFile(fs, filePath)
		require.NoError(t, err)
		require.Equal(t, "value", readCfg.Spec.Environment["ORIGINAL"])
		require.NotContains(t, readCfg.Spec.Environment, "DEFAULT")
	})

	t.Run("does not overwrite a file created after the existence check", func(t *testing.T) {
		filesystem := crossfs.New()
		file := filepath.Join(t.TempDir(), "config.json")
		require.NoError(t, config.WriteFile(filesystem, file, configv1.Config{Kind: "original"}))
		err := config.WriteFileIfNotExists(staleExistenceFS{filesystem}, file, func() (configv1.Config, error) {
			return configv1.Config{Kind: "replacement"}, nil
		})
		require.NoError(t, err)
		cfg, err := config.ReadFile(filesystem, file)
		require.NoError(t, err)
		require.Equal(t, "original", cfg.Kind)
	})
}

func TestGetEncoding(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		expected config.Encoding
		hasError bool
	}{
		{
			name:     "yaml extension",
			filename: "config.yaml",
			expected: config.Yaml,
			hasError: false,
		},
		{
			name:     "yml extension",
			filename: "config.yml",
			expected: config.Yaml,
			hasError: false,
		},
		{
			name:     "json extension",
			filename: "config.json",
			expected: config.Json,
			hasError: false,
		},
		{
			name:     "uppercase yaml",
			filename: "config.YAML",
			expected: config.Yaml,
			hasError: false,
		},
		{
			name:     "uppercase json",
			filename: "config.JSON",
			expected: config.Json,
			hasError: false,
		},
		{
			name:     "unsupported extension",
			filename: "config.txt",
			expected: "",
			hasError: true,
		},
		{
			name:     "no extension",
			filename: "config",
			expected: "",
			hasError: true,
		},
		{
			name:     "with path",
			filename: filepath.Join("path", "to", "config.yml"),
			expected: config.Yaml,
			hasError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: getEncoding is not exported, so we test it indirectly through file operations
			h := cross.NewTest(platform.Linux, arch.AMD64)
			fs := h.FS()

			cfg := configv1.Config{
				ApiVersion: configv1.ApiVersion,
				Kind:       configv1.Kind,
			}

			err := config.WriteFile(fs, "/tmp/"+tt.filename, cfg)
			if tt.hasError {
				require.Error(t, err)
				if !tt.hasError {
					require.Contains(t, err.Error(), "unable to determine encoding")
				}
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestVariables(t *testing.T) {
	t.Run("can write and read config with certificate variable", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := h.FS()

		cfg := configv1.Config{
			ApiVersion: configv1.ApiVersion,
			Kind:       configv1.Kind,
			Spec: configv1.Spec{
				Variables: []configv1.Variable{
					{
						Name: "my-cert",
						Type: configv1.VariableTypeCertificate,
						Options: map[string]any{
							"common_name":       "example.com",
							"organization":      "Example Org",
							"alternative_names": []any{"www.example.com", "api.example.com"},
							"is_ca":             false,
							"duration":          365,
							"key_length":        2048,
						},
					},
				},
			},
		}

		filePath := "/tmp/config_cert.yml"
		err := config.WriteFile(fs, filePath, cfg)
		require.NoError(t, err)

		readCfg, err := config.ReadFile(fs, filePath)
		require.NoError(t, err)
		require.Len(t, readCfg.Spec.Variables, 1)
		require.Equal(t, "my-cert", readCfg.Spec.Variables[0].Name)
		require.Equal(t, configv1.VariableTypeCertificate, readCfg.Spec.Variables[0].Type)
		require.Equal(t, "example.com", readCfg.Spec.Variables[0].Options["common_name"])
	})

	t.Run("can write and read config with password variable", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := h.FS()

		cfg := configv1.Config{
			ApiVersion: configv1.ApiVersion,
			Kind:       configv1.Kind,
			Spec: configv1.Spec{
				Variables: []configv1.Variable{
					{
						Name: "my-password",
						Type: configv1.VariableTypePassword,
						Options: map[string]any{
							"length": 32,
						},
					},
				},
			},
		}

		filePath := "/tmp/config_password.yml"
		err := config.WriteFile(fs, filePath, cfg)
		require.NoError(t, err)

		readCfg, err := config.ReadFile(fs, filePath)
		require.NoError(t, err)
		require.Len(t, readCfg.Spec.Variables, 1)
		require.Equal(t, "my-password", readCfg.Spec.Variables[0].Name)
		require.Equal(t, configv1.VariableTypePassword, readCfg.Spec.Variables[0].Type)
		require.Equal(t, 32, readCfg.Spec.Variables[0].Options["length"])
	})

	t.Run("can write and read config with rsa variable", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := h.FS()

		cfg := configv1.Config{
			ApiVersion: configv1.ApiVersion,
			Kind:       configv1.Kind,
			Spec: configv1.Spec{
				Variables: []configv1.Variable{
					{
						Name: "my-rsa-key",
						Type: configv1.VariableTypeRSA,
						Options: map[string]any{
							"key_length": 4096,
						},
					},
				},
			},
		}

		filePath := "/tmp/config_rsa.yml"
		err := config.WriteFile(fs, filePath, cfg)
		require.NoError(t, err)

		readCfg, err := config.ReadFile(fs, filePath)
		require.NoError(t, err)
		require.Len(t, readCfg.Spec.Variables, 1)
		require.Equal(t, "my-rsa-key", readCfg.Spec.Variables[0].Name)
		require.Equal(t, configv1.VariableTypeRSA, readCfg.Spec.Variables[0].Type)
		require.Equal(t, 4096, readCfg.Spec.Variables[0].Options["key_length"])
	})

	t.Run("can write and read config with ssh variable", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := h.FS()

		cfg := configv1.Config{
			ApiVersion: configv1.ApiVersion,
			Kind:       configv1.Kind,
			Spec: configv1.Spec{
				Variables: []configv1.Variable{
					{
						Name: "my-ssh-key",
						Type: configv1.VariableTypeSSH,
						Options: map[string]any{
							"comment": "admin@example.com",
						},
					},
				},
			},
		}

		filePath := "/tmp/config_ssh.yml"
		err := config.WriteFile(fs, filePath, cfg)
		require.NoError(t, err)

		readCfg, err := config.ReadFile(fs, filePath)
		require.NoError(t, err)
		require.Len(t, readCfg.Spec.Variables, 1)
		require.Equal(t, "my-ssh-key", readCfg.Spec.Variables[0].Name)
		require.Equal(t, configv1.VariableTypeSSH, readCfg.Spec.Variables[0].Type)
		require.Equal(t, "admin@example.com", readCfg.Spec.Variables[0].Options["comment"])
	})

	t.Run("can write and read config with multiple variables", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := h.FS()

		cfg := configv1.Config{
			ApiVersion: configv1.ApiVersion,
			Kind:       configv1.Kind,
			Spec: configv1.Spec{
				Variables: []configv1.Variable{
					{
						Name: "ca-cert",
						Type: configv1.VariableTypeCertificate,
						Options: map[string]any{
							"common_name": "My CA",
							"is_ca":       true,
						},
					},
					{
						Name: "db-password",
						Type: configv1.VariableTypePassword,
						Options: map[string]any{
							"length": 24,
						},
					},
					{
						Name: "deploy-key",
						Type: configv1.VariableTypeSSH,
						Options: map[string]any{
							"comment": "deploy",
						},
					},
				},
			},
		}

		filePath := "/tmp/config_multi.yml"
		err := config.WriteFile(fs, filePath, cfg)
		require.NoError(t, err)

		readCfg, err := config.ReadFile(fs, filePath)
		require.NoError(t, err)
		require.Len(t, readCfg.Spec.Variables, 3)
		require.Equal(t, "ca-cert", readCfg.Spec.Variables[0].Name)
		require.Equal(t, "db-password", readCfg.Spec.Variables[1].Name)
		require.Equal(t, "deploy-key", readCfg.Spec.Variables[2].Name)
	})

	t.Run("can write and read config with certificate variable using ca reference", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := h.FS()

		cfg := configv1.Config{
			ApiVersion: configv1.ApiVersion,
			Kind:       configv1.Kind,
			Spec: configv1.Spec{
				Variables: []configv1.Variable{
					{
						Name: "root-ca",
						Type: configv1.VariableTypeCertificate,
						Options: map[string]any{
							"common_name": "Root CA",
							"is_ca":       true,
						},
					},
					{
						Name: "server-cert",
						Type: configv1.VariableTypeCertificate,
						Options: map[string]any{
							"ca":                 "root-ca",
							"common_name":        "server.example.com",
							"extended_key_usage": []any{"server_auth"},
						},
					},
				},
			},
		}

		filePath := "/tmp/config_ca_ref.yml"
		err := config.WriteFile(fs, filePath, cfg)
		require.NoError(t, err)

		readCfg, err := config.ReadFile(fs, filePath)
		require.NoError(t, err)
		require.Len(t, readCfg.Spec.Variables, 2)
		// Verify the root CA variable
		require.Equal(t, "root-ca", readCfg.Spec.Variables[0].Name)
		require.Equal(t, "Root CA", readCfg.Spec.Variables[0].Options["common_name"])
		require.Equal(t, true, readCfg.Spec.Variables[0].Options["is_ca"])
		// Verify the server certificate variable references the root CA
		require.Equal(t, "server-cert", readCfg.Spec.Variables[1].Name)
		require.Equal(t, "root-ca", readCfg.Spec.Variables[1].Options["ca"])
		require.Equal(t, "server.example.com", readCfg.Spec.Variables[1].Options["common_name"])
	})

	t.Run("can write and read config with json format", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := h.FS()

		cfg := configv1.Config{
			ApiVersion: configv1.ApiVersion,
			Kind:       configv1.Kind,
			Spec: configv1.Spec{
				Variables: []configv1.Variable{
					{
						Name: "json-password",
						Type: configv1.VariableTypePassword,
						Options: map[string]any{
							"length": 16,
						},
					},
				},
			},
		}

		filePath := "/tmp/config_variables.json"
		err := config.WriteFile(fs, filePath, cfg)
		require.NoError(t, err)

		readCfg, err := config.ReadFile(fs, filePath)
		require.NoError(t, err)
		require.Len(t, readCfg.Spec.Variables, 1)
		require.Equal(t, "json-password", readCfg.Spec.Variables[0].Name)
	})
}
