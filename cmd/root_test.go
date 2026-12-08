// SPDX-License-Identifier: GPL-2.0-or-later
// SPDX-FileCopyrightText: Copyright SUSE LLC

package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type connectionSettings struct {
	url, username, password string
}

// resolveConnection runs the real root command with args and returns the connection settings that
// generateCobblerClient would use (without logging in).
func resolveConnection(t *testing.T, args ...string) (connectionSettings, error) {
	t.Helper()
	viper.Reset()
	cfgFile = ""
	serverPasswordFile = ""
	t.Cleanup(func() {
		viper.Reset()
		cfgFile = ""
		serverPasswordFile = ""
	})
	// Keep the real home directory's config file out of the picture.
	t.Setenv("HOME", t.TempDir())

	var got connectionSettings
	rootCmd := NewRootCmd()
	rootCmd.AddCommand(&cobra.Command{
		Use: "resolve-connection",
		RunE: func(cmd *cobra.Command, _ []string) error {
			initConfig()
			got.url = viper.GetString("server_url")
			got.username = viper.GetString("server_username")
			got.password = viper.GetString("server_password")
			if serverPasswordFile != "" {
				password, err := readPasswordFile(serverPasswordFile)
				if err != nil {
					return err
				}
				got.password = password
			}
			return nil
		},
	})
	rootCmd.SetOut(&strings.Builder{})
	rootCmd.SetErr(&strings.Builder{})
	rootCmd.SetArgs(append([]string{"resolve-connection"}, args...))
	err := rootCmd.Execute()
	return got, err
}

func writeFile(t *testing.T, name, content string, mode os.FileMode) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	return path
}

func Test_ConnectionDefaults(t *testing.T) {
	got, err := resolveConnection(t)
	if err != nil {
		t.Fatal(err)
	}
	want := connectionSettings{"http://127.0.0.1/cobbler_api", "cobbler", "cobbler"}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func Test_ConnectionYamlOnlyStillWorks(t *testing.T) {
	cfg := writeFile(t, "c.yaml",
		"server_url: http://yaml/\nserver_username: yu\nserver_password: yp\n", 0o600)
	got, err := resolveConnection(t, "--config", cfg)
	if err != nil {
		t.Fatal(err)
	}
	want := connectionSettings{"http://yaml/", "yu", "yp"}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func Test_ConnectionEnvOverridesYaml(t *testing.T) {
	cfg := writeFile(t, "c.yaml",
		"server_url: http://yaml/\nserver_username: yu\nserver_password: yp\n", 0o600)
	t.Setenv("SERVER_URL", "http://env/")
	t.Setenv("SERVER_USERNAME", "eu")
	t.Setenv("SERVER_PASSWORD", "ep")
	got, err := resolveConnection(t, "--config", cfg)
	if err != nil {
		t.Fatal(err)
	}
	want := connectionSettings{"http://env/", "eu", "ep"}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func Test_ConnectionFlagsOverrideEnvAndYaml(t *testing.T) {
	cfg := writeFile(t, "c.yaml",
		"server_url: http://yaml/\nserver_username: yu\nserver_password: yp\n", 0o600)
	t.Setenv("SERVER_URL", "http://env/")
	t.Setenv("SERVER_USERNAME", "eu")
	t.Setenv("SERVER_PASSWORD", "ep")
	got, err := resolveConnection(t, "--config", cfg,
		"--server-url", "http://flag/", "--server-username", "fu", "--server-password", "fp")
	if err != nil {
		t.Fatal(err)
	}
	want := connectionSettings{"http://flag/", "fu", "fp"}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func Test_ConnectionPartialFlagKeepsOtherSources(t *testing.T) {
	cfg := writeFile(t, "c.yaml",
		"server_url: http://yaml/\nserver_username: yu\nserver_password: yp\n", 0o600)
	got, err := resolveConnection(t, "--config", cfg, "--server-username", "fu")
	if err != nil {
		t.Fatal(err)
	}
	want := connectionSettings{"http://yaml/", "fu", "yp"}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func Test_ConnectionPasswordFile(t *testing.T) {
	for name, content := range map[string]string{
		"plain":       "secret",
		"newline":     "secret\n",
		"crlf":        "secret\r\n",
		"only-one-nl": "secret\n\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("SERVER_PASSWORD", "ep")
			path := writeFile(t, "pw", content, 0o600)
			got, err := resolveConnection(t, "--server-password-file", path)
			if err != nil {
				t.Fatal(err)
			}
			want := "secret"
			if name == "only-one-nl" {
				want = "secret\n"
			}
			if got.password != want {
				t.Fatalf("password %q, want %q", got.password, want)
			}
		})
	}
}

func Test_ConnectionPasswordFileErrors(t *testing.T) {
	if _, err := resolveConnection(t, "--server-password-file", "/does/not/exist"); err == nil {
		t.Fatal("expected error for missing password file")
	}
	empty := writeFile(t, "empty", "\n", 0o600)
	if _, err := resolveConnection(t, "--server-password-file", empty); err == nil {
		t.Fatal("expected error for empty password file")
	}
}

func Test_ConnectionPasswordFlagsMutuallyExclusive(t *testing.T) {
	path := writeFile(t, "pw", "secret", 0o600)
	_, err := resolveConnection(t, "--server-password", "x", "--server-password-file", path)
	if err == nil {
		t.Fatal("expected error when both password flags are set")
	}
}

func Test_ConnectionPasswordFileLoosePermissionsOnlyWarn(t *testing.T) {
	path := writeFile(t, "pw", "secret", 0o644)
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := resolveConnection(t, "--server-password-file", path)
	if err != nil {
		t.Fatal(err)
	}
	if got.password != "secret" {
		t.Fatalf("password %q, want secret", got.password)
	}
}

func Test_GlobalFlagsAreNotFindCriteria(t *testing.T) {
	for _, name := range []string{
		"config", "verbose", "server-url", "server-username", "server-password", "server-password-file",
	} {
		if !globalFlagNames[name] {
			t.Errorf("%s is missing from globalFlagNames", name)
		}
	}
}
