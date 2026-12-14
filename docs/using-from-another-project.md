# Using the UI from another project

The extension is a single Go module. It can be loaded ad hoc, installed into a
project, or vendored into a Piglet. Use the route that matches how the other
project runs.

The module targets the SDK shipped with PiG 1.9.0 (0.9.5) and newer. It uses
no unreleased SDK API.

## 1. Load it ad hoc

From any project, name the extension directory:

~~~sh
pig -ne --approve -e /path/to/pig-freehand-ui/extensions/freehand-ui
~~~

<code>-ne</code> keeps the globally configured extensions out of the run, so
another prompt-arrow or footer extension cannot conflict. Drop it if you want
your normal extensions too.

This uses the other project's settings, prompt and tools. The UI is the only
thing added.

## 2. Install it as an extension

From the other project's root, project-local:

~~~sh
pig install -l --approve /path/to/pig-freehand-ui/extensions/freehand-ui
~~~

or globally, by leaving out <code>-l</code>:

~~~sh
pig install --approve /path/to/pig-freehand-ui/extensions/freehand-ui
~~~

The project-local form adds the absolute path to the project's
<code>.pig/settings.json</code> under <code>packages</code>:

~~~json
{
  "packages": [
    "/path/to/pig-freehand-ui/extensions/freehand-ui"
  ]
}
~~~

After that, an ordinary <code>pig</code> in that project loads the UI. Remove it
with:

~~~sh
pig remove -l /path/to/pig-freehand-ui/extensions/freehand-ui
~~~

## 3. Git and GitHub origins

<code>git:</code> is a first-class origin family, both in a Piglet manifest and
in <code>pig install</code>. A repository-wide origin names the repo; a
<code>#subdirectory=</code> fragment selects a directory inside it.

Once this kit is in a GitHub repository, a Piglet can name the extension
directly:

~~~yaml
extensions:
  - name: freehand-ui
    origins:
      - git:github.com/OWNER/pig-freehand-ui@<commit>#subdirectory=extensions/freehand-ui
~~~

The ref before the fragment is any Git ref; use a full commit SHA or a tag for
a reproducible build. <code>#subdirectory</code> must be a relative path inside
the repository. If the extension module is the repository root, omit the
fragment.

The theme can come from the same repository:

~~~yaml
themes:
  - name: freehand
    origins:
      - git:github.com/OWNER/pig-freehand-ui@<commit>#subdirectory=.pig/themes
~~~

When the origin names a directory, PiG looks for the theme JSON inside it.

From another project, the installed form is the same source string:

~~~sh
pig install -l --approve \
  'git:github.com/OWNER/pig-freehand-ui@<commit>#subdirectory=extensions/freehand-ui'
~~~

Notes:

- A <code>git:</code> origin is cloned under
  <code>~/.pig/agent/git/&lt;host&gt;/&lt;hash&gt;/...</code> and kept as a cache.
  A new ref gets a new checkout.
- Use <code>git:https://github.com/OWNER/REPO.git@<commit>#subdirectory=...</code>
  or an <code>ssh://</code> URL when the shorthand or credentials need it.
- Builds record the resolved digests, so a floating branch works but makes the
  build depend on whatever that branch points at that day.
- The same restrictions apply: <code>#subdirectory</code> cannot escape the
  repository, and a selected directory must contain the extension module or
  theme files.

## 4. Vendor it into another Piglet

A Piglet manifest's <code>local:</code> origins must stay inside the Piglet's
own directory. An absolute path and a symlink that points outside are both
rejected by <code>pig piglet validate</code>. Copy the module in:

~~~sh
cd /path/to/other-piglet
mkdir -p vendor/extensions .pig/themes
cp -a /path/to/pig-freehand-ui/extensions/freehand-ui vendor/extensions/
cp /path/to/pig-freehand-ui/.pig/themes/freehand.json .pig/themes/
~~~

Then add it to the Piglet manifest:

~~~yaml
extensions:
  - name: freehand-ui
    origins: [local:./vendor/extensions/freehand-ui]

settings:
  tuiMode: fullscreen
  theme: freehand

themes:
  - name: freehand
    origins: [local:./.pig/themes/freehand.json]
~~~

Run it as usual:

~~~sh
pig --piglet ./your-piglet.yaml --approve
~~~

The rest of the manifest is yours: system prompt, context files, tools, model
and compaction settings are not part of this extension.

## The theme is optional

The UI reads the theme's named roles, so it works with any PiG theme. To get
the FreeHand palette, put <code>freehand.json</code> in the project's
<code>.pig/themes/</code> and set:

~~~json
{
  "theme": "freehand"
}
~~~

Without the theme, the look is the same but the colours are your project's.

## Updating

The installed and vendored forms are copies, not links. After changing the kit,
re-run <code>pig install</code> for the installed form, or copy again for the
vendored form. A Piglet build hashes the copied module, so a stale copy is
visible as a different build digest.

## Do I need to import the Go package?

No. The UI draws itself from PiG's events and session branch. The only optional
Go-level integration is publishing footer totals or notes on the event bus;
the channel names are plain strings, so a separate module can emit them
without importing <code>example.com/freehand-ui</code>. See the README's
event-bus table and <code>extensions/freehand-ui/contract.go</code>.
