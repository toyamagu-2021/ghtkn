package get

import (
	"context"
	"log/slog"
	"testing"
)

type recordingBrowser struct {
	url       string
	available bool
}

func (b *recordingBrowser) Open(_ context.Context, _ *slog.Logger, rawURL string) error {
	b.url = rawURL
	return nil
}

func (b *recordingBrowser) Available() bool {
	return b.available
}

func TestSkipAccountPickerBrowser(t *testing.T) {
	t.Parallel()
	browser := &recordingBrowser{available: true}
	wrapper := &skipAccountPickerBrowser{browser: browser}
	if err := wrapper.Open(t.Context(), slog.Default(), "https://github.com/login/device?existing=value&skip_account_picker=false"); err != nil {
		t.Fatal(err)
	}
	const want = "https://github.com/login/device?existing=value&skip_account_picker=true"
	if browser.url != want {
		t.Errorf("Open() URL = %q, want %q", browser.url, want)
	}
	if !wrapper.Available() {
		t.Error("Available() = false, want true")
	}
}
