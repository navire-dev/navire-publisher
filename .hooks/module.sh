#!/bin/sh

# Discover top-level modules by their module-local hooks.
# Adding either <module>/.hooks/pre-commit.sh or pre-push.sh enrolls a module.
MODULES=""
for module_dir in "$root"/*; do
  [ -d "$module_dir/.hooks" ] || continue
  [ -f "$module_dir/.hooks/pre-commit.sh" ] || [ -f "$module_dir/.hooks/pre-push.sh" ] || continue
  module=${module_dir#"$root/"}
  MODULES="$MODULES $module"
done
