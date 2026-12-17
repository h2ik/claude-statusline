package components

import (
	"strings"
	"testing"

	"github.com/h2ik/claude-statusline/internal/config"
	"github.com/h2ik/claude-statusline/internal/icons"
	"github.com/h2ik/claude-statusline/internal/input"
	"github.com/h2ik/claude-statusline/internal/render"
)

// ============================================================
// ContextWindow tests
// ============================================================

func TestContextWindow_Name(t *testing.T) {
	r := render.New(nil)
	cfg := &config.Config{Components: make(map[string]config.ComponentConfig)}
	c := NewContextWindow(r, cfg, icons.New("emoji"))

	if c.Name() != "context_window" {
		t.Errorf("expected 'context_window', got %q", c.Name())
	}
}

func TestContextWindow_Render_EmptyWhenZeroPercent(t *testing.T) {
	r := render.New(nil)
	cfg := &config.Config{Components: make(map[string]config.ComponentConfig)}
	c := NewContextWindow(r, cfg, icons.New("emoji"))

	in := &input.StatusLineInput{
		ContextWindow: input.ContextWindow{
			UsedPercentage: 0,
		},
	}

	output := c.Render(in)
	if output != "" {
		t.Errorf("expected empty string when percentage is 0, got: %q", output)
	}
}

func TestContextWindow_Render_GreenZone(t *testing.T) {
	r := render.New(nil)
	cfg := &config.Config{Components: make(map[string]config.ComponentConfig)}
	c := NewContextWindow(r, cfg, icons.New("emoji"))

	in := &input.StatusLineInput{
		ContextWindow: input.ContextWindow{
			UsedPercentage: 25,
		},
	}

	output := c.Render(in)
	if !strings.Contains(output, "25%") {
		t.Errorf("expected '25%%' in output, got: %s", output)
	}
	if !strings.Contains(output, icons.New("emoji").Get(icons.Brain)) {
		t.Errorf("expected brain icon in output, got: %s", output)
	}
}

func TestContextWindow_Render_YellowZone(t *testing.T) {
	r := render.New(nil)
	cfg := &config.Config{Components: make(map[string]config.ComponentConfig)}
	c := NewContextWindow(r, cfg, icons.New("emoji"))

	in := &input.StatusLineInput{
		ContextWindow: input.ContextWindow{
			UsedPercentage: 55,
		},
	}

	output := c.Render(in)
	if !strings.Contains(output, "55%") {
		t.Errorf("expected '55%%' in output, got: %s", output)
	}
}

func TestContextWindow_Render_RedZone(t *testing.T) {
	r := render.New(nil)
	cfg := &config.Config{Components: make(map[string]config.ComponentConfig)}
	c := NewContextWindow(r, cfg, icons.New("emoji"))

	in := &input.StatusLineInput{
		ContextWindow: input.ContextWindow{
			UsedPercentage: 80,
		},
	}

	output := c.Render(in)
	if !strings.Contains(output, "80%") {
		t.Errorf("expected '80%%' in output, got: %s", output)
	}
}

func TestContextWindow_Render_WarningAt95(t *testing.T) {
	r := render.New(nil)
	cfg := &config.Config{Components: make(map[string]config.ComponentConfig)}
	c := NewContextWindow(r, cfg, icons.New("emoji"))

	in := &input.StatusLineInput{
		ContextWindow: input.ContextWindow{
			UsedPercentage: 95,
		},
	}

	output := c.Render(in)
	if !strings.Contains(output, "95%") {
		t.Errorf("expected '95%%' in output, got: %s", output)
	}
	if !strings.Contains(output, icons.New("emoji").Get(icons.Warning)) {
		t.Errorf("expected warning icon at 95%%, got: %s", output)
	}
}

func TestContextWindow_Render_WithTokenCounts(t *testing.T) {
	r := render.New(nil)
	cfg := &config.Config{Components: make(map[string]config.ComponentConfig)}
	c := NewContextWindow(r, cfg, icons.New("emoji"))

	in := &input.StatusLineInput{
		ContextWindow: input.ContextWindow{
			UsedPercentage:    45,
			ContextWindowSize: 200000,
		},
	}

	output := c.Render(in)
	if !strings.Contains(output, "45%") {
		t.Errorf("expected '45%%' in output, got: %s", output)
	}
	// 45% of 200000 = 90000 tokens = 90K
	if !strings.Contains(output, "90K/200K") {
		t.Errorf("expected '90K/200K' token count in output, got: %s", output)
	}
}

func TestContextWindow_Render_HidesTokensWhenConfigured(t *testing.T) {
	r := render.New(nil)
	falseVal := false
	cfg := &config.Config{
		Components: map[string]config.ComponentConfig{
			"context_window": {
				ShowTokens: &falseVal,
			},
		},
	}
	c := NewContextWindow(r, cfg, icons.New("emoji"))

	in := &input.StatusLineInput{
		ContextWindow: input.ContextWindow{
			UsedPercentage:    45,
			ContextWindowSize: 200000,
		},
	}

	output := c.Render(in)
	// Percentage should still be present
	if !strings.Contains(output, "45%") {
		t.Errorf("expected '45%%' in output, got: %s", output)
	}
	// Token counts should NOT be present
	if strings.Contains(output, "90K") {
		t.Errorf("expected no token count '90K' in output when show_tokens=false, got: %s", output)
	}
	if strings.Contains(output, "200K") {
		t.Errorf("expected no token count '200K' in output when show_tokens=false, got: %s", output)
	}
}

