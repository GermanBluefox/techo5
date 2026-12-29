package locale

import "strings"

// ForSystem is a text about Home Assistant said of the home system named instead: the catalogs name Home
// Assistant, and a device connected to ioBroker says the same things of that. The name is written its own
// way in a text in capitals too.
func ForSystem(text, name string) string {
	if name == "" || name == "Home Assistant" {
		return text
	}
	return strings.NewReplacer("Home Assistant", name, "HOME ASSISTANT", name).Replace(text)
}
