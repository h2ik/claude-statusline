package components

import (
	"fmt"

	"github.com/h2ik/claude-statusline/internal/config"
	"github.com/h2ik/claude-statusline/internal/icons"
	"github.com/h2ik/claude-statusline/internal/input"
	"github.com/h2ik/claude-statusline/internal/render"
)

// ContextWindow displays the context window usage percentage with color-coded
// thresholds: green (<50%), yellow (50-74%), red (75-89%), and red + warning (90%+).
type ContextWindow struct {
	renderer *render.Renderer
	config   *config.Config
	icons    icons.IconSet
}

// NewContextWindow creates a new ContextWindow component.
func NewContextWindow(r *render.Renderer, cfg *config.Config, ic icons.IconSet) *ContextWindow {
	return &ContextWindow{renderer: r, config: cfg, icons: ic}
}

// Name returns the component identifier.
func (c *ContextWindow) Name() string {
	return "context_window"
}

// Render produces the context window usage string, colored by severity.
func (c *ContextWindow) Render(in *input.StatusLineInput) string {
	size := in.ContextWindow.ContextWindowSize
	// Since Claude Code v2.1.336, used_percentage measures progress toward the
	// auto-compact window, not context_window_size. Show the percentage, and
	// color by it, against the full context window: take the token count from
	// current_usage and divide by context_window_size. Fall back to
	// used_percentage only when current_usage is empty, as before the first
	// API call or right after /compact.
	pct := in.ContextWindow.UsedPercentage
	used := float64(in.Usage().ContextTokens())
	if used > 0 && size > 0 {
		pct = int(used * 100 / float64(size))
	} else if used == 0 {
		used = float64(pct) / 100.0 * float64(size)
	}

	if pct == 0 && used == 0 {
		return ""
	}

	// Color based on percentage
	var colorFunc func(string) string
	warning := ""

	if pct >= 90 {
		colorFunc = c.renderer.Red
		warning = " " + c.icons.Get(icons.Warning)
	} else if pct >= 75 {
		colorFunc = c.renderer.Red
	} else if pct >= 50 {
		colorFunc = c.renderer.Yellow
	} else {
		colorFunc = c.renderer.Green
	}

	// Format with tokens if available and configured
	tokens := ""
	showTokens := c.config.GetBool("context_window", "show_tokens", true)
	if showTokens && size > 0 {
		tokens = fmt.Sprintf(" (%s/%s)", formatTokens(used), formatTokens(float64(size)))
	}

	return fmt.Sprintf("%s %s%s%s",
		c.icons.Get(icons.Brain),
		colorFunc(fmt.Sprintf("%d%%", pct)),
		colorFunc(tokens),
		warning,
	)
}

// formatTokens renders a token count as a human-friendly string,
// using M for millions and K for thousands.
func formatTokens(tokens float64) string {
	if tokens >= 1_000_000 {
		v := tokens / 1_000_000
		if v == float64(int(v)) {
			return fmt.Sprintf("%dM", int(v))
		}
		return fmt.Sprintf("%.1fM", v)
	}
	return fmt.Sprintf("%.0fK", tokens/1000)
}
