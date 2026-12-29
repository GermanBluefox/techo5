package locale

import (
	"strings"
	"testing"
)

// The texts said of whichever system is connected name it, in every language: one that wrote Home
// Assistant some other way would go on naming it on a device connected to ioBroker.
func TestForSystemNamesTheSystemInEveryLanguage(t *testing.T) {
	langs := []string{"en"}
	for lang := range uiTranslations {
		langs = append(langs, lang)
	}
	for _, key := range []string{
		"no_home_assistant", "voice_no_home", "web_status_ha_connected", "web_status_ha_not_connected",
		"firstrun_home_added", "firstrun_home_added_going", "web_firstrun_page_ha_added",
	} {
		for _, lang := range langs {
			text := Text(lang, key)
			got := ForSystem(text, "ioBroker")
			if !strings.Contains(got, "ioBroker") || strings.Contains(strings.ToLower(got), "assistant") {
				t.Errorf("%s %s: %q", lang, key, got)
			}
			if same := ForSystem(text, "Home Assistant"); same != text {
				t.Errorf("%s %s: changed for Home Assistant: %q", lang, key, same)
			}
		}
	}
}
