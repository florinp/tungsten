# Upgrading

An upgrade has three parts: the Go module, the npm package, and the registry files in your app. The first two belong to the framework. The third is yours, so the upgrade must not lose your edits.

```sh
go get github.com/florinp/tungsten@latest
laravel tungsten:upgrade
```

`tungsten:upgrade` moves the installed UI to the Go module's version. It:

1. reads the lock file and stops with "up to date" when the lock is at this version;
2. removes the `@tungsten` namespace from `components.json` if an older version added it (the registry is now read from GitHub, at the version's tag);
3. runs `npm install --save-exact @tungsten-admin/core@<version>`;
4. sets your modified files aside, deletes the pristine ones, and runs `npx tungsten sync` with the panel, the base adapter and your opt-in items at the new version's tag, which writes the new version of each file (and files new in this version) without prompting;
5. writes a diff for each modified file, puts your copy back, rewrites the lock file, and runs `tungsten:doctor`.

| Flag | Effect |
|---|---|
| `--dry-run` | List each file with what would happen to it. Runs nothing and changes nothing. |
| `--restore` | Recreate installed files you deleted. Without it, a deleted file stays deleted. |
| `--force a.tsx,b.tsx` | Replace these modified files with the new version anyway. Your copy is saved as `<path>.yours` next to the diff. |
| `--registry <source>` | Where the new files come from: a GitHub repository and ref, or a local build of the registry. Defaults to `florinp/tungsten-registry#v<version>`. |
| `--core <spec>` | The npm spec of `@tungsten-admin/core`, such as a path to a packed `.tgz`. |
| `--skip-skills` | Leave the agent skills as they are. |

Then run `npm run types:check` and `npm run build`.

The sync also installs the npm dependencies of the stock shadcn items the registry uses, as `shadcn add` does. That can turn an exact version you pinned in `package.json` back into a caret range; check the `package.json` diff.

## Changes in 0.5.1

0.5.1 works with [Laravel's localization](https://laravel.com/go/docs/localization), new in Laravel for Go v0.5.0. Two defaults change:

- **A panel with `Locales` sets Laravel's locale too.** `lang.Get` from `go.laravel.com/lang`, and mail, notifications and jobs sent from the panel, now use the language the panel picked, where they used `APP_LOCALE`.
- **A panel without `Locales` follows Laravel's locale.** With `APP_LOCALE=de` and a German catalogue, a panel that was in English is now in German. Call `Locales("en")` to keep it in English.

New in this version:

- **Catalogues read Laravel's plural objects**, such as `{"one": "…", "few": "…", "other": "…"}`, and **`lang.Trans`** makes a label from Laravel's own translations ([Translations](./i18n.md)).

In the browser, those plural forms need `@tungsten-admin/core` 0.5.1, which `tungsten:upgrade` installs. It also fixes the plural rules of locales with a region, such as `pt_BR`, which used English ones.

## Changes in 0.5.0

0.5.0 moves from Laravel for Go v0.3.0 to v0.5.0; there is no Tungsten 0.4. Apply [its upgrade guide](https://github.com/laravel/go-framework/blob/0.x/docs/upgrade.md) to your app, v0.4.0 first and then v0.5.0. In code written for a panel, look for:

- **`model.Attach` with a relationship's name.** It is now `model.AttachTo`, such as in an `OnRegister` function that adds the user to the new team: `model.AttachTo(ctx, &team, "members", u.ID)`. Search for it rather than rely on the compiler: a call that passes the key as a string still builds, and panics when it runs.
- **Notifications sent to the bell.** A notification's `Messages` method takes a `context.Context` first.
- **The panel's emails.** `Build` on `panel.ResetPasswordMail`, `panel.VerifyEmailMail` and `mfa.CodeMail` takes a `context.Context`, for tests that call it.

Tungsten itself changes:

- **Throttling counts an IPv6 `/64` network as one address** for login, registration and password resets, as Laravel for Go's own limits do.
- **Notifications sent in the same millisecond keep their order** in the bell again. Laravel for Go's ULIDs became lowercase, which broke it.
- **A form's buttons are no longer in a box.** Save and Cancel are a plain row at the form's end. While that end is below the screen they still float at the bottom, now on a bar as wide as the form.
- **The line beside a table's row actions** shows only while there are columns scrolled under them.

The last two are in `form.tsx` and `table/table.tsx`, which `tungsten:upgrade` replaces unless you changed them. The components need `@tungsten-admin/core` 0.5.0, which it installs.

## Changes in 0.3.0

0.3.0 moves to Laravel for Go v0.3.0. Apply [its upgrade guide](https://github.com/laravel/go-framework/blob/0.x/docs/upgrade.md#v0-3-0) to your app, then:

- **The user type implements `auth.Authenticatable`.** `panel.New[U]` requires it, as Laravel for Go does, so a user type without `AuthIdentifier`, `AuthPassword` and `AuthRememberToken` stops the build. Add them with value receivers ([Authentication](./auth.md)). Generic code of yours over a panel's user type needs `[U auth.Authenticatable]` instead of `[U any]`; so does `tungstentest`'s `ActingAs`.
- **The panel keys users by `AuthIdentifier()`**, not by reading the primary key field: two-factor setups, notifications, queued action runs and signed page references. Return the same text as before, `strconv.FormatInt(u.ID, 10)`, or existing two-factor setups and notifications stop matching their users.
- **`EmailVerification()` needs `auth.MustVerifyEmail`.** Add `HasVerifiedEmail` and `EmailForVerification` to the user type; the panel fails at startup without them. The panel asks them whether an address is verified, and still sets and clears the `EmailVerifiedAt` (or `EmailVerified`) field, so keep it.
- **Expired forms go back with a notice.** Laravel for Go now refuses a stale CSRF token with `403` `middleware.ErrCSRFTokenMismatch` where it used `419`. An Inertia visit to a panel that fails it goes back to its page with a "The page expired" notification, and an action modal says the page expired ([Expired pages](./auth.md#expired-pages)).
- **Translation keys:** `errors.419.title` and `errors.419.message` are gone, since nothing answers 419 any more; `errors.expired` is new. `errors.503.message` no longer mentions maintenance mode, which Laravel for Go removed.

The components need `@tungsten-admin/core` 0.3.0, which `tungsten:upgrade` installs.

## Changes in 0.2.3

0.2.3 changes some defaults an app may notice:

- **Actions denied with a reason are shown disabled.** An action whose `Can` or `Authorize` returns `auth.Deny("...")` with a message is now shown disabled, with the message as its tooltip, where it used to be hidden. Return `auth.Deny("")` to keep hiding it. The server refuses to run it either way. In tests, `AssertActionHidden` still passes for a disabled action, and `AssertActionDisabled(name, reason)` checks the reason.
- **`PersistInSession` no longer keeps the search.** Filters, sort and tab are still restored. Add `PersistSearchInSession()` to keep the search too.
- **The edit page's default header actions are Delete, then View.** They were View, then Delete.
- **A view page's heading is the record's title.** It was "View" and the title. The key is `resources.view.title`, now `:title`; override it in your translations to keep the old wording.
- **A false boolean is gray, not red,** in tables and infolists.
- **A theme with a primary colour sets `--chart-1` to `--chart-5`** to its shades, so charts follow the panel's colour instead of the app's CSS.
- **Translation keys:** `forms.date.utc` (":value UTC") is now `forms.date.zone` ("UTC"); `forms.characters` and `shell.skip` are new.

The components need `@tungsten-admin/core` 0.2.3, which `tungsten:upgrade` installs.

## The lock file

`tungsten:install` writes `resources/js/components/tungsten/.tungsten-lock.json`. It records the version that was installed and the SHA-256 of each file as it was written:

```json
{
  "files": {
    "resources/js/components/tungsten/page.tsx": "3f9a…",
    "resources/js/pages/tungsten/Page.tsx": "b07c…",
    "resources/js/tungsten.tsx": "e41d…"
  },
  "plugins": {
    "@announcements": {
      "files": { "resources/js/components/announcements/banner.tsx": "9a2e…" },
      "items": ["@announcements/banner"],
      "url": "https://example.com/r/{name}.json"
    }
  },
  "protocol": 1,
  "version": "0.5.1"
}
```

It covers everything under `resources/js/components/tungsten/`, plus `resources/js/pages/tungsten/Page.tsx` and `resources/js/tungsten.tsx`. [`tungsten:plugin`](./commands.md#tungsten-plugin) adds each plugin's files under `plugins`. Commit the lock file with the rest of your frontend.

## Pristine and modified files

The upgrade compares each installed file with its hash in the lock file:

- **Pristine** files match their hash: you have not edited them. The upgrade replaces them with the new version's files.
- **Modified** files differ: you have edited them. The upgrade leaves them as they are and writes a diff from your file to the new version instead.
- **Missing** files are in the lock but not on disk: you deleted them. The upgrade leaves them deleted unless you pass `--restore`.

`resources/js/tungsten.tsx` is yours after the install, and the upgrade never touches it.

## Diffs and the agent prompt

For each modified file, the upgrade writes two files under `storage/framework/tungsten-upgrade/<version>/`, at the file's path:

- `<path>.diff`, a unified diff that turns your file into the new version;
- `<path>.upstream`, the new version itself.

It also writes `PROMPT.md` there, and prints it: a prompt for a coding agent that lists each file with its diff and asks for the upstream changes to be merged in while keeping yours. `storage/` is outside `resources/`, so Vite never picks these files up.

After the upgrade, the lock file records the new version, the wire protocol, and the new version's hash for every file the sync wrote, including the modified ones. A modified file that you later merge up to the new version therefore counts as pristine again at the next upgrade. Deleted files keep their old record, so the next upgrade leaves them deleted too.

The lock file's `plugins` records let the upgrade and the doctor tell plugin files from the framework's.

## Agent skills

The upgrade also moves the [agent skills](./installation.md#agent-skills) in `.agents/skills/` to the new version, by the hashes the lock records under `skills`. A skill you haven't changed is replaced, a new one is added, and one you deleted stays deleted. A skill you changed is kept, and the new version is written next to the diffs as `<path>.upstream`. An app installed before the skills existed gets them all at its next upgrade.

## Checking an install

`laravel tungsten:doctor` checks an install after an upgrade. See [Commands](./commands.md#tungsten-doctor).
