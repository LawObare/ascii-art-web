package banner

import (
	"testing"
)

func TestLoadBannerValidation(t *testing.T) {
	_, err := LoadBanner("non_existent_banner_file_xyz")
	if err == nil {
		t.Error("Expected error when trying to fetch an invalid banner file style layout")
	}
}