#!/usr/bin/env bash
set -euo pipefail

# Generates release notes from commits since last tag.
# Groups by semver directive lines: "semver: major|minor|patch".
# Outputs markdown to stdout.

current_tag="$(git describe --tags --abbrev=0 2>/dev/null || true)"
if [[ -n "$current_tag" ]]; then
  range="${current_tag}..HEAD"
else
  range="HEAD"
  current_tag="v0.0.0"
fi

major_entries=()
minor_entries=()
patch_entries=()

while IFS= read -r commit_hash; do
  subject="$(git log -1 --pretty=format:%s "$commit_hash")"
  body="$(git log -1 --pretty=format:%b "$commit_hash")"

  bump="patch"
  while IFS= read -r line; do
    value="$(echo "$line" | awk -F':' '{print tolower($2)}' | xargs)"
    case "$value" in
      major) bump="major" ;;
      minor) if [[ "$bump" != "major" ]]; then bump="minor"; fi ;;
      patch) ;;
      *)
        echo "Invalid semver directive value in commit $commit_hash: $value" >&2
        exit 1
        ;;
    esac
  done < <(printf "%s\n%s\n" "$subject" "$body" | grep -Ei '^semver:\s*(.*)$' || true)

  entry="- ${subject} (${commit_hash:0:7})"
  case "$bump" in
    major) major_entries+=("$entry") ;;
    minor) minor_entries+=("$entry") ;;
    *)     patch_entries+=("$entry") ;;
  esac
done < <(git log --pretty=format:%H "$range")

echo "## Release Notes (since ${current_tag})"
echo
if [[ ${#major_entries[@]} -gt 0 ]]; then
  echo "### Breaking / Major changes"
  printf "%s\n" "${major_entries[@]}"
  echo
fi

if [[ ${#minor_entries[@]} -gt 0 ]]; then
  echo "### Features / Minor changes"
  printf "%s\n" "${minor_entries[@]}"
  echo
fi

if [[ ${#patch_entries[@]} -gt 0 ]]; then
  echo "### Fixes / Patch changes"
  printf "%s\n" "${patch_entries[@]}"
  echo
fi

if [[ ${#major_entries[@]} -eq 0 && ${#minor_entries[@]} -eq 0 && ${#patch_entries[@]} -eq 0 ]]; then
  echo "No changes found since ${current_tag}."
fi

if [[ -n "${GITHUB_OUTPUT:-}" ]]; then
  # Write notes to GITHUB_OUTPUT for downstream steps.
  {
    echo 'notes<<EOF'
    cat release-notes.md 2>/dev/null || true
    echo 'EOF'
  } >> "$GITHUB_OUTPUT"
fi
