package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

const windowsDefaultStore = `C:\payload`

// version is set at release build time via -ldflags "-X main.version=vX.Y.Z".
var version = "dev"

// in is the one buffered reader over stdin, shared by every plain prompt and the JSON paste.
var in = bufio.NewReader(os.Stdin)

// storeDir decides where payloads live.
func storeDir() string {
	if v := os.Getenv("PAYLOAD_STORE"); v != "" {
		return v
	}
	if runtime.GOOS == "windows" {
		return windowsDefaultStore
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "payload"
	}
	return filepath.Join(home, "payload")
}

// validKey rejects names that aren't safe as a file name.
func validKey(k string) bool {
	k = strings.TrimSpace(k)
	if k == "" || k == "." || k == ".." {
		return false
	}
	return !strings.ContainsAny(k, `/\:*?"<>|`)
}

func main() {
	// The holder check comes first: the holder is started from the askpass helper and would
	// otherwise be mistaken for ssh asking a question.
	if len(os.Args) > 1 && os.Args[1] == holdArg {
		runClipboardHolder()
		return
	}
	if os.Getenv(askpassEnv) == "1" && len(os.Args) == 2 {
		sshAskpass(os.Args[1]) // ssh asking for a password during "payload ssh"
		return
	}
	if len(os.Args) > 1 && os.Args[1] == completeArg {
		completeCmd(os.Args[2:]) // the shell asking for tab completions: quiet and quick
		return
	}
	initTerminal()

	dir := storeDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail("cannot create store dir: %v", err)
	}
	loadSettings()
	cleanupOldBinary()

	cmd := ""
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	notifyUpdate := startUpdateCheck(cmd)
	defer notifyUpdate()

	switch cmd {
	case "doctor":
		doctor(dir)
	case "fix":
		fixCmd(os.Args[2:])
	case "":
		retrieve(dir)
	case "store":
		store(dir)
	case "update":
		update(dir)
	case "drop":
		drop(dir, os.Args[2:])
	case "copy", "cp":
		copyCmd(dir, os.Args[2:])
	case "list":
		list(dir)
	case "table":
		tableCmd(dir, os.Args[2:])
	case "env":
		envCmd(os.Args[2:])
	case "curl":
		curlCmd(os.Args[2:])
	case "ssh":
		sshCmd(os.Args[2:])
	case "auth":
		authCmd(os.Args[2:])
	case "sync":
		syncCmd(os.Args[2:])
	case "clients":
		clientsCmd()
	case "clipboard", "clip":
		clipboardCmd(os.Args[2:])
	case "path":
		fmt.Println(dir)
	case "settings":
		settingsCmd(os.Args[2:])
	case "setup":
		setup()
	case "ai":
		fmt.Print(aiGuide())
	case "changelog":
		changelogCmd(os.Args[2:])
	case "completion":
		completionCmd(os.Args[2:])
	case "version", "--version", "-v":
		fmt.Println(version)
	case "-h", "--help", "help":
		usage()
	default:
		// Not a command: treat it as a key name and print that payload directly.
		if validKey(cmd) && exists(dir, cmd) {
			showPayload(cmd, payloadOut(dir, cmd), false)
			return
		}
		fail("unknown command or key %q — run \"payload list\" to see saved keys, or \"payload help\"", cmd)
	}
}

