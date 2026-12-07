# Changelog

Every release has a section here; the release build publishes it as the GitHub release notes and
`payload doctor` shows it under "What's new" before updating. `payload changelog` prints this file.

## v2.12.0 — 2026-12-08

- **Tab completion for `payload ssh`** in bash, zsh and PowerShell: `payload ssh a<tab>` offers the
  folders and logins starting with `a`, and a login's own name matches in any folder —
  `payload ssh amy<tab>` becomes `payload ssh clients/amy/amyserver-01`. `folder/<tab>` lists what is
  inside, and subcommands complete too. Installing or updating adds it to `~/.bashrc`, `~/.zshrc` and
  your PowerShell profile (or run `payload completion install`); open a new terminal to use it.
  Nothing completes while payload is locked.

## v2.11.0 — 2026-11-20

- **Forgot the master password? `payload ssh forgot`** emails a one-time 6-digit reset code to the
  email on your `payload auth login`; enter it and choose a new master password. The code works once,
  for 15 minutes and 5 tries. Also in `payload ssh settings` ("I forgot it"), and the lock prompt
  points to it after a few wrong tries. A "master password changed" email follows the reset.
- **`payload settings smtp`** sets up how payload sends email: **Mailtrap** with an API token (the
  default, with an optional sandbox inbox), or **Other** — Gmail, Outlook / Microsoft 365, Zoho,
  SendGrid, Mailgun, Amazon SES or any SMTP server. The password or token is stored encrypted
  (`vault/smtp.json`, not synced). `payload settings smtp test` sends a test email.

## v2.10.1 — 2026-11-19

