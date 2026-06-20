package get

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"

	"github.com/suzuki-shunsuke/ghtkn-go-sdk/ghtkn"
)

type skipAccountPickerBrowser struct {
	browser ghtkn.Browser
}

func (b *skipAccountPickerBrowser) Open(ctx context.Context, logger *slog.Logger, rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("parse the device-flow URL: %w", err)
	}
	q := u.Query()
	q.Set("skip_account_picker", "true")
	u.RawQuery = q.Encode()
	return b.browser.Open(ctx, logger, u.String())
}

// Available preserves the SDK browser availability check when the wrapped
// browser supports it.
func (b *skipAccountPickerBrowser) Available() bool {
	available, ok := b.browser.(interface{ Available() bool })
	return !ok || available.Available()
}