func usage() {
	cmds := [][2]string{
		{"payload", "pick a saved key from a menu and show its JSON (key names when piped)"},
		{"payload <key>", "show that key's JSON directly (raw when piped)"},
		{"payload store", "save a new key: name it, then paste JSON"},
		{"payload update", "pick a key, then paste JSON to replace it"},
		{"payload copy [key]", "copy a key's JSON to the clipboard (menu when no key)"},
		{"payload drop", "tick one or more keys to delete"},
		{"payload drop <key>...", "delete the named keys"},
		{"payload list", "list saved keys (names only when piped)"},
		{"payload table [page]", "browse keys in a table, 10 per page"},
		{"payload env <name>", "print an env vault value (raw when piped)"},
		{"payload env set <name> [v]", "set an env value (asks for it when not given)"},
		{"payload env list", "list env value names"},
		{"payload env drop <name>...", "delete env values"},
		{"payload env table [page]", "browse env values, masked (v show/hide)"},
		{"payload curl <name> [flags]", "run a saved curl request; flags (e.g. -vvk) are passed to curl, --pretty formats a JSON response"},
		{"payload curl set <name> [cmd]", "save a curl command (opens an editor to paste it when not given)"},
		{"payload curl show <name>", "print a saved curl command"},
		{"payload curl list", "list saved curl request names"},
		{"payload curl drop <name>...", "delete saved curl requests"},
		{"payload curl table [page]", "browse curl requests (enter run · e edit · a add · d delete)"},
		{"payload curl path", "print the curl that payload curl runs (bundled or on PATH)"},
		{"payload curl install", "download the bundled curl into bin/curl (Windows)"},
		{"payload clients", "pick a listening computer and send it text (enter, then ctrl+s)"},
		{"payload clipboard listen", "receive text from the network onto your clipboard (Ctrl+C stops)"},
		{"payload clipboard [text]", "send text (or stdin, or your clipboard) to every listener on the network"},
		{"payload ssh", "fuzzy-search every ssh login (type to filter · ↑/↓ · enter connect · ctrl+t table)"},
		{"payload ssh new", "add an ssh login (client folder, name, command, password, jump host)"},
		{"payload ssh table", "ssh logins in client folders (n folder · s login · enter connect)"},
		{"payload ssh <folder/login|num>", "connect; each password is copied to the clipboard as ssh asks"},
		{"payload ssh <folder/login|num> -p", "copy that login's password to the clipboard (no connect)"},
		{"payload ssh list", "list ssh logins as number + folder/login path"},
		{"payload ssh export [file.zip]", "all clients, icons and logins in a zip (passwords encrypted)"},
		{"payload ssh import <file.zip>", "add or update clients and logins from an export"},
		{"payload ssh path|install", "the ssh payload runs / download the bundled ssh (Windows)"},
		{"payload ssh settings", "set, change or remove a master password for payload ssh and the env vault"},
		{"payload ssh lock|unlock", "lock payload ssh and the env vault now / unlock for 10 hours"},
		{"payload ssh forgot", "forgot the master password: email a reset code to your payload auth email"},
		{"payload auth login", "log in with GitHub (for sync); the token is stored encrypted"},
		{"payload auth status|logout", "show the login and check it still works / delete it"},
		{"payload sync push", "make your private <you>/payload-sync repo match this computer"},
		{"payload sync pull [-y]", "make this computer match the sync repo (backs up first)"},
		{"payload sync", "show the sync setup"},
		{"payload path", "print the storage folder"},
		{"payload settings", "print the key-bindings settings file path"},
		{"payload settings set-name <n>", "set the name others see in payload clients"},
		{"payload settings smtp", "set up email for reset codes (Mailtrap API token, or any SMTP server)"},
		{"payload settings smtp test", "send a test email (also: smtp status, smtp remove)"},
		{"payload setup", "create the settings file if missing, refresh README.md, add tab completion"},
		{"payload completion install", "add tab completion (payload ssh a<tab>) to bash, zsh and PowerShell"},
		{"payload ai", "print the guide for AI assistants (markdown)"},
		{"payload version", "print the installed version"},
		{"payload changelog [version]", "print what changed in each release"},
		{"payload doctor", "check the install, show what's new and update to the latest release"},
		{"payload fix", "reinstall the version you're on (verified download)"},
		{"payload fix --verify", "check the installed binary against its release checksum"},
	}
	fmt.Println(styleBadge.Render("payload") + "  " + styleMuted.Render("save & retrieve named JSON payloads"))
	fmt.Println()
	for _, c := range cmds {
		fmt.Printf("  %s %s\n", styleCode.Render(fmt.Sprintf("%-30s", c[0])), c[1])
	}
	fmt.Println()
	fmt.Println(styleMuted.Render("  Storage: one <key>.json per key in " + storeDir() + " (override with PAYLOAD_STORE)."))
	fmt.Println(styleMuted.Render("  Env vault: " + envPath() + " (plain text) · payloads use values as {{name}}."))
	fmt.Println(styleMuted.Render("  Curl requests: " + curlPath() + " (plain text) · {{name}} works there too."))
	fmt.Println(styleMuted.Render("  Key bindings: " + settingsPath() + " (delete it to use the defaults)."))
}

// keys returns the sorted key names (file names without the .json suffix).
func keys(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".json") {
			continue
		}
		out = append(out, strings.TrimSuffix(name, ".json"))
	}
	sort.Strings(out)
	return out
}

func exists(dir, key string) bool {
	_, err := os.Stat(filepath.Join(dir, key+".json"))
	return err == nil
}

