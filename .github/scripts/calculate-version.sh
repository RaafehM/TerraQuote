#!/usr/bin/env bash
set -euo pipefail

# Determines the next semantic version based on commit messages.
# Looks for lines in commit messages matching: "semver: major|minor|patch"
# Highest priority directive across all commits wins (major > minor > patch).
# If no directive is found, defaults to patch.

current_tag="$(git describe --tags --abbrev=0 2>/dev/null || true)"
base_range=""
if [[ -n "$current_tag" ]]; then
  base_range="${current_tag}..HEAD"
else
  base_range="HEAD"
  current_tag="v0.0.0"
fi

highest_bump="patch"

while IFS= read -r commit; do
  # Extract semver directive lines.
  while IFS= read -r line; do
    value="$(echo "$line" | awk -F':' '{print tolower($2)}' | xargs)"
    case "$value" in
      major)
        highest_bump="major"
        ;;
      minor)
        if [[ "$highest_bump" != "major" ]]; then
          highest_bump="minor"
        fi
        ;;
      patch)
        # Patch is lowest priority; nothing to change.
        ;;
      "")
        # No value (should not happen with regex), ignore.
        ;;
      *)
        echo "Invalid semver directive value: $value" >&2
        exit 1
        ;;
    esac
  done < <(printf "%s\n" "$commit" | grep -Eiq 'semver:\s*(major|minor|patch)' && printf "%s\n" "$commit" | grep -Ei '^semver:\s*(.*)$')
done < <(git log --pretty=format:%B $base_range)

strip_v="${current_tag#v}"
IFS='.' read -r major minor patch <<<"$strip_v"
major=${major:-0}
minor=${minor:-0}
patch=${patch:-0}

case "$highest_bump" in
  major)
    major=$((major + 1))
    minor=0
    patch=0
    ;;
  minor)
    minor=$((minor + 1))
    patch=0
    ;;
  patch)
    patch=$((patch + 1))
    ;;
esac

next_version="v${major}.${minor}.${patch}"
echo "$next_version"

if [[ -n "${GITHUB_OUTPUT:-}" ]]; then
  echo "version=$next_version" >> "$GITHUB_OUTPUT"
fi
