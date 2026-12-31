package invoice

import (
	"context"
	"errors"
	"fmt"
	"html"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/NetYazilim/edoc-bridge/pkg/efinans"
	"github.com/NetYazilim/edoc-bridge/pkg/elogo"
)

var (
	// ErrNotConfigured means that there is no usable [edoc] section.
	ErrNotConfigured = errors.New("e-document integrator is not configured")
	// ErrNotFound means that the integrator has no invoice with this ETTN.
	ErrNotFound = errors.New("invoice not found")
)

const requestTimeout = 90 * time.Second

// Config holds the integrator account, the [edoc] section of the config file.
type Config struct {
	Provider string // "elogo" or "efinans"
	User     string
	Password string
	VKN      string // tax number of the receiving company, eFinans only
	URL      string // optional, overrides the production address
	UserURL  string // optional, eFinans login service
}

// LoadConfig reads the [edoc] section of the file. Without it ErrNotConfigured is
// returned.
func LoadConfig(file string) (Config, error) {
	var f struct {
		Edoc Config
	}
	if _, err := toml.DecodeFile(file, &f); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return f.Edoc, ErrNotConfigured
		}
		return f.Edoc, fmt.Errorf("read %s: %w", file, err)
	}
	return f.Edoc, f.Edoc.validate()
}

func (c Config) validate() error {
	switch {
	case c.User == "" || c.Password == "":
		return fmt.Errorf("%w: user and password are required in [edoc]", ErrNotConfigured)
	case c.Provider == "elogo":
		return nil
	case c.Provider == "efinans" && c.VKN == "":
		return fmt.Errorf("%w: vkn is required in [edoc] for efinans", ErrNotConfigured)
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
		return nil, readableFault(err)
	}
	if len(data) == 0 {
		return nil, ErrNotFound
	}
	return Parse(data)
}

var (
	faultString = regexp.MustCompile(`(?s)<faultstring[^>]*>(.*?)</faultstring>`)
	faultCode   = regexp.MustCompile(`<faultcode[^>]*>(?:\w+:)?(.*?)</faultcode>`)
)

// readableFault replaces a raw SOAP fault in the error text by its message.
func readableFault(err error) error {
	text := err.Error()
	fault := faultString.FindStringSubmatch(text)
	if fault == nil {
		return err
	}
	prefix, _, _ := strings.Cut(text, "<")
	message := strings.TrimSpace(html.UnescapeString(fault[1]))
	if code := faultCode.FindStringSubmatch(text); code != nil {
		message += " (" + code[1] + ")"
	}
	return errors.New(prefix + message)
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