func readPayload(dir, key string) []byte {
	data, err := os.ReadFile(filepath.Join(dir, key+".json"))
	if err != nil {
		fail("read error: %v", err)
	}
	return data
}

// savedKeys returns the keys, or prints a hint and returns nil when there are none.
func savedKeys(dir string) []string {
	ks := keys(dir)
	if len(ks) == 0 {
		info("No saved payloads yet. Run:  payload store")
	}
	return ks
}

// readLine reads one line and strips a leading UTF-8 BOM (PowerShell 5.1 adds one when piping).
func readLine() string {
	line, _ := in.ReadString('\n')
	return strings.TrimSpace(strings.TrimPrefix(line, string(rune(0xFEFF))))
}

func prompt(label string) string {
	fmt.Print(styleAccent.Render("? ") + label + " ")
	return readLine()
}

func printMenu(ks []string) {
	for i, k := range ks {
		fmt.Printf("  %s %s\n", styleMuted.Render(fmt.Sprintf("%2d)", i+1)), k)
	}
}

// pickKey returns one chosen key: an arrow-key menu on a console, a numbered prompt otherwise.
func pickKey(title string, ks []string) string {
	if interactive {
		return pickKeyTUI(title, ks)
	}
	printMenu(ks)
	n, err := strconv.Atoi(prompt("Select a key by number:"))
	if err != nil || n < 1 || n > len(ks) {
		fail("invalid selection")
	}
	return ks[n-1]
}

// pickKeys returns every chosen key: a checkbox list on a console, otherwise a prompt that takes
// numbers and ranges separated by spaces or commas ("1 3 5-7"), or "all".
func pickKeys(title string, ks []string) []string {
	if interactive {
		return pickKeysTUI(title, ks)
	}
	printMenu(ks)
	answer := strings.ToLower(prompt("Select keys (e.g. 1 3 5-7, or all):"))
	if answer == "all" {
		return ks
	}
	picked := map[int]bool{}
	for _, f := range strings.FieldsFunc(answer, func(r rune) bool { return r == ' ' || r == ',' }) {
		lo, hi, isRange := strings.Cut(f, "-")
		a, errA := strconv.Atoi(lo)
		b := a
		var errB error
		if isRange {
			b, errB = strconv.Atoi(hi)
		}
		if errA != nil || errB != nil || a < 1 || b > len(ks) || a > b {
			fail("invalid selection %q", f)
		}
		for n := a; n <= b; n++ {
			picked[n] = true
		}
	}
	if len(picked) == 0 {
		fail("nothing selected")
	}
	var out []string
	for i, k := range ks {
		if picked[i+1] {
			out = append(out, k)
		}
	}
	return out
}

// confirm asks a yes/no question that defaults to No.
func confirm(title, description, yes string) bool {
	if interactive {
		return confirmTUI(title, description, yes)
	}
	ans := strings.ToLower(prompt(title + " [y/N]:"))
	return ans == "y" || ans == "yes"
}

func list(dir string) {
	ks := keys(dir)
	if !stdoutTTY {
		for _, k := range ks {
			fmt.Println(k)
		}
		return
	}
	if len(ks) == 0 {
		info("No saved payloads yet. Run:  payload store")
		return
	}
	width := 0
	for _, k := range ks {
		width = max(width, len(k))
	}
	fmt.Println(styleBadge.Render("payloads") + "  " + styleMuted.Render(fmt.Sprintf("%d saved in %s", len(ks), dir)))
	for _, k := range ks {
		meta := ""
		if st, err := os.Stat(filepath.Join(dir, k+".json")); err == nil {
			meta = fmt.Sprintf("%8s   %s", humanSize(int(st.Size())), st.ModTime().Format("2006-01-02 15:04"))
		}
		fmt.Printf("  %s %s  %s\n", styleOK.Render("•"), fmt.Sprintf("%-*s", width, k), styleMuted.Render(meta))
	}
}

func retrieve(dir string) {
	// Output going to a pipe or file (e.g. `payload | grep test`): print key names, no menu.
	if !stdoutTTY {
		for _, k := range keys(dir) {
			fmt.Println(k)
		}
		return
	}
	ks := savedKeys(dir)
	if len(ks) == 0 {
		return
	}
	key := pickKey("Which payload?", ks)
	showPayload(key, payloadOut(dir, key), true)
}

