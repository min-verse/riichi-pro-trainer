#!/bin/sh
# Copies this app into a NEW folder laid out as its own repository (no git history), ready to push.
# Usage:  scripts/export-standalone.sh /path/to/new-folder      (the folder must not exist yet)
#
# What it changes, because the app currently lives inside a bigger repo:
#  - the schemas live outside the app folder (../shared/schemas), so they are copied to shared/schemas
#    inside the new repo and the one path that points at them (scripts/validate-schemas.mjs) is fixed;
#  - the app's CLAUDE.md becomes the root CLAUDE.md, and PROGRESS.md is copied with its paths shortened;
#  - it runs `git init` but makes NO commit, so you decide the first commit.
set -eu
dest="${1:?usage: export-standalone.sh /path/to/new-folder}"
here="$(cd "$(dirname "$0")/.." && pwd)"          # .../riichi-pro-trainer
root="$(cd "$here/.." && pwd)"                    # the repo that holds shared/ and PROGRESS.md
[ -e "$dest" ] && { echo "refusing: $dest already exists" >&2; exit 1; }
mkdir -p "$dest"
rsync -a --exclude node_modules --exclude .next --exclude .git --exclude '*.tsbuildinfo' \
      --exclude .DS_Store --exclude next-env.d.ts "$here"/ "$dest"/
mkdir -p "$dest/shared"
rsync -a --exclude .DS_Store "$root/shared/schemas" "$dest/shared/"
sed -i.bak "s#'../../shared/schemas'#'../shared/schemas'#" "$dest/scripts/validate-schemas.mjs" && rm "$dest/scripts/validate-schemas.mjs.bak"
sed 's#riichi-pro-trainer/##g' "$root/PROGRESS.md" > "$dest/PROGRESS.md"
cat > "$dest/.gitignore" <<'IGN'
node_modules/
.next/
*.tsbuildinfo
next-env.d.ts
.DS_Store
.env
.env.*
IGN
(cd "$dest" && git init -q -b main)
echo "Exported to $dest (git initialized, nothing committed)."
