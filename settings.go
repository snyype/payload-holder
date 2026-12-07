package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// Key bindings: built-in defaults, overridden per action by customization/settings.json.
// A missing file, a missing action or an empty list keeps the default, so deleting the file
// restores the stock keys. Ctrl+C always quits regardless of settings.

type bindings map[string]map[string][]string // section -> action -> keys

// aiReadme is the README.md that "payload setup" writes into the payload folder for AI assistants.
//
//go:embed readme_ai.md
var aiReadme string

func defaultBindings() bindings {
	return bindings{
		"table": {
			"up":             {"up", "k"},
			"down":           {"down", "j"},
			"next_page":      {"right", "l", "pgdown", "n", "space"},
			"prev_page":      {"left", "h", "pgup", "p"},
			"first":          {"home", "g"},
			"last":           {"end", "G"},
			"view":           {"enter"},
			"copy":           {"c"},
			"delete":         {"d", "delete"},
			"confirm_delete": {"y", "Y"},
			"quit":           {"q", "esc"},
		},
		"env_table": {
			"reveal":     {"v"},
			"reveal_all": {"V"},
		},
		"curl_table": {
			"run":  {"enter"},
			"edit": {"e"},
			"add":  {"a"},
		},
		"clients_table": {
			"send":     {"enter"},
			"refresh":  {"r"},
			"settings": {"s"},
		},
		"ssh_table": {
			"open":            {"enter"},
			"back":            {"backspace", "left"},
			"new_folder":      {"n"},
			"new_login":       {"s"},
			"edit":            {"e"},
			"copy_password":   {"p"},
			"toggle_jumpable": {"j"},
		},
		"ssh_pick": {
			"toggle_command": {"ctrl+o"},
		},
		"client_settings": {
			"hold": {"space", "enter", "h"},
		},
		"editor": {
			"save":   {"ctrl+s"},
			"cancel": {"esc"},
		},
	}
}

// binds is the active bindings, loaded once at startup.
var binds = defaultBindings()

// updateCheck turns the daily "new version available" check on or off (settings: "update_check").
var updateCheck = true

// sshShowCommand shows each login's ssh command, dimmed, in the payload ssh list (settings:
// "ssh_show_command"; toggled with ssh_pick.toggle_command and remembered).
var sshShowCommand = true

type settingsFile struct {
	Help        string   `json:"_help,omitempty"`
	UpdateCheck *bool    `json:"update_check,omitempty"`
	SSHShowCmd  *bool    `json:"ssh_show_command,omitempty"`
	Name        string   `json:"name,omitempty"`
	Keybinds    bindings `json:"keybinds"`
}

func settingsPath() string {
	return filepath.Join(storeDir(), "customization", "settings.json")
}

// loadSettings applies the overrides in settings.json, if there is one.
func loadSettings() {
	data, err := os.ReadFile(settingsPath())
	if err != nil {
		return // no file: defaults
	}
	var f settingsFile
	if err := json.Unmarshal(data, &f); err != nil {
		settingsWarn("Ignoring %s: %v", settingsPath(), err)
		return
	}
	if f.UpdateCheck != nil {
		updateCheck = *f.UpdateCheck
	}
	if f.SSHShowCmd != nil {
		sshShowCommand = *f.SSHShowCmd
	}
	for section, actions := range f.Keybinds {
		for action, ks := range actions {
			if _, known := binds[section][action]; !known {
				settingsWarn("Ignoring unknown key binding %s.%s in %s", section, action, settingsPath())
				continue
			}
			if len(ks) > 0 {
				binds[section][action] = ks
			}
		}
	}
}