func store(dir string) {
	var key string
	if interactive {
		key = askKeyTUI()
	} else {
		key = prompt("Key name:")
		if !validKey(key) {
			fail(`invalid key name (not empty, ".", "..", or any of / \ : * ? " < > |)`)
		}
	}

	if exists(dir, key) && !confirm(fmt.Sprintf("Key %q already exists. Overwrite it?", key), "The current JSON will be replaced.", "Overwrite") {
		info("Aborted.")
		return
	}
	readAndSave(key, filepath.Join(dir, key+".json"), "Saved", "")
}

// update lets the user pick an existing key and edit its JSON in place
// (on a console; otherwise it shows the current JSON and reads the replacement).
func update(dir string) {
	ks := savedKeys(dir)
	if len(ks) == 0 {
		return
	}
	key := pickKey("Which payload do you want to replace?", ks)
	current := readPayload(dir, key)
	if !interactive {
		showPayload(key, current, true)
		fmt.Println()
	}
	readAndSave(key, filepath.Join(dir, key+".json"), "Updated", string(current))
}

// readAndSave gets the JSON — from the editor on a console, else pasted until EOF — and writes it to target.
func readAndSave(key, target, verb, initial string) {
	var data []byte
	if interactive {
		data = []byte(editJSONTUI(key, initial))
	} else {
		eof := "Ctrl+D"
		if runtime.GOOS == "windows" {
			eof = "Ctrl+Z then Enter"
		}
		fmt.Println(styleAccent.Render("? ") + "Paste the JSON for " + styleTitle.Render(key) +
			styleMuted.Render(" — finish with "+eof))
		var err error
		data, err = io.ReadAll(in)
		if err != nil {
			fail("read error: %v", err)
		}
	}
	if strings.TrimSpace(string(data)) == "" {
		fail("no JSON entered — nothing saved")
	}

	if err := os.WriteFile(target, data, 0o644); err != nil {
		fail("write error: %v", err)
	}
	success("%s %s → %s", verb, styleTitle.Render(key), styleMuted.Render(target))
	if !json.Valid(data) {
		warn("Saved as-is, but it is not valid JSON.")
	}
}

// copyCmd puts the named key's JSON on the clipboard, or the key picked from a menu when none is named.
func copyCmd(dir string, names []string) {
	var key string
	switch len(names) {
	case 0:
		if !interactive {
			fail("usage: payload copy <key>")
		}
		ks := savedKeys(dir)
		if len(ks) == 0 {
			return
		}
		key = pickKey("Which payload do you want to copy?", ks)
	case 1:
		key = names[0]
		if !validKey(key) {
			fail("invalid key name %q", key)
		}
		if !exists(dir, key) {
			fail("no saved key %q — run \"payload list\" to see saved keys", key)
		}
	default:
		fail("copy takes one key, got %d", len(names))
	}

	data := payloadOut(dir, key)
	if err := copyText(strings.TrimSpace(string(data))); err != nil {
		fail("could not copy to clipboard: %v", err)
	}
	success("Copied %s to the clipboard %s", styleTitle.Render(key), styleMuted.Render("("+humanSize(len(data))+")"))
}

// drop deletes the named keys, or the keys picked from a list when none are named,
// after a confirmation.
func drop(dir string, names []string) {
	var targets []string
	if len(names) == 0 {
		ks := savedKeys(dir)
		if len(ks) == 0 {
			return
		}
		targets = pickKeys("Which payloads do you want to delete?", ks)
	} else {
		seen := map[string]bool{}
		for _, k := range names {
			if seen[k] {
				continue
			}
			seen[k] = true
			if !validKey(k) {
				fail("invalid key name %q", k)
			}
			if !exists(dir, k) {
				fail("no saved key %q — run \"payload list\" to see saved keys", k)
			}
			targets = append(targets, k)
		}
	}

	title := fmt.Sprintf("Delete %d payload(s)?", len(targets))
	if !confirm(title, strings.Join(targets, ", "), "Delete") {
		info("Aborted.")
		return
	}
	failed := false
	for _, k := range targets {
		if err := os.Remove(filepath.Join(dir, k+".json")); err != nil {
			fmt.Fprintln(os.Stderr, styleErr.Render("✗ ")+fmt.Sprintf("could not delete %q: %v", k, err))
			failed = true
			continue
		}
		success("Deleted %s", styleTitle.Render(k))
	}
	if failed {
		os.Exit(1)
	}
}