- Fixed **`payload ssh`** on Linux and macOS not logging in after the password was entered: ssh kept
  waiting because the clipboard holder (payload's own, xclip or wl-copy) held its answer pipe open.

## v2.10.0 — 2026-11-19

- **The master password now guards the env vault too.** When one is set (`payload ssh settings`),
  every `payload env` command and anything that fills in `{{name}}` values (printing or copying a
  payload, `payload curl` runs) asks for it, then stays unlocked for 10 hours alongside payload ssh.
  Without a terminal these fail with "payload is locked"; inside `payload table` and
  `payload curl table`, copying an entry with `{{name}}` values says so instead.
  `payload ssh lock` / `unlock` lock and unlock both.
- **`payload ssh` password prompt:** shows `*` for each character typed or pasted, and **Ctrl+V**
  pastes the saved password on every system — even where Ctrl+V isn't the terminal's paste key (Linux)
  or the clipboard can't be reached. Ctrl+Shift+V (Linux) and right-click still paste too.

## v2.9.1 — 2026-11-19

- Fixed **`payload ssh`** on Linux failing to copy the password at the prompt ("could not copy …:
  no clipboard available (clipboard holder exited)"). payload's built-in clipboard now works there
  without xclip or wl-clipboard installed.

## v2.9.0 — 2026-11-16

- **Master password for payload ssh:** `payload ssh settings` sets, changes or removes one. Every
  `payload ssh` command (the list, `table`, `list`, `new`, connecting, `-p`, export/import…) then asks
  for it and stays unlocked for **10 hours** on that computer. **`payload ssh lock`** locks at once,
  **`payload ssh unlock`** unlocks ahead of time. Only a salted PBKDF2 hash is kept
  (`vault/ssh-lock.json`, not synced — delete it if you forget the password).
- **`payload ssh`** shows 10 logins at a time; ↑/↓ scroll through all of them and wrap around.
  While searching, every match is shown.
- Fixed **Jump through** (and the other choice lists in the ssh forms) showing only the last option
  until ↑ was pressed.

## v2.8.0 — 2026-11-16

- **`payload ssh`** shows each login's ssh command after its path, dimmed
  (`folder1/db  / ssh root@10.0.0.5`). **ctrl+o** hides or shows it and payload remembers the choice
  (`ssh_show_command` in `settings.json`); the key is configurable as `ssh_pick.toggle_command`.
- **`j`** in `payload ssh table` marks a login jumpable (or not) without opening the form.
- The login form asks "Through a jump host?" and "Can other logins jump through this one?" on their
  own page, and **Jump through** always lists the jumpable logins (a new login starts on the first).
- Fixed choice lists in the ssh forms (jump host, client folder, icon, parent) hiding the options
  above the current one until ↑ was pressed.

## v2.7.0 — 2026-11-16

- **Shared jump hosts:** mark an ssh login as **jumpable** ("Can other logins jump through this
  one?" in the login form) and other logins can pick it under *Jump through* instead of typing a
  jump host. Its user@host (and `-p` port) become their `-J` and its password is the jump password,
  looked up on every connect, so changing the jump login updates every login that goes through it.
  *Other host* still takes a jump host and password typed by hand.
- The table shows `· jumpable` and `via host (#N)`; deleting a login others jump through warns first.

## v2.6.0 — 2026-11-16

- **`payload ssh`** now opens a search list of every login as `folder/login`, fzf-style: type to
  filter (fuzzy; space-separated terms must all match), ↑/↓ to move (wraps around), enter to
  connect, ctrl+t for the table. Each row shows the login's number and its client's icon; logins
  through a jump host show ` - has jump`.
- **Login numbers:** every ssh login gets a fixed number in creation order (folders don't).
  `payload ssh 45` connects, **`payload ssh 45 -p`** copies its password without connecting, and
  typing the number in the search list jumps to it. `payload ssh list` prints the numbers.
- **`payload ssh new`** opens the add-login form (it asks for a client folder first if there is none).
- The folder table moved to **`payload ssh table`** (`payload ssh clients` still works) and is now a
  clean one-line-per-entry list: logos are drawn at text height and the large preview is gone.
- Opening a login copies its password to the clipboard right away, before ssh starts (each prompt
  still copies the matching one).
- Sharper logos: empty edges are cropped, colours are averaged in linear light, tiny icons keep the
  logo's real colours instead of blending them, and new logos are kept at 128 px.

## v2.5.0 — 2026-11-04

- New **`payload ssh clients`**: ssh logins in client folders (e.g. folder1 → subfolder1 → onboarding.ssh).
  `n` adds a folder — top-level clients get an emoji or a **PNG/JPEG logo**, drawn in the terminal —
  `s` adds a login, enter connects, `p` copies its password, `e` edits, `d` deletes.
- **Passwords on the clipboard, one prompt at a time:** when you connect, payload copies each password
  the moment ssh asks — the jump host's (`-J`), then the server's — and you paste it. Nothing is typed
  for you, and the clipboard is cleared when the session ends.
- A login's passwords are bound to it in the env vault as one entry, `ssh_<id>` — with a jump host a
  group holding both (`ssh_<id>.server`, `ssh_<id>.jump`). Env values can now be such groups.
- **`payload ssh export` / `import`:** one zip with every client, logo and login (same IDs), passwords
  encrypted with a passphrase.
- Windows releases bundle **Microsoft's OpenSSH client** in `bin\ssh` (checksum-verified, not on PATH);
  `payload ssh path` / `payload ssh install`, and `payload doctor` shows it.
- `payload sync` carries ssh folders, logins and logos (passwords stay in each computer's env vault).

## v2.4.1 — 2026-11-04

- The Windows `payload.exe` now has the payload icon (shown in Explorer, the taskbar and file
  Properties).

## v2.4.0 — 2026-11-04

- Every computer now has a **device ID** (`pd-` + 16 hex), made from the operating system's machine ID,
  so it stays the same across reinstalls. `payload doctor` shows it.
- **Hold a client's text for approval:** in `payload clients`, press `s` for clipboard settings and
  toggle a client with space. Their text then shows in your `payload clipboard listen` window but is not
  copied to your clipboard, and their send reports it as held.
- The client is told when you flag them (and when you release them) — straight away if they're
  listening, otherwise the next time payload sees them.
- `payload clients` shows a THEIR TEXT column (copied / on hold). Clients on older versions show as
  "copied (old version)" until they update.

## v2.3.2 — 2026-11-03

- After you approve the login, `payload auth login` opens the page to install the payload GitHub App on
  `payload-sync` (or to add the repo, if the app is installed without it) and waits until payload can
  reach the repo — no need to find the page yourself or run anything again.

## v2.3.1 — 2026-11-03

- Fixed `payload auth login` in v2.3.0, which was built with the old OAuth App and could not reach the
  sync repo. This build uses the payload GitHub App. Run `payload auth login` again after updating.

## v2.3.0 — 2026-11-03

- `payload sync` can now reach **only one repo**: `<you>/payload-sync`. Login is now a GitHub App
  installed on just that repo (Contents read & write), instead of a token with access to all your
  repositories. Create the private `payload-sync` repo and install the app once — `payload auth login`
  prints both links.
- The login callback is now `http://127.0.0.1:47322/callback`.
- Tokens renew themselves (8-hour access token, refresh token stored encrypted too).
- `payload auth status` checks the repo is reachable. `payload sync repo` no longer changes the repo.
- Log in again after updating: `payload auth login`.

## v2.2.0 — 2026-11-03

- New `payload auth login`: log in with GitHub in your browser (local `127.0.0.1` callback, state and
  PKCE checked). The token is stored encrypted — Windows DPAPI, or AES-256-GCM on macOS/Linux.
  `payload auth status` and `payload auth logout` too.
- New `payload sync push` / `payload sync pull`: keep payloads, saved curl requests and settings the same
  on every computer through a private GitHub repo (`<you>/payload-sync`, created on the first push).
  Pull asks first and backs up what it replaces. The env vault and your clients name are never synced.
- `payload doctor` shows the GitHub login.

## v2.1.1 — 2026-11-02

- `payload clients` now updates itself every 3 seconds: computers that start `payload clipboard listen`
  while the table is open appear on their own, and ones that stop drop off. `r` still searches right away.

## v2.1.0 — 2026-11-02

- `payload doctor` shows **What's new**: the changes in every release between yours and the latest,
  before asking to update.
- New `payload changelog [version]` prints the release history (works offline).
- Release notes on GitHub now come from this changelog.

## v2.0.0 — 2026-11-02

- Version 2: shared clipboard, clients table, saved curl requests and the env vault together.
  No changes since v1.11.0.

## v1.11.0 — 2026-11-02

- New `payload clients`: a table of everyone running `payload clipboard listen`; pick one, paste text
  and press Ctrl+S to send it to just them.
- Asks your name the first time; `payload settings set-name <name>` changes it and
  `payload settings name` prints it. Saved as `"name"` in settings.json.
- New `clients_table` key bindings (send, refresh).

## v1.10.0 — 2026-11-02

- New shared clipboard: `payload clipboard listen` receives text from other computers on the network
  onto your clipboard; `payload clipboard <text>` sends to every listener (or piped input, or your
  current clipboard).

## v1.9.0 — 2026-11-02

- `payload curl <name> --pretty` prints a JSON response indented and coloured; headers from `-i` are
  kept and non-JSON responses print as-is.

## v1.8.1 — 2026-11-02

- Fixed `payload curl` failing with "The filename or extension is too long" for very large request
  bodies: long values are passed to curl through temporary config files.

## v1.8.0 — 2026-11-02

- Windows releases bundle the official curl.se build at `bin\curl\curl.exe`, used by `payload curl`.
- New `payload curl path` and `payload curl install`.

## v1.7.0 — 2026-11-02

- New `payload curl`: save curl commands by name and run them with extra flags (e.g. `-vvk`), with
  step-by-step output and `{{name}}` placeholders from the env vault.
- `payload curl set` repairs common paste damage (prompts, curly quotes, trailing commas, …).
- New `payload curl table` to run, edit, add, copy and delete saved requests.

## v1.6.0 — 2026-10-19

- New env vault: `payload env set/list/drop/table`; payloads use values as `{{name}}`.
- Masked env table with show/hide.
- New `payload ai` prints a guide for AI assistants.

## v1.5.3 — 2026-10-08

- New `payload fix` reinstalls the current version; `payload fix --verify` checks the installed binary.

## v1.5.2 — 2026-10-08

- Available updates show in the payload view footer.

## v1.5.1 — 2026-10-08

- Downloads are verified against the release's SHA256SUMS; `payload doctor` can update dev builds.

## v1.5.0 — 2026-10-08

- Daily check for new versions and the new `payload doctor`.

## v1.4.0 — 2026-10-08

- Key-binding settings in `customization/settings.json`.
- Copy and delete from the table; built-in clipboard on Linux.

## v1.3.0 — 2026-10-07

- New `payload copy` and an arrow-key JSON editor for `store` and `update`.

## v1.2.0 — 2026-10-05

- Terminal UI, `payload table`, `payload <key>` direct lookup and `payload drop`.

## v1.1.0 — 2026-10-05

- New `payload version`; the installer skips or updates based on the installed version.

## v1.0.0 — 2026-10-05

- First release: save and retrieve named JSON payloads, with prebuilt binaries and `install.sh`.
