# payload — guide for AI assistants

`payload` {{VERSION}} is a command-line tool that saves and retrieves named JSON payloads (API request
bodies, test fixtures, config snippets). Each payload has a **key** (a name) and is stored as one plain
file. Use it to look up, save, update, copy or delete payloads for the user.

## Folder layout

```
{{ROOT}}/
├── <key>.json                 one file per saved payload (the file name is the key)
├── README.md                  this guide (rewritten by `payload setup`)
├── bin/                       the payload binary (on PATH)
│   ├── curl/curl.exe          bundled curl that `payload curl` runs (Windows only; not on PATH)
│   └── ssh/ssh.exe            bundled OpenSSH client that `payload ssh` runs (Windows only; not on PATH)
├── vault/
│   ├── env.json               env vault: {"name": "value", ...} (plain text)
│   ├── curl.json              saved curl requests: {"name": "curl ...", ...} (plain text)
│   ├── ssh.json               ssh client folders and logins (no passwords)
│   ├── ssh-logos/<id>.png     client logos
│   └── auth.json              GitHub login for sync (tokens encrypted; never read or copy it)
└── customization/
    └── settings.json          key-binding overrides (optional)
```

The folder is `C:\payload` on Windows and `~/payload` elsewhere; the `PAYLOAD_STORE` environment
variable overrides it. `payload path` prints the folder in use.

You may read and write `<key>.json` files directly — that is exactly what the commands do. Key names
cannot be empty, `.` or `..`, or contain any of `/ \ : * ? " < > |`.

## Commands

