package terraform

import (
	"fmt"
	"runtime"
)

type ProviderConfig struct {
	Key       string
	Version   string
	ConfigDir string
}

func (c *ProviderConfig) GetDownloadUrl() string {
	return c.downloadUrl(runtime.GOOS, runtime.GOARCH)
}

// GetFallbackDownloadUrl returns the darwin_amd64 build on Apple Silicon, for
// old provider versions released without a darwin_arm64 build (runs under Rosetta).
func (c *ProviderConfig) GetFallbackDownloadUrl() (string, bool) {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		return "", false
	}
	return c.downloadUrl("darwin", "amd64"), true
}

func (c *ProviderConfig) downloadUrl(goos, arch string) string {
	return fmt.Sprintf(
		"https://releases.hashicorp.com/terraform-provider-%s/%s/terraform-provider-%s_%s_%s_%s.zip",
		c.Key,
		c.Version,
		c.Key,
		c.Version,
		goos,
		arch,
	)
}

func (c *ProviderConfig) GetBinaryName() string {
	return fmt.Sprintf("terraform-provider-%s_v%s", c.Key, c.Version)
}
