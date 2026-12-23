package ui

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const siteURL = "https://gonetsim.lachlanharris.au"

// Starting GoNetSim 1.0.0 ( https://gonetsim.lachlanharris.au ) at 2000-12-31 23:59 AEDT
func Intro(version string) string {
	return fmt.Sprintf("Starting GoNetSim %s ( %s ) at %s", version, siteURL, time.Now().Format("2006-01-02 15:04 MST"))
}

func RenderError(err error) string {
	var chain []string
	for err != nil {
		chain = append(chain, strings.TrimRight(err.Error(), "\n"))
		err = errors.Unwrap(err)
	}

	var b strings.Builder
	for i, msg := range chain {
		if i > 0 && msg == chain[i-1] {
			continue // transparent wrapper: the next level says the same thing
		}
		line := msg
		if next := i + 1; next < len(chain) {
			line = strings.TrimSuffix(line, ": "+chain[next])
		}
		if b.Len() == 0 {
			b.WriteString("gonetsim: " + line)
		} else {
			b.WriteString("\n  " + line)
		}
	}
	b.WriteString("\n")
	return b.String()
}

func OKLine(detail string) string {
	return "ok: " + detail
}

func FailLine(detail string) string {
	return "failed: " + detail
}