func TestContextWindow_Render_WithMillionTokens(t *testing.T) {
	r := render.New(nil)
	cfg := &config.Config{Components: make(map[string]config.ComponentConfig)}
	c := NewContextWindow(r, cfg, icons.New("emoji"))

	in := &input.StatusLineInput{
		ContextWindow: input.ContextWindow{
			UsedPercentage:    30,
			ContextWindowSize: 1000000,
		},
	}

	output := c.Render(in)
	// 30% of 1000000 = 300000 = 300K
	if !strings.Contains(output, "300K/1M") {
		t.Errorf("expected '300K/1M' token count in output, got: %s", output)
	}
}

func TestContextWindow_Render_WithFractionalMillionTokens(t *testing.T) {
	r := render.New(nil)
	cfg := &config.Config{Components: make(map[string]config.ComponentConfig)}
	c := NewContextWindow(r, cfg, icons.New("emoji"))

	in := &input.StatusLineInput{
		ContextWindow: input.ContextWindow{
			UsedPercentage:    50,
			ContextWindowSize: 1500000,
		},
	}

	output := c.Render(in)
	// 50% of 1500000 = 750000 = 750K, total = 1.5M
	if !strings.Contains(output, "750K/1.5M") {
		t.Errorf("expected '750K/1.5M' token count in output, got: %s", output)
	}
}

func TestContextWindow_Render_ShowsTokensByDefault(t *testing.T) {
	r := render.New(nil)
	// Empty config - no explicit show_tokens setting, should default to true
	cfg := &config.Config{Components: make(map[string]config.ComponentConfig)}
	c := NewContextWindow(r, cfg, icons.New("emoji"))

	in := &input.StatusLineInput{
		ContextWindow: input.ContextWindow{
			UsedPercentage:    45,
			ContextWindowSize: 200000,
		},
	}

	output := c.Render(in)
	if !strings.Contains(output, "45%") {
		t.Errorf("expected '45%%' in output, got: %s", output)
	}
	// 45% of 200000 = 90000 tokens = 90K
	if !strings.Contains(output, "90K/200K") {
		t.Errorf("expected '90K/200K' token count in output with default config, got: %s", output)
	}
}

// ============================================================
// SessionMode tests
// ============================================================

func TestSessionMode_Name(t *testing.T) {
	r := render.New(nil)
	c := NewSessionMode(r, icons.New("emoji"))

	if c.Name() != "session_mode" {
		t.Errorf("expected 'session_mode', got %q", c.Name())
	}
}

func TestSessionMode_Render_EmptyWhenNoStyle(t *testing.T) {
	r := render.New(nil)
	c := NewSessionMode(r, icons.New("emoji"))

	in := &input.StatusLineInput{
		OutputStyle: input.OutputStyle{
			Name: "",
		},
	}

	output := c.Render(in)
	if output != "" {
		t.Errorf("expected empty string when style is empty, got: %q", output)
	}
}

func TestSessionMode_Render_EmptyWhenDefault(t *testing.T) {
	r := render.New(nil)
	c := NewSessionMode(r, icons.New("emoji"))

	in := &input.StatusLineInput{
		OutputStyle: input.OutputStyle{
			Name: "default",
		},
	}

	output := c.Render(in)
	if output != "" {
		t.Errorf("expected empty string when style is 'default', got: %q", output)
	}
}

func TestSessionMode_Render_ExplanatoryStyle(t *testing.T) {
	r := render.New(nil)
	c := NewSessionMode(r, icons.New("emoji"))

	in := &input.StatusLineInput{
		OutputStyle: input.OutputStyle{
			Name: "explanatory",
		},
	}

	output := c.Render(in)
	if !strings.Contains(output, icons.New("emoji").Get(icons.Book)) {
		t.Errorf("expected book icon for 'explanatory' style, got: %s", output)
	}
	if !strings.Contains(output, "Style:") {
		t.Errorf("expected 'Style:' label in output, got: %s", output)
	}
	if !strings.Contains(output, "explanatory") {
		t.Errorf("expected 'explanatory' in output, got: %s", output)
	}
}

func TestSessionMode_Render_UnknownStyle(t *testing.T) {
	r := render.New(nil)
	c := NewSessionMode(r, icons.New("emoji"))

	in := &input.StatusLineInput{
		OutputStyle: input.OutputStyle{
			Name: "some-custom-style",
		},
	}

	output := c.Render(in)
	if !strings.Contains(output, icons.New("emoji").Get(icons.Sparkles)) {
		t.Errorf("expected sparkles icon for unknown style, got: %s", output)
	}
	if !strings.Contains(output, "some-custom-style") {
		t.Errorf("expected 'some-custom-style' in output, got: %s", output)
	}
}

func TestContextWindow_Render_UsesFullWindowNotAutoCompactPercentage(t *testing.T) {
	// Claude Code v2.1.336+ reports used_percentage against the auto-compact
	// window (here 400K). 250K of a 1M window must render as 25% and green,
	// not as 62% (yellow) or 620K.
	r := render.New(nil)
	cfg := &config.Config{Components: make(map[string]config.ComponentConfig)}
	c := NewContextWindow(r, cfg, icons.New("emoji"))
	in := &input.StatusLineInput{
		ContextWindow: input.ContextWindow{
			UsedPercentage:    62,
			ContextWindowSize: 1000000,
			CurrentUsage: &input.UsageInfo{
				InputTokens:              2000,
				CacheCreationInputTokens: 8000,
				CacheReadInputTokens:     240000,
			},
		},
	}
	out := c.Render(in)
	if !strings.Contains(out, "25%") || !strings.Contains(out, "250K/1M") {
		t.Errorf("want 25%% (250K/1M), got %q", out)
	}
	if !strings.Contains(out, r.Green("25%")) {
		t.Errorf("want green at 25%% of the full window, got %q", out)
	}
}