// writeDefaultSettings creates settings.json with the default bindings, unless it already exists.
func writeDefaultSettings() (created bool, err error) {
	path := settingsPath()
	if _, err := os.Stat(path); err == nil {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	on := true
	data, _ := json.MarshalIndent(settingsFile{
		Help: "Key bindings for payload. Each action takes a list of keys, e.g. \"ctrl+s\", \"enter\", \"esc\", " +
			"\"space\", \"up\", \"pgdown\", \"x\". Remove an action (or this whole file) to use its default keys. " +
			"Ctrl+C always quits. env_table, curl_table, clients_table, client_settings, ssh_table and ssh_pick only add their own keys (show/hide; run/edit/add; send/refresh/settings; hold; show/hide the ssh command in payload ssh); they move, copy and delete with the table keys. update_check: false stops the daily check for new versions. name: what other computers see in their payload clients table (set it with: payload settings set-name).",
		UpdateCheck: &on,
		Keybinds:    defaultBindings(),
	}, "", "  ")
	return true, os.WriteFile(path, append(data, '\n'), 0o644)
}

// pressed reports whether the pressed key is bound to section.action.
func pressed(k tea.KeyMsg, section, action string) bool {
	got := k.String()
	for _, b := range binds[section][action] {
		if b == "space" {
			b = " "
		}
		if b == got {
			return true
		}
	}
	return false
}

// keyLabel is the first key bound to section.action, as shown in help lines.
func keyLabel(section, action string) string {
	ks := binds[section][action]
	if len(ks) == 0 {
		return "?"
	}
	if pretty, ok := map[string]string{"up": "↑", "down": "↓", "left": "←", "right": "→"}[ks[0]]; ok {
		return pretty
	}
	return ks[0]
}

// aiGuide is the AI README with this install's version and folder filled in.
func aiGuide() string {
	return strings.NewReplacer("{{VERSION}}", version, "{{ROOT}}", storeDir()).Replace(aiReadme)
}

// setup creates the settings file (if missing) and refreshes the README.md guide for AI assistants.
func setup() {
	dir := storeDir()
	created, err := writeDefaultSettings()
	if err != nil {
		fail("could not write %s: %v", settingsPath(), err)
	}
	if created {
		success("Created %s", settingsPath())
	} else {
		info("Kept your settings: %s", settingsPath())
	}
	readme := filepath.Join(dir, "README.md")
	if err := os.WriteFile(readme, []byte(aiGuide()), 0o644); err != nil {
		fail("could not write %s: %v", readme, err)
	}
	success("Wrote %s", readme)
	installCompletion(false)

	// The installer and updates run setup with the new binary, so this is where a missing bundled
	// curl gets added. A dev build has no release of its own to take it from.
	if p := bundledCurlPath(); p != "" && version != "dev" {
		if _, err := os.Stat(p); err != nil {
			if err := installBundledCurl(version); err != nil {
				warn("Bundled curl not installed: %v — payload curl uses the curl on PATH", err)
			}
		}
		if !fileExists(filepath.Join(bundledSSHDir(), "ssh.exe")) {
			if err := installBundledSSH(version); err != nil {
				warn("Bundled ssh not installed: %v — payload ssh uses Windows' own ssh", err)
			}
		}
	}
}

// settingsCmd prints where the settings file lives and whether it is in use.
func settingsCmd(args []string) {
	if len(args) > 0 {
		switch args[0] {
		case "set-name":
			if len(args) != 2 {
				fail("usage: payload settings set-name <name>")
			}
			name, err := setClientName(args[1])
			if err != nil {
				fail("%v", err)
			}
			success("Your name is now %s %s", styleTitle.Render(name), styleMuted.Render("(shown in other people's payload clients table)"))
			return
		case "name":
			fmt.Println(clientName())
			return
		case "smtp", "mail":
			smtpCmd(args[1:])
			return
		}
		fail("unknown settings command %q — use: payload settings, payload settings name, payload settings set-name <name>, payload settings smtp", args[0])
	}
	path := settingsPath()
	if _, err := os.Stat(path); err != nil {
		fmt.Println(path + styleMuted.Render("  (not present — default keys; run \"payload setup\" to create it)"))
		return
	}
	fmt.Println(path)
}

// savedClientName is "name" from settings.json ("" when not set).
func savedClientName() string {
	data, err := os.ReadFile(settingsPath())
	if err != nil {
		return ""
	}
	var f struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal(data, &f)
	return strings.TrimSpace(f.Name)
}

// setClientName stores "name" in settings.json, creating the file if needed and keeping the rest.
func setClientName(name string) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	switch {
	case name == "":
		return "", fmt.Errorf("the name can't be empty")
	case len([]rune(name)) > 40:
		return "", fmt.Errorf("the name is too long (40 characters at most)")
	}
	if _, err := writeDefaultSettings(); err != nil {
		return "", err
	}
	data, err := os.ReadFile(settingsPath())
	if err != nil {
		return "", err
	}
	var f map[string]json.RawMessage
	if err := json.Unmarshal(data, &f); err != nil {
		return "", fmt.Errorf("%s is not valid JSON: %v", settingsPath(), err)
	}
	f["name"], _ = json.Marshal(name)
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false) // keep "<name>" readable in _help
	enc.SetIndent("", "  ")
	if err := enc.Encode(f); err != nil {
		return "", err
	}
	return name, os.WriteFile(settingsPath(), out.Bytes(), 0o644)
}

// settingsWarn reports a settings problem on stderr, so piped output (e.g. payload <key> > body.json) stays clean.
func settingsWarn(format string, a ...any) {
	fmt.Fprintln(os.Stderr, styleWarn.Render("! ")+fmt.Sprintf(format, a...))
}