| Command | What it does | Safe without a terminal? |
|---|---|---|
| `payload list` | Print every key, one per line | yes |
| `payload <key>` | Print that key's JSON (raw, unformatted when piped) | yes |
| `payload copy <key>` (`cp`) | Put that key's JSON on the system clipboard | yes |
| `payload store` | Save a new key (prompts for the name, then reads JSON) | yes, via stdin — see below |
| `payload update` | Replace an existing key's JSON | no — needs a menu; write the file instead |
| `payload drop <key>...` | Delete the named keys after a y/N confirmation | yes, pipe `y` |
| `payload table [page]` | Browse keys in a table (10 per page) | prints one page when piped |
| `payload env <name>` | Print an env vault value (raw, no trailing newline when piped) | yes |
| `payload env set <name> [value]` | Set a value; reads it from stdin when no value is given | yes |
| `payload env list` | Print env value names, one per line (never values) | yes |
| `payload env drop <name>...` | Delete env values after a y/N confirmation | yes, pipe `y` |
| `payload env table` | Browse env values, masked (prints one masked page when piped) | prints one page when piped |
| `payload curl <name> [flags...]` | Run a saved curl request; extra flags (e.g. `-vvk`, `-s`) are appended; `--pretty` (payload's own, not passed to curl) indents a JSON response. Steps on stderr, response on stdout, exits with curl's code | yes |
| `payload curl set <name> [command]` | Save a curl command (repairs common paste damage first); reads it from stdin when not given | yes, via stdin |
| `payload curl show <name>` | Print a saved command as stored, `{{placeholders}}` and all | yes |
| `payload curl list` | Print saved curl request names, one per line | yes |
| `payload curl drop <name>...` | Delete saved curl requests after a y/N confirmation | yes, pipe `y` |
| `payload curl table [page]` | Browse requests: enter run, e edit, a add, c copy, d delete | prints one page when piped |
| `payload ssh` | Fuzzy search list of every login as folder/login (enter connect, ctrl+t table) | prints the list when piped |
| `payload ssh new` | Form to add an ssh login (asks for a client folder first if there is none); a login can be marked jumpable and others can pick it as their jump host | no — interactive |
| `payload ssh table` | Table of client folders and ssh logins (n folder, s login, enter connect); alias `clients` | prints a tree when piped |
| `payload ssh <folder/login\|num>` | Connect; copies each password to the clipboard when ssh prompts — needs the user at the terminal | no — interactive |
| `payload ssh <folder/login\|num> -p` | Copy the login's password to the clipboard without connecting | yes |
| `payload ssh list` | Print every login as `<num>` then `folder/subfolder/login` (tab-separated); nums are fixed per login, in creation order | yes |
| `payload ssh show <path>` | Print a login's ssh command (no passwords) | yes |
| `payload ssh export [file.zip] [--no-passwords]` | Zip of all folders, logos and logins; passwords encrypted with a passphrase (`PAYLOAD_SSH_PASSPHRASE`) | yes |
| `payload ssh import <file.zip> -y` | Add/update folders and logins by ID from an export | yes, with `-y` |
| `payload ssh settings` | Set, change or remove the master password for payload ssh and the env vault | no — interactive |
| `payload ssh forgot` | Forgotten master password: emails a one-time code to the `payload auth login` email (via `payload settings smtp`), then asks for a new password | no — interactive |
| `payload settings smtp` | Set up the mail provider for reset codes: Mailtrap (API token, default) or any SMTP server | no — interactive |
| `payload settings smtp test [email]` / `status` / `remove` | Send a test email / show / remove the mail provider | yes |
| `payload ssh lock` / `unlock` | Lock now / unlock for 10 hours. While locked (master password set), every other `payload ssh` command, every `payload env` command, and anything that fills in `{{name}}` values (printing/copying a payload, `payload curl`) fails without a terminal with "payload is locked": ask the user to run `payload ssh unlock` | lock: yes · unlock: no |
| `payload curl path` | Print the curl `payload curl` runs: the bundled `bin/curl/curl.exe` if present, else the one on PATH | yes |
| `payload curl install` | Download the bundled curl for this release, verified against SHA256SUMS (Windows only) | yes |
| `payload clients` | Table of computers running `listen`; enter opens a text area, Ctrl+S sends to that one; `s` opens clipboard settings to hold a client's text for approval. Piped: prints the table | prints the table when piped |
| `payload clipboard listen` | Receive text from other computers on the network onto this clipboard; runs until Ctrl+C | no — long-running; don't start it for the user |
| `payload clipboard [text]` | Send text (or stdin, or the current clipboard when neither) to every `listen`er on the local network; exits 1 when none received it | yes |
| `payload auth login` | Log in with GitHub in the browser (local 127.0.0.1 callback); stores the token encrypted | no — needs the user's browser |
| `payload auth status` | Show the GitHub login and check the token still works; exit 1 if not | yes |
| `payload auth logout` | Delete the stored token | yes |
| `payload sync push` | Make the private sync repo `<login>/payload-sync` (fixed name) match this computer | yes |
| `payload sync pull -y` | Make this computer match the sync repo; backs up replaced/deleted files to `.cache/sync-backup/` | yes, with `-y` |
| `payload sync` | Show the sync setup | yes |
| `payload path` | Print the storage folder | yes |
| `payload settings` | Print the settings file path | yes |
| `payload settings name` | Print the name other computers see (settings `"name"`, else the computer name) | yes |
| `payload settings set-name <name>` | Set that name (saved as `"name"` in settings.json) | yes |
| `payload setup` | Create `customization/settings.json` if missing, rewrite this README, add tab completion to shell profiles | yes |
| `payload completion bash\|zsh\|powershell\|install` | Print the tab-completion script for a shell, or add it to the bash/zsh/PowerShell profiles; `payload ssh <tab>` completes login paths (not while locked) | yes |
| `payload ai` | Print this guide (markdown) | yes |
| `payload version` | Print the version | yes |
| `payload changelog [version]` | Print the release history built into this binary (markdown when piped), or one version's section | yes |
| `payload fix` | Reinstall the current version from its release (checksum-verified; recreates a missing settings file) | yes |
| `payload fix --verify` | Check the installed binary against its release's SHA256SUMS; exit 1 on mismatch | yes |
| `payload doctor` | Check the install; when a newer release exists, prints "What's new" (the changelog since this version) and offers to update (answers y/N) | yes; pipe `y` to update |
| `payload` (no arguments) | Interactive picker; prints key names when piped | piped only |

Commands without a key (`payload`, `payload update`, `payload drop`, `payload copy`) open interactive
menus on a real terminal. When you run commands from a script or tool, always pass the key.

### Non-interactive recipes

```sh
payload list                                   # what is saved
payload create_order                           # read one payload (raw JSON on stdout)
payload create_order > body.json               # save it to a file
curl -X POST -d "$(payload create_order)" ...  # use it as a request body

# store a new key: first line = key name, the rest = JSON until end of input
{ echo create_order; cat body.json; } | payload store

# overwrite an existing key: answer the overwrite prompt with y
{ echo create_order; echo y; cat body.json; } | payload store

echo y | payload drop create_order             # delete (confirmation answered)
```

Saving accepts any text; it warns, but still saves, when the content is not valid JSON.

## Env vault and placeholders

A payload may contain `{{name}}` (spaces inside the braces allowed). `payload <key>` and `payload copy <key>`
replace each one with the value from `vault/env.json`; the file on disk keeps the placeholder. A name that is
not set is left as written and reported on stderr. To change a URL or token for every payload, set it once:

```sh
payload env set localUrl http://localhost:8000
printf '%s' "$TOKEN" | payload env set token   # value from stdin, kept out of shell history
payload env localUrl                           # -> http://localhost:8000
```

When you edit a payload file directly, keep the `{{name}}` placeholders rather than writing values in.
Values are stored in plain text; do not print secrets back to the user unless they ask.

## Saved curl requests

`vault/curl.json` maps a name to a full curl command (multi-line with `\` continuations is fine).
`payload curl <name>` splits it like a shell, fills `{{name}}` placeholders from the env vault, appends
any extra arguments and runs `curl`. Progress lines (`● Loaded …`, `● Filled in …`, the exact command,
`● Done in …`) go to stderr; only curl's own output goes to stdout. Request bodies of any size work:
when the command line would exceed Windows' 32,767-character limit, long option values are passed to
curl through temporary `-K` config files (deleted afterwards), and the step output shortens them.

```sh
# save: the command from stdin (keeps quoting intact — prefer this over passing it as an argument)
cat <<'EOF' | payload curl set risk_score
curl --request POST \
  --url '{{riskUrl}}/api/v1/cdd/risk/score?cddtype=individual' \
  --header 'Authorization: Bearer {{token}}' \
  --header 'Content-Type: application/json' \
  --data '{"categorytype": "individual"}'
EOF

payload curl risk_score -s                 # run it, response body only
payload curl risk_score -vvk               # verbose, skip TLS verification
payload curl risk_score -s --pretty        # JSON response indented (non-JSON printed as-is)
payload curl show risk_score               # what is saved
```

On save, payload fixes a leading `$` prompt, spaces after a continuation `\`, curly quotes, a missing
`curl`, a lower-case method and trailing commas in a JSON `--data` body, printing `● Fixed: …` for each;
it warns about invalid JSON bodies, headers without `:` and a missing URL. Keep tokens and base URLs as
`{{name}}` placeholders in the env vault rather than writing them into the saved command. Running a
request makes a real network call — confirm with the user before running one that changes data.

On Windows, `payload curl` runs its own bundled curl (`bin/curl/curl.exe`, the official curl.se build
shipped with each release), so behaviour doesn't depend on which curl the shell has. It is installed by
the installer, `payload setup`, `payload doctor` and `payload fix`; `payload curl install` fetches it on
demand. It is deliberately not on PATH — to call it directly use `"$(payload curl path)"`.

## Clipboard

`payload copy <key>` uses the OS clipboard: Win32 on Windows, `pbcopy` on macOS, and on Linux
`wl-copy`, `xclip` or `xsel` when installed. Without those, payload keeps the text available itself in a
small background process, as `xclip` does, until something else is copied. That needs a graphical
session (it does not work over plain SSH).

Shared clipboard: `payload clipboard <text>` finds listeners with a UDP broadcast on port 47321 and
sends over TCP on the same port, unencrypted, to every computer on the network running
`payload clipboard listen`. It sends to other people's machines — confirm before sending anything,
and never send secrets or tokens.

Clipboard holds: `customization/settings.json` → `"clipboard_clients": {"<device id>": {"name": "...", "hold": true}}`.
A held client's text is shown in `payload clipboard listen` but not copied. Device IDs (`pd-` + 16 hex)
come from the OS machine ID and survive reinstalls. Prefer the settings screen (it also notifies the
client) over editing this by hand.

## SSH logins

`vault/ssh.json` holds folders (`type: "folder"`, optional emoji `icon` or `logo` file) and logins
(`type: "ssh"`, `command`, optional `jump` host). A login's passwords are in the env vault under
`ssh_<id>`: a plain value, or with a jump host a group `{"server": "…", "jump": "…"}` read as
`ssh_<id>.server` / `ssh_<id>.jump`. Env values can be such groups in general; `payload env <group>.<key>`
prints one value. Don't print passwords back to the user unless they ask; connecting needs the user at
the terminal (they paste each password).

## Sync

`payload sync push` uploads payloads (`payloads/<key>.json`), `vault/curl.json` and
`customization/settings.json` (without the per-computer `"name"`) to a private GitHub repo as one commit;
`payload sync pull -y` replaces the local copies with the repo's, deleting local payloads the repo lacks.
The login is a GitHub App installed only on `<login>/payload-sync`, so payload cannot reach any other
repository; the user creates that private repo and installs the app once.
The env vault and the login are never synced. Pull deletes and overwrites files — confirm with the
user before running it. Both need `payload auth login` first, which the user must do in their browser.

## Updates

Once a day payload asks GitHub for the latest release tag. If it is newer, commands print
`New version vX.Y.Z available (you have …) — run: payload doctor` on stderr (terminals only; never in
piped output). Offline, it prints `Version check failed (no internet connection)` once a day.
To update for the user: `echo y | payload doctor` (it verifies the download against the release's
`SHA256SUMS` and refuses a mismatch). To disable the check: `"update_check": false` in
`customization/settings.json` or `PAYLOAD_NO_UPDATE_CHECK=1`.

## Customization

`customization/settings.json` overrides key bindings for the interactive table and JSON editor.
Each action takes a list of keys; an action left out (or the whole file deleted) uses the defaults
below. Ctrl+C always quits.

```json
{
  "update_check": true,
  "name": "snype",
  "keybinds": {
    "table": {
      "up": ["up", "k"],
      "down": ["down", "j"],
      "next_page": ["right", "l", "pgdown", "n", "space"],
      "prev_page": ["left", "h", "pgup", "p"],
      "first": ["home", "g"],
      "last": ["end", "G"],
      "view": ["enter"],
      "copy": ["c"],
      "delete": ["d", "delete"],
      "confirm_delete": ["y", "Y"],
      "quit": ["q", "esc"]
    },
    "env_table": {
      "reveal": ["v"],
      "reveal_all": ["V"]
    },
    "curl_table": {
      "run": ["enter"],
      "edit": ["e"],
      "add": ["a"]
    },
    "clients_table": {
      "send": ["enter"],
      "refresh": ["r"],
      "settings": ["s"]
    },
    "client_settings": {
      "hold": ["space", "enter", "h"]
    },
    "ssh_table": {
      "open": ["enter"],
      "back": ["backspace", "left"],
      "new_folder": ["n"],
      "new_login": ["s"],
      "edit": ["e"],
      "copy_password": ["p"]
    },
    "editor": {
      "save": ["ctrl+s"],
      "cancel": ["esc"]
    }
  }
}
```

Key names: letters and symbols as typed (case matters), `space`, `enter`, `esc`, `tab`, `backspace`,
`delete`, `up`, `down`, `left`, `right`, `home`, `end`, `pgup`, `pgdown`, and modifiers such as
`ctrl+s` or `alt+x`. To change a binding for the user, edit only the actions they ask about; the
change takes effect the next time payload starts. Run `payload setup` to recreate a deleted file.

Source and issues: https://github.com/snyype/payload-holder
