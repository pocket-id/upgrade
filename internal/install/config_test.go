package install

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setRequiredEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("ENCRYPTION_KEY", "0123456789abcdef")
}

func TestLoadConfigSharedFilesystem(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("FILE_BACKEND", "shared-filesystem")

	cfg, err := LoadConfig()
	require.NoError(t, err)
	assert.Equal(t, "filesystem", cfg.FileBackend)
	assert.Equal(t, "data/uploads", cfg.UploadPath)
}

func TestLoadConfigFrancisRuntimeAddress(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("FRANCIS_RUNTIME_ADDRESS", "francis-0:7571, francis-1:7571")
	t.Setenv("FRANCIS_HOST_PSK", " 0123456789abcdef0123456789abcdef ")

	cfg, err := LoadConfig()
	require.NoError(t, err)
	assert.Equal(t, []string{"francis-0:7571", "francis-1:7571"}, cfg.FrancisAddresses)
	assert.Equal(t, []byte("0123456789abcdef0123456789abcdef"), cfg.FrancisHostPSK)
}

func TestLoadConfigRejectsRenamedFrancisHost(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("EXPERIMENTAL_FRANCIS_HOST", "francis-0:7571")

	_, err := LoadConfig()
	require.ErrorContains(t, err, "FRANCIS_RUNTIME_ADDRESS")

	// Once renamed, a leftover old variable is ignored like Pocket ID ignores it
	t.Setenv("FRANCIS_RUNTIME_ADDRESS", "embedded")
	cfg, err := LoadConfig()
	require.NoError(t, err)
	assert.Empty(t, cfg.FrancisAddresses)
}
