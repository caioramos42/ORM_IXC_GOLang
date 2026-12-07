package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnvLoadsQuotedValuesWithoutOverwritingEnvironment(t *testing.T) {
	t.Setenv("IXC_HOST", "environment.example")
	const tokenKey = "ORM_IXC_TEST_DOTENV_TOKEN"
	previousToken, hadPreviousToken := os.LookupEnv(tokenKey)
	if err := os.Unsetenv(tokenKey); err != nil {
		t.Fatalf("unset test variable: %v", err)
	}
	t.Cleanup(func() {
		if hadPreviousToken {
			_ = os.Setenv(tokenKey, previousToken)
		} else {
			_ = os.Unsetenv(tokenKey)
		}
	})

	envPath := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(envPath, []byte(
		"# local settings\nIXC_HOST = \"file.example\"\n"+tokenKey+" = 'file token'\n",
	), 0600); err != nil {
		t.Fatalf("write temporary .env: %v", err)
	}

	if err := LoadDotEnv(envPath); err != nil {
		t.Fatalf("LoadDotEnv() error = %v", err)
	}
	if got, want := os.Getenv("IXC_HOST"), "environment.example"; got != want {
		t.Errorf("IXC_HOST = %q; want existing environment value %q", got, want)
	}
	if got, want := os.Getenv(tokenKey), "file token"; got != want {
		t.Errorf("%s = %q; want %q", tokenKey, got, want)
	}
}

func TestLoadDotEnvReportsInvalidAssignment(t *testing.T) {
	envPath := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(envPath, []byte("INVALID_LINE\n"), 0600); err != nil {
		t.Fatalf("write temporary .env: %v", err)
	}

	if err := LoadDotEnv(envPath); err == nil {
		t.Fatal("LoadDotEnv() should reject lines without an assignment")
	}
}
