package monitoring

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"
)

const keyName = "EKLUNDLABS_MONITORING_KEY"

// install trades a one-time setup code from the site's page in Monitoring
// for the site's key, writes it to .env and sends a test ping.
type install struct{ m *Monitoring }

func (*install) Name() string { return "eklundlabs-monitoring:install" }
func (*install) Description() string {
	return "Connect this application to Eklund Labs Monitoring with a setup code"
}

func (*install) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "CODE", Description: "The setup code from the site's page in Monitoring (elms_...)", Required: true},
	}
}

func (i *install) Run(ctx context.Context, c *console.Console) error {
	var answer struct {
		Key   string `json:"key"`
		Error string `json:"error"`
		Site  site   `json:"site"`
	}
	status, err := i.m.post(ctx, "/ingest/setup", "", map[string]string{"code": c.Args[0]}, &answer)
	if err != nil {
		return fmt.Errorf("Monitoring at %s couldn't be reached: %w", i.m.url, err)
	}
	if status != http.StatusOK || answer.Key == "" {
		return errors.New("the setup code is unknown, used or expired: copy a new prompt from Monitoring")
	}

	if err := setEnv(filepath.Join(i.m.basePath, ".env"), keyName, answer.Key, true); err != nil {
		return err
	}
	// .env.example names the variable without its value
	if err := setEnv(filepath.Join(i.m.basePath, ".env.example"), keyName, "", false); err != nil {
		return err
	}
	c.Successf("Connected to %s. The key is in .env.", answer.Site.Name)

	i.m.key = answer.Key

	return (&test{i.m}).Run(ctx, c)
}

// test sends a ping with the key, so the site's page in Monitoring shows
// the connection, and says what is wrong when it fails.
type test struct{ m *Monitoring }

func (*test) Name() string        { return "eklundlabs-monitoring:test" }
func (*test) Description() string { return "Send a test ping to Eklund Labs Monitoring" }

func (t *test) Run(ctx context.Context, c *console.Console) error {
	if t.m.key == "" {
		return errors.New(keyName + " is not set: copy the key from the site's page in Monitoring into .env")
	}

	host, _ := os.Hostname()
	var answer struct {
		Site  site   `json:"site"`
		Error string `json:"error"`
	}
	status, err := t.m.post(ctx, "/ingest/ping", t.m.key, map[string]string{
		"stack":   "laravel-go",
		"sdk":     sdk(),
		"env":     t.m.env,
		"host":    host,
		"go":      strings.TrimPrefix(runtime.Version(), "go"),
		"laravel": laravel.Version,
	}, &answer)
	if err != nil {
		return fmt.Errorf("Monitoring at %s couldn't be reached: %w", t.m.url, err)
	}
	if status == http.StatusUnauthorized {
		return errors.New("Monitoring doesn't know the key in " + keyName + ": copy it again from the site's page")
	}
	if status != http.StatusOK {
		return fmt.Errorf("Monitoring answered %d: %s", status, answer.Error)
	}
	c.Successf("Test ping received. This application reports to %s.", answer.Site.Name)

	return nil
}

type site struct {
	Name string `json:"name"`
}

func (m *Monitoring) post(ctx context.Context, path, key string, body any, answer any) (int, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.url+path, bytes.NewReader(payload))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	// not the application's client: its requests are traced, and this one
	// shouldn't show up as the application's own
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	_ = json.Unmarshal(raw, answer)

	return res.StatusCode, nil
}

// setEnv sets name in the env file at path: in place when the file already
// names it, and at the end otherwise. A file that doesn't exist is created
// only when create is set. A name the file already has is left alone when
// value is empty.
func setEnv(path, name, value string, create bool) error {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if !create {
			return nil
		}
	} else if err != nil {
		return err
	}

	content := string(raw)
	line := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(name) + `=.*$`)
	switch {
	case line.MatchString(content):
		if value == "" {
			return nil
		}
		content = line.ReplaceAllLiteralString(content, name+"="+value)
	default:
		if content != "" && !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += name + "=" + value + "\n"
	}

	return os.WriteFile(path, []byte(content), 0o600)
}
