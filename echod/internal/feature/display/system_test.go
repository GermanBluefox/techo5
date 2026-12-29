//go:build !dot

package display

import (
	"strings"
	"testing"

	"github.com/HuskerMinion/techo5/echod/internal/feature/firstrun"
	"github.com/HuskerMinion/techo5/echod/internal/feature/voice"
)

// A device that has lost ioBroker names ioBroker, in its own spelling though the line is in capitals.
func TestTheScreenNamesIoBroker(t *testing.T) {
	was := firstrun.HomeNames
	t.Cleanup(func() { firstrun.HomeNames = was })
	firstrun.HomeNames = func() []string { return []string{"ioBroker"} }

	for what, got := range map[string]string{
		"the header":       ofSystem(tr("no_home_assistant")),
		"a failed request": failedLine(voice.FailedNoHome),
	} {
		if !strings.Contains(got, "ioBroker") || strings.Contains(strings.ToLower(got), "home assistant") {
			t.Errorf("%s says %q", what, got)
		}
	}
}
