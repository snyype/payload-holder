package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Tab completion. The shell scripts (payload completion bash|zsh|powershell) call the hidden
// payload __complete with the words typed after "payload"; it prints one candidate per line.
// Every word is passed with a leading ":" so an empty current word survives (Windows PowerShell
// 5.1 drops empty arguments to programs). payload setup adds the scripts to the shell profiles.
//
//	payload ssh a<tab>     → amnil-xx-xx, or the folder/login paths that start with "a"
//	payload ssh amy<tab>   → clients/amy/amyserver-xx (a login's own name matches in any folder)
//	payload ssh clients/<tab> → what is inside clients

const completeArg = "__complete"

func completeCmd(args []string) {
	words := make([]string, len(args))
	for i, a := range args {
		words[i] = strings.TrimPrefix(a, ":")
	}
	for _, c := range completions(words) {
		fmt.Println(c)
	}
}

var (
	topCommands = []string{"doctor", "fix", "store", "update", "drop", "copy", "list", "table", "env", "curl",
		"ssh", "auth", "sync", "clients", "clipboard", "path", "settings", "setup", "ai", "changelog", "version",
		"help", "completion"}
	sshCommands = []string{"new", "table", "list", "show", "export", "import", "path", "install", "settings",
		"lock", "unlock", "forgot"}
)

// completions is what can follow words[:len-1], given the partly typed last word.
func completions(words []string) []string {
	if len(words) == 0 {
		return nil
	}
	cur := unquoteWord(words[len(words)-1])
	switch {
	case len(words) == 1:
		return withPrefix(topCommands, cur)
	case words[0] == "completion" && len(words) == 2:
		return withPrefix([]string{"bash", "zsh", "powershell", "install"}, cur)
	case words[0] != "ssh":
		return nil
	case len(words) == 2:
		return append(withPrefix(sshCommands, cur), sshLoginCompletions(cur)...)
	case len(words) == 3 && words[1] == "show":
		return sshLoginCompletions(cur)
	case len(words) == 3 && strings.HasPrefix(cur, "-"):
		return withPrefix([]string{"-p", "--password"}, cur)
	}
	return nil
}

// sshLoginCompletions completes a folder/login path, level by level (folders end in /). A word
// without a / also matches logins by their own name in any folder, completed to the full path;
// when nothing starts with it, logins whose name contains it. Nothing while payload is locked.
func sshLoginCompletions(cur string) []string {
	if isLocked() {
		return nil
	}
	s, err := loadSSH()
	if err != nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	add := func(c string) {
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}

	dir, base, parent := "", cur, ""
	if i := strings.LastIndex(cur, "/"); i >= 0 {
		dir, base = cur[:i+1], cur[i+1:]
		f := s.find(dir)
		if f == nil || f.Type != sshFolder {
			return nil
		}
		parent = f.ID
	}
	for _, n := range s.children(parent) {
		if hasPrefixFold(n.Name, base) {
			if n.Type == sshFolder {
				add(dir + n.Name + "/")
			} else {
				add(dir + n.Name)
			}
		}
	}
	if dir != "" || cur == "" {
		return out
	}

	var logins []string
	for _, n := range s.Nodes {
		if n.Type == sshLogin && n.Parent != "" && hasPrefixFold(n.Name, cur) {
			logins = append(logins, s.path(n.ID))
		}
	}
	if len(out) == 0 && len(logins) == 0 {
		for _, n := range s.Nodes {
			if n.Type == sshLogin && strings.Contains(strings.ToLower(n.Name), strings.ToLower(cur)) {
				logins = append(logins, s.path(n.ID))
			}
		}
	}
	sort.Slice(logins, func(i, j int) bool { return strings.ToLower(logins[i]) < strings.ToLower(logins[j]) })
	for _, l := range logins {
		add(l)
	}
	return out
}

func withPrefix(list []string, cur string) []string {
	var out []string
	for _, w := range list {
		if hasPrefixFold(w, cur) {
			out = append(out, w)
		}
	}
	return out
}

