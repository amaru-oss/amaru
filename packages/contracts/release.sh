#!/usr/bin/env bash
# Build the archive of a contracts release from a commit.
#
#   release.sh version                    the version at the top of CHANGELOG.md
#   release.sh build <folder> [<commit>]  the archive and its digest
#   release.sh check                      build it twice and test the result
#
# The archive has only what is in the commit, with the time of the commit and no
# owner, so a commit always gives the same bytes with the same gzip.
set -euo pipefail
shopt -s inherit_errexit # a failure inside $(...) ends the script too

package="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# In a folder of the repository, `git archive` looks only for what is in it.
repository="$(git -C "$package" rev-parse --show-toplevel)"
content=(LICENSE README.md CHANGELOG.md buf.yaml conformance.json event-projection.json
    baseline fixtures openapi proto schemas vectors)

version_at() { # <repository> <commit>
    git -C "$1" show "$2:packages/contracts/CHANGELOG.md" | sed -n 's/^## \([0-9][^ ]*\).*/\1/p' | sed -n 1p
}

build() { # <repository> <commit> <folder>
    local version name time
    version="$(version_at "$1" "$2")"
    [ -n "$version" ] || { echo "CHANGELOG.md has no version" >&2; return 1; }
    name="contracts-v$version"
    time="$(git -C "$1" log -1 --format=%cI "$2")"
    mkdir -p "$3"
    git -C "$1" -c tar.umask=0022 archive --format=tar --mtime="$time" --prefix="$name/" \
        "$2:packages/contracts" "${content[@]}" | gzip -9n >"$3/$name.tar.gz"
    (cd "$3" && sha256sum "$name.tar.gz" >"$name.tar.gz.sha256")
    echo "$3/$name.tar.gz"
}

check() {
    local commit first second folder name
    work="$(mktemp -d)"
    trap 'rm -rf "${work:?}"' EXIT
    commit="$(git -C "$repository" rev-parse HEAD)"
    first="$(build "$repository" "$commit" "$work/first")"

    # Another checkout, at another time, with another umask.
    git clone -q --no-checkout "$repository" "$work/clone"
    sleep 1
    second="$(umask 077 && build "$work/clone" "$commit" "$work/second")"
    cmp "$first" "$second"

    # What a consumer does, with no network.
    name="$(basename "$first")"
    (cd "$work/first" && sha256sum --quiet -c "$name.sha256")
    printf x >>"$second"
    if (cd "$work/second" && sha256sum --quiet -c "$name.sha256") >/dev/null 2>&1; then
        echo "a changed archive passes the check of its digest" >&2
        return 1
    fi

    # The archive needs nothing else from the repository: the suite passes on it.
    # The tests of routeguard are about the code of the Platform.
    tar -xzf "$first" -C "$work"
    folder="$work/${name%.tar.gz}"
    cp -r "$package"/{go.mod,go.sum,routeguard} "$package"/*.go "$folder"
    (cd "$folder" && go test -count=1 .)
    echo "$name: two builds are the same, $(cut -d' ' -f1 "$first.sha256")"
}

case "${1:-}" in
version) version_at "$repository" HEAD ;;
build) build "$repository" "$(git -C "$repository" rev-parse "${3:-HEAD}^{commit}")" "$(realpath -m "${2:?a folder}")" ;;
check) check ;;
*) sed -n '2,6s/^# \{0,1\}//p' "${BASH_SOURCE[0]}" >&2; exit 2 ;;
esac
