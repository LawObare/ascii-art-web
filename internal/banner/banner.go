package banner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LoadBanner reads a banner file from the assets folder and cleans its contents into slices.
func LoadBanner(bannerType string) ([]string, error) {
	bannerFile := bannerType + ".txt"

	// Check fallback paths so tests run correctly from sub-directories too
	pathsToTry := []string{
		filepath.Join("assets", bannerFile),
		filepath.Join("..", "..", "assets", bannerFile),
	}

	var bannerBytes []byte
	var err error
	for _, path := range pathsToTry {
		bannerBytes, err = os.ReadFile(path)
		if err == nil {
			break
		}
	}

	if err != nil {
		return nil, fmt.Errorf("Error reading banner file")
	}

	// Normalize carriage returns (\r\n) from Windows environments
	bannerContent := strings.ReplaceAll(string(bannerBytes), "\r\n", "\n")
	return strings.Split(bannerContent, "\n"), nil
}
