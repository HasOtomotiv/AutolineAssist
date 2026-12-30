package invoice

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/NetYazilim/edoc-bridge/pkg/efinans"
	"github.com/NetYazilim/edoc-bridge/pkg/elogo"
)

var (
	// ErrNotConfigured means that there is no usable edoc.toml.
	ErrNotConfigured = errors.New("e-document integrator is not configured")
	// ErrNotFound means that the integrator has no invoice with this ETTN.
	ErrNotFound = errors.New("invoice not found")
)

const requestTimeout = 90 * time.Second

// Config holds the integrator account (edoc.toml).
type Config struct {
	Provider string // "elogo" or "efinans"
	User     string
	Password string
	VKN      string // tax number of the receiving company, eFinans only
	URL      string // optional, overrides the production address
	UserURL  string // optional, eFinans login service
}

// LoadConfig reads the file. A missing file returns ErrNotConfigured.
func LoadConfig(file string) (Config, error) {
	var c Config
	if _, err := toml.DecodeFile(file, &c); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return c, ErrNotConfigured
		}
		return c, fmt.Errorf("read %s: %w", file, err)
	}
	return c, c.validate()
}

func (c Config) validate() error {
	switch {
	case c.User == "" || c.Password == "":
		return fmt.Errorf("%w: user and password are required", ErrNotConfigured)
	case c.Provider == "elogo":
		return nil
	case c.Provider == "efinans" && c.VKN == "":
		return fmt.Errorf("%w: vkn is required for efinans", ErrNotConfigured)
	case c.Provider == "efinans":
		return nil
	}
	return fmt.Errorf("%w: unknown provider %q", ErrNotConfigured, c.Provider)
}

// Fetch downloads and parses the incoming invoice with the given ETTN. It only
// reads: the document is not marked as received.
func (c Config) Fetch(ctx context.Context, ettn string) (*Invoice, error) {
	if err := c.validate(); err != nil {
		return nil, err
	}
	var data []byte
	var err error
	if c.Provider == "elogo" {
		data, err = c.fetchELogo(ettn)
	} else {
		data, err = c.fetchEFinans(ctx, ettn)
	}
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, ErrNotFound
	}
	return Parse(data)
}

func (c Config) fetchELogo(ettn string) ([]byte, error) {
	url := c.URL
	if url == "" {
		url = elogo.DefaultURL
	}
	cl := elogo.New(url, requestTimeout, elogo.WithRetries(2))
	if err := cl.Login(c.User, c.Password); err != nil {
		return nil, err
	}
	defer cl.Logout()
	data, err := cl.DocumentData("EINVOICE", "UBL", ettn)
	if errors.Is(err, elogo.ErrNoDocument) {
		return nil, ErrNotFound
	}
	return data, err
}

func (c Config) fetchEFinans(ctx context.Context, ettn string) ([]byte, error) {
	url := c.URL
	if url == "" {
		url = efinans.DefaultConnectorURL
	}
	opts := []efinans.Option{efinans.WithRetries(2)}
	if c.UserURL != "" {
		opts = append(opts, efinans.WithUserURL(c.UserURL))
	}
	cl := efinans.New(url, requestTimeout, opts...)
	if err := cl.Login(c.User, c.Password); err != nil {
		return nil, err
	}
	return cl.DownloadIncoming(ctx, c.VKN, "FATURA", "UBL", ettn, true)
}
