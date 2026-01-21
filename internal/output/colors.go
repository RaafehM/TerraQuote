// Package output provides color coding utilities for terminal output.
// Colors are only applied when output is to a TTY (terminal), not when redirected to files.
package output

import (
	"fmt"
	"os"

	"golang.org/x/term"
)

// ANSI color code constants.
const (
	// ansiColorReset resets all formatting.
	ansiColorReset = "\033[0m"

	// ansiColorRed is red text.
	ansiColorRed = "\033[31m"

	// ansiColorGreen is green text.
	ansiColorGreen = "\033[32m"

	// ansiColorYellow is yellow text.
	ansiColorYellow = "\033[33m"

	// ansiColorBlue is blue text.
	ansiColorBlue = "\033[34m"
)

// isTTY checks if the given file descriptor is a terminal.
func isTTY(fd *os.File) bool {
	return term.IsTerminal(int(fd.Fd()))
}

// ApplyRed wraps text in red color codes if output is a TTY.
func ApplyRed(text string) string {
	if isTTY(os.Stdout) {
		return ansiColorRed + text + ansiColorReset
	}
	return text
}

// ApplyGreen wraps text in green color codes if output is a TTY.
func ApplyGreen(text string) string {
	if isTTY(os.Stdout) {
		return ansiColorGreen + text + ansiColorReset
	}
	return text
}

// ApplyYellow wraps text in yellow color codes if output is a TTY.
func ApplyYellow(text string) string {
	if isTTY(os.Stdout) {
		return ansiColorYellow + text + ansiColorReset
	}
	return text
}

// ApplyBlue wraps text in blue color codes if output is a TTY.
func ApplyBlue(text string) string {
	if isTTY(os.Stdout) {
		return ansiColorBlue + text + ansiColorReset
	}
	return text
}

// ColorCost formats a cost value with color coding:
//   - Red for positive costs (costing money)
//   - Green for negative costs (saving money)
//   - No color for zero costs
func ColorCost(cost float64) string {
	formatted := formatCostValue(cost)
	if cost > 0 {
		return ApplyRed(formatted)
	} else if cost < 0 {
		return ApplyGreen(formatted)
	}
	return formatted
}

// formatCostValue formats a cost value as a currency string.
func formatCostValue(cost float64) string {
	if cost == 0 {
		return "$0.00"
	}
	if cost < 0 {
		return fmt.Sprintf("-$%.2f", -cost)
	}
	return fmt.Sprintf("$%.2f", cost)
}
