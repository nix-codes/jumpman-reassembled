#!/usr/bin/env bash
# Builds a release from the last commit, and publishes it on GitHub if asked.
#
#   ./release.sh v1.0.0             build the archives in build/release
#   ./release.sh v1.0.0 --publish   run the tests, build, and publish them
#
# Publishing needs a clean main that's already pushed: it pushes no branch, and
# GitHub makes the tag. A v0 version, or one like v1.0.0-rc1, is a pre-release.
set -euo pipefail
cd "$(dirname "$0")"

die() { echo "release: $*" >&2; exit 1; }

version=${1:-}
[[ $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$ ]] ||
	die "usage: ./release.sh vX.Y.Z [--publish]"
publish=false
case ${2:-} in
"") ;;
--publish) publish=true ;;
*) die "unknown option $2" ;;
esac
[[ $# -le 2 ]] || die "too many arguments"
command -v zip >/dev/null || die "zip isn't installed"
[[ $(go env GOHOSTOS)/$(go env GOHOSTARCH) == linux/amd64 ]] || die "run it on 64-bit Linux"

commit=$(git rev-parse HEAD)
if $publish; then
	[[ $(git branch --show-current) == main ]] || die "not on main"
	[[ -z $(git status --porcelain) ]] || die "there are uncommitted changes"
	remote=$(git ls-remote origin refs/heads/main | cut -f1)
	[[ $remote == "$commit" ]] || die "main isn't what's on GitHub: push it first"
	[[ -z $(git tag -l "$version") ]] || die "tag $version exists here"
	[[ -z $(git ls-remote origin "refs/tags/$version") ]] || die "tag $version exists on GitHub"
	gh auth status >/dev/null || die "gh isn't logged in"
	make test
fi

# Built from the commit, not the working folder, so that nothing else gets in.
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/src"
git archive "$commit" | tar -x -C "$work/src"

name=jumpman-reassembled-$version
linux=$name-linux-amd64
windows=$name-windows-amd64
mkdir "$work/$linux" "$work/$windows"
(
	cd "$work/src"
	GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "../$linux/jumpman" ./cmd/jumpman
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H=windowsgui" -o "../$windows/jumpman.exe" ./cmd/jumpman
	cp README.md "../$linux/"
	cp README.md "../$windows/"
)

out=$PWD/build/release/$version
mkdir -p "$out"
rm -f "$out/$linux.tar.gz" "$out/$windows.zip" "$out/SHA256SUMS"
(
	cd "$work"
	tar -czf "$out/$linux.tar.gz" --owner=0 --group=0 "$linux"
	zip -qr "$out/$windows.zip" "$windows"
	cd "$out"
	sha256sum "$linux.tar.gz" "$windows.zip" >SHA256SUMS
)
echo "Built from ${commit:0:7}:"
ls -lh "$out"

if ! $publish; then
	echo "Not published. To publish: ./release.sh $version --publish"
	exit
fi
flags=()
[[ $version == v0.* || $version == *-* ]] && flags+=(--prerelease)
gh release create "$version" --target "$commit" --title "Jumpman Reassembled $version" \
	--generate-notes "${flags[@]}" "$out/$linux.tar.gz" "$out/$windows.zip" "$out/SHA256SUMS"
