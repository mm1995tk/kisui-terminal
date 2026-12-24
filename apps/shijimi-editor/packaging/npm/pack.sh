#!/usr/bin/env bash
# Packs the npm packages of shj into OUT_DIR.
#
#   apps/shijimi-editor/packaging/npm/pack.sh VERSION SHJ_DIR OUT_DIR
#
# VERSION is X.Y.Z without the leading "v", or X.Y.Z-nightly.<yyyymmdd>.<sha>
# for a nightly. SHJ_DIR holds the shj of every OS and CPU, of the same channel, as
# packaging/build-shj.sh leaves them. OUT_DIR gets one tarball for each platform package
# (shijimi-editor-<os>-<cpu>-VERSION.tgz) and one for shijimi-editor itself,
# which depends on them as optionalDependencies. The main package of a nightly is
# shijimi-editor-nightly with the commands shj-nightly and shijimi-nightly, so it
# installs next to the stable one; the platform packages keep their names and only
# get the nightly version. Needs node and npm.
set -euo pipefail

usage="usage: apps/shijimi-editor/packaging/npm/pack.sh VERSION SHJ_DIR OUT_DIR"
version="${1:?$usage}"
shj_dir="${2:?$usage}"
out="${3:?$usage}"
channel=""
if [[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+-nightly\.[0-9]{8}\.[0-9a-f]+$ ]]; then
  channel="nightly"
elif [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "error: VERSION must be X.Y.Z or X.Y.Z-nightly.<yyyymmdd>.<sha>, got $version" >&2
  exit 1
fi

root="$(cd "$(dirname "$0")/../.." && pwd)"
mkdir -p "$out"
out="$(cd "$out" && pwd)"
shj_dir="$(cd "$shj_dir" && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

names=()
for bin in "$shj_dir/shj${channel:+-$channel}"-{linux,darwin}-*; do
  # shj-linux-x64 or shj-nightly-linux-x64
  cpu="${bin##*-}"
  os="${bin%-*}"
  os="${os##*-}"
  name="shijimi-editor-$os-$cpu"
  names+=("$name")
  dir="$work/$name"
  mkdir -p "$dir/bin"
  cp "$bin" "$dir/bin/shj"
  chmod +x "$dir/bin/shj"
  cp "$root/LICENSE" "$dir/"
  # shellcheck disable=SC2016 # ${OS} and ${CPU} are a JavaScript template literal, not shell
  NAME="$name" VERSION="$version" OS="$os" CPU="$cpu" node -e '
    const { NAME, VERSION, OS, CPU } = process.env;
    const { homepage, repository } = JSON.parse(require("fs").readFileSync(process.argv[2], "utf8"));
    const pkg = {
      name: NAME,
      version: VERSION,
      description: `The shj binary of shijimi-editor for ${OS} ${CPU}`,
      license: "MIT",
      homepage,
      repository,
      os: [OS],
      cpu: [CPU],
      files: ["bin"],
    };
    require("fs").writeFileSync(process.argv[1], JSON.stringify(pkg, null, 2) + "\n");
  ' "$dir/package.json" "$root/packaging/npm/shijimi-editor/package.json"
  (cd "$dir" && npm pack --pack-destination "$out" --loglevel warn >/dev/null)
done

dir="$work/shijimi-editor"
cp -R "$root/packaging/npm/shijimi-editor" "$dir"
cp "$root/LICENSE" "$root/README.md" "$dir/"
# optionalDependencies is made from the shj in SHJ_DIR, so the list of platforms is only in build-shj.sh.
# A nightly renames the package and its commands with "-nightly"; bin/shj.js stays.
VERSION="$version" CHANNEL="$channel" NAMES="${names[*]}" node -e '
  const fs = require("fs");
  const file = process.argv[1];
  const pkg = JSON.parse(fs.readFileSync(file, "utf8"));
  const suffix = process.env.CHANNEL ? `-${process.env.CHANNEL}` : "";
  pkg.name += suffix;
  pkg.version = process.env.VERSION;
  pkg.bin = Object.fromEntries(
    Object.entries(pkg.bin).map(([cmd, path]) => [cmd + suffix, path]),
  );
  pkg.optionalDependencies = Object.fromEntries(
    process.env.NAMES.split(" ").map((name) => [name, process.env.VERSION]),
  );
  fs.writeFileSync(file, JSON.stringify(pkg, null, 2) + "\n");
' "$dir/package.json"
(cd "$dir" && npm pack --pack-destination "$out" --loglevel warn >/dev/null)

ls -1 "$out"/*.tgz