func hasPrefixFold(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

// unquoteWord undoes the shell quoting still on a word being typed: 'a b, "a b or a\ b.
func unquoteWord(w string) string {
	var b strings.Builder
	var quote rune
	escaped := false
	for _, r := range w {
		switch {
		case escaped:
			b.WriteRune(r)
			escaped = false
		case quote != 0 && r == quote:
			quote = 0
		case quote == 0 && (r == '\'' || r == '"'):
			quote = r
		case quote != '\'' && r == '\\': // names never hold a \, so it is always an escape
			escaped = true
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// --- shell scripts ------------------------------------------------------------------------------

const bashCompletion = `# payload tab completion for bash (payload completion bash)
_payload_complete() {
  local IFS=$'\n' w c args=()
  for w in "${COMP_WORDS[@]:1:COMP_CWORD}"; do args+=(":$w"); done
  COMPREPLY=()
  while IFS= read -r c; do
    [ -n "$c" ] && COMPREPLY+=("$(printf '%q' "$c")")
  done < <(command payload __complete "${args[@]}" 2>/dev/null)
  if [ ${#COMPREPLY[@]} -eq 1 ] && [ "${COMPREPLY[0]%/}" != "${COMPREPLY[0]}" ]; then
    compopt -o nospace 2>/dev/null
  fi
}
complete -F _payload_complete payload payload.exe
`

const zshCompletion = `# payload tab completion for zsh (payload completion zsh)
if ! (( $+functions[compdef] )); then autoload -Uz compinit && compinit; fi
_payload() {
  local -a args folders others
  local w c
  for w in "${(@)words[2,CURRENT]}"; do args+=(":$w"); done
  for c in "${(@f)$(command payload __complete "${args[@]}" 2>/dev/null)}"; do
    [[ -z $c ]] && continue
    if [[ $c == */ ]]; then folders+=("$c"); else others+=("$c"); fi
  done
  (( ${#folders} )) && compadd -U -S '' -- "${folders[@]}"
  (( ${#others} )) && compadd -U -- "${others[@]}"
}
compdef _payload payload
`

const powershellCompletion = `# payload tab completion for PowerShell (payload completion powershell)
Register-ArgumentCompleter -Native -CommandName payload, payload.exe -ScriptBlock {
  param($wordToComplete, $commandAst, $cursorPosition)
  $words = @($commandAst.CommandElements | Select-Object -Skip 1 |
    Where-Object { $_.Extent.StartOffset -lt $cursorPosition } | ForEach-Object { ':' + $_.Extent.Text })
  if ($wordToComplete -eq '') { $words += ':' }
  & payload __complete @words 2>$null | Where-Object { $_ } | ForEach-Object {
    $text = if ($_ -match '[\s''"` + "`" + `$;,(){}@&|<>#]') { "'" + ($_ -replace "'", "''") + "'" } else { $_ }
    [System.Management.Automation.CompletionResult]::new($text, $_, 'ParameterValue', $_)
  }
}
`

func completionCmd(args []string) {
	if len(args) != 1 {
		fail("usage: payload completion bash|zsh|powershell|install")
	}
	switch args[0] {
	case "bash":
		os.Stdout.WriteString(bashCompletion)
	case "zsh":
		fmt.Print(zshCompletion)
	case "powershell", "pwsh":
		fmt.Print(powershellCompletion)
	case "install":
		installCompletion(true)
	default:
		fail("unknown shell %q — use: payload completion bash|zsh|powershell|install", args[0])
	}
}

// The lines added to shell profiles. Each loads the script from the installed payload at shell
// start, so updates bring the newest one; the marker comment keeps it from being added twice.
const completionMarker = "# payload tab completion"

var (
	bashProfileLine = completionMarker + "\ncommand -v payload >/dev/null 2>&1 && eval \"$(payload completion bash)\"\n"
	zshProfileLine  = completionMarker + "\n(( $+commands[payload] )) && eval \"$(payload completion zsh)\"\n"
	psProfileLine   = completionMarker + "\nif (Get-Command payload -ErrorAction SilentlyContinue) { payload completion powershell | Out-String | Invoke-Expression }\n"
)

// installCompletion adds tab completion to the bash and zsh rc files in use and, on Windows, to the
// PowerShell profiles. verbose also reports profiles that already have it.
func installCompletion(verbose bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		warn("Tab completion not installed: %v", err)
		return
	}
	shell := filepath.Base(os.Getenv("SHELL"))
	// bash: ~/.bashrc when it exists or bash is the shell (Git Bash on Windows sets SHELL).
	if rc := filepath.Join(home, ".bashrc"); fileExists(rc) || strings.HasPrefix(shell, "bash") {
		addProfileLine(rc, bashProfileLine, "bash", verbose)
	}
	if rc := filepath.Join(home, ".zshrc"); fileExists(rc) || strings.HasPrefix(shell, "zsh") {
		addProfileLine(rc, zshProfileLine, "zsh", verbose)
	}
	if runtime.GOOS != "windows" {
		return
	}
	restricted := false
	for _, ps := range []string{"powershell.exe", "pwsh.exe"} {
		if _, err := exec.LookPath(ps); err != nil {
			continue
		}
		out, err := exec.Command(ps, "-NoProfile", "-NonInteractive", "-Command",
			"$PROFILE.CurrentUserAllHosts; Get-ExecutionPolicy").Output()
		var lines []string
		for _, l := range strings.Split(string(out), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				lines = append(lines, l)
			}
		}
		if err != nil || len(lines) != 2 {
			continue
		}
		profile, policy := lines[0], lines[1]
		added := addProfileLine(profile, psProfileLine, "PowerShell", verbose)
		if (added || verbose) && (policy == "Restricted" || policy == "AllSigned") {
			restricted = true
		}
	}
	if restricted {
		warn("PowerShell's execution policy blocks profile scripts, so tab completion won't load there. To allow it, run in PowerShell:\n    Set-ExecutionPolicy -Scope CurrentUser RemoteSigned")
	}
}

func addProfileLine(path, line, shell string, verbose bool) (added bool) {
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		warn("Tab completion for %s not installed: %v", shell, err)
		return
	}
	if strings.Contains(string(data), completionMarker) {
		if verbose {
			info("Tab completion for %s is already in %s", shell, path)
		}
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		warn("Tab completion for %s not installed: %v", shell, err)
		return
	}
	prefix := "\n"
	if len(data) == 0 {
		prefix = ""
	} else if !strings.HasSuffix(string(data), "\n") {
		prefix = "\n\n"
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		_, err = f.WriteString(prefix + line)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}
	if err != nil {
		warn("Tab completion for %s not installed: %v", shell, err)
		return
	}
	success("Added tab completion for %s to %s — open a new terminal to use it", shell, path)
	return true
}
