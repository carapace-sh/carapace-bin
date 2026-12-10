#!/bin/sh
set -e

echo "# Conditions"
echo

carapace --condition | while read -r name description; do
  reference=$(carapace --condition "$name" | awk '/^reference:/ { print $2 }')
  printf -- '- [%s](%s) %s\n' "$name" "$reference" "$description"
done
