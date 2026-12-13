#!/bin/sh
#
# Copyright (c) 2026 Joshua Sing <joshua@joshuasing.dev>
#
# Permission to use, copy, modify, and distribute this software for any
# purpose with or without fee is hereby granted, provided that the above
# copyright notice and this permission notice appear in all copies.
#
# THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
# WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
# MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
# ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
# WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
# ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
# OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
#

set -eu

#
# Usage: backport.sh [-v] [-y] <minor> <commit>...
#
#  Opens a backport pull request into release/<minor> for each commit, oldest
#  first. Each pull request contains the commit cherry-picked with -x, with its
#  subject prefixed with "[release/<minor>]".
#
#  Each backport is shown and confirmed before it's pushed, unless -y is set to
#  skip confirmations. -v logs each step.
#
#  Commits should only be backported from main. Others must be on a branch on
#  the remote, and require confirmation separately (ignoring -y), and are
#  backported after those on the main branch.
#
#  If a cherry-pick conflicts, resolve it, run `git cherry-pick --continue`,
#  switch back, and run backport.sh again. Commits that have an open backport
#  pull request or are already backported are skipped.
#
#  Set REMOTE to use a remote other than origin. Pull requests are opened in
#  gh's default repository, which must be the same repository as REMOTE.
#

REMOTE=${REMOTE:-origin}

progname="${0##*/}"
skip_confirm=0
verbose=0

log() {
	echo "$progname: $*" >&2
}

debug() {
	[ "$verbose" = 0 ] || log "$@"
}

fatal() {
	log "error: $*"
	exit 1
}

usage() {
	echo "usage: $progname [-v] [-y] <minor> <commit>..." >&2
	exit "${1:-2}"
}

has_tty() {
	# failed redirection on special : builtin exits shell, so run in sub-shell
	(: < /dev/tty) 2> /dev/null
}

# Ask the terminal a yes/no confirmation question and return the result.
ask() {
	printf '%s [y/N]? ' "$1" > /dev/tty
	read -r answer < /dev/tty || return 1
	case "$answer" in
	[yY] | [yY][eE][sS]) return 0 ;;
	*) return 1 ;;
	esac
}

confirm() {
	[ "$skip_confirm" = 1 ] || ask "$1"
}

is_on_main() {
	git merge-base --is-ancestor "$1" "$REMOTE/main"
}

# Print the branches on REMOTE that contain SHA.
remote_branches() {
	git for-each-ref --contains "$1" --format='%(refname:lstrip=2)' "refs/remotes/$REMOTE/"
}

# Print the commit REV formatted with FORMAT (see git log --format).
format_commit() {
	git rev-list --no-commit-header --max-count=1 --format="$1" "$2"
}

# Check dependencies are installed, there is a terminal to confirm (unless -y),
# the working tree is clean, and the release branch exists on the remote.
check_ready() {
	minor=$1

	printf '%s\n' "$minor" | grep -qx '[0-9][0-9]*\.[0-9][0-9]*' \
		|| fatal "invalid minor version: $minor (expected X.Y)"

	command -v gh > /dev/null || fatal "cannot find gh"
	gh auth status > /dev/null 2>&1 || fatal "gh is not authenticated; run gh auth login"

	[ "$skip_confirm" = 1 ] || has_tty \
		|| fatal "no terminal to confirm with; pass -y to open pull requests without confirming"

	git update-index -q --refresh
	git diff-index --quiet HEAD -- || fatal "working tree has uncommitted changes"

	debug "fetching $REMOTE"
	git fetch --quiet "$REMOTE"
	git rev-parse --quiet --verify "$REMOTE/release/$minor" > /dev/null \
		|| fatal "$REMOTE/release/$minor does not exist; create it with:" \
			"git push $REMOTE 'v$minor.0^{commit}:refs/heads/release/$minor'"
}

# Resolve full hash of COMMIT, printing nothing if it is already backported to
# BASE. Exits if the commit is a merge, is not on a branch on REMOTE, or is
# already on BASE.
resolve_commit() {
	base=$1
	commit=$2
	sha=$(git rev-parse --quiet --verify "$commit^{commit}") || fatal "unknown commit: $commit"

	if git rev-parse --quiet --verify "$sha^2" > /dev/null; then
		fatal "$commit is a merge commit"
	fi
	if ! is_on_main "$sha"; then
		[ -n "$(remote_branches "$sha")" ] \
			|| fatal "$commit is not on any branch on $REMOTE; push it first"
	fi
	if git merge-base --is-ancestor "$sha" "$REMOTE/$base"; then
		fatal "$commit is already on $base"
	fi

	existing=$(git rev-list --abbrev-commit --fixed-strings \
		--grep="(cherry picked from commit $sha)" "$REMOTE/$base") \
		|| fatal "cannot search $REMOTE/$base for backports of $commit"
	if [ -n "$existing" ]; then
		log "skipping $commit, already backported to $base in $existing"
		return
	fi

	echo "$sha"
}

# Warn that SHA is not on main and show the remote branches it is on, then ask
# to backport it anyway. Exits unless confirmed.
confirm_off_main() {
	sha=$1

	log "warning: $(format_commit '%h %s' "$sha")"
	log "is not on $REMOTE/main. It is on:"
	remote_branches "$sha" | sed 's/^/  /' >&2
	has_tty || fatal "confirming a commit that is not on main needs a terminal"
	ask "Backport it anyway" || fatal "aborted"
}

# Print the given commits one per line: those on main sorted by age (oldest
# first), then the rest in the given order.
sort_commits() {
	i=0
	for sha in "$@"; do
		i=$((i + 1))
		if is_on_main "$sha"; then
			echo "0 $(git rev-list --count "$sha") $sha"
		else
			echo "1 $i $sha"
		fi
	done | sort -k1,1n -k2,2n | cut -d' ' -f3
}

# Switch to BRANCH, creating it from BASE and cherry-picking SHA onto it if it
# doesn't exist. Fails if the cherry-pick stops on a conflict.
cherry_pick() {
	base=$1
	branch=$2
	sha=$3

	if git show-ref --verify --quiet "refs/heads/$branch"; then
		debug "switching to existing $branch"
		git switch --quiet "$branch" || fatal "cannot switch to $branch"
		return
	fi
	debug "creating $branch from $REMOTE/$base"
	git switch --quiet --no-track -c "$branch" "$REMOTE/$base" || fatal "cannot create $branch"

	debug "cherry-picking $sha"
	# don't sign, prefix_subject amends and signs the commit
	git -c commit.gpgsign=false cherry-pick -x "$sha" >&2
}

# Amend the commit at HEAD to prefix its subject with "[<base>]", unless it
# is already prefixed.
prefix_subject() {
	base=$1

	case "$(format_commit %s HEAD)" in
	"[$base] "*) debug "subject already prefixed" ;;
	*)
		debug "prefixing subject with [$base]"
		message=$(format_commit %B HEAD)
		printf '%s\n' "$message" | sed "1s|^|[$base] |" \
			| git commit --quiet --amend --cleanup=verbatim -F -
		;;
	esac
}

# Prefix the cherry-picked commit on BRANCH, then push it and open a pull
# request into BASE once confirmed, titled and described by the commit message.
open_pr() {
	base=$1
	branch=$2
	sha=$3

	[ "$(git rev-list --count "$REMOTE/$base..HEAD")" -eq 1 ] \
		|| fatal "$branch must have exactly one commit on top of $REMOTE/$base"
	format_commit %B HEAD | grep -qxF "(cherry picked from commit $sha)" \
		|| fatal "the commit on $branch is not a cherry-pick of $sha with -x"
	prefix_subject "$base"

	if [ "$skip_confirm" = 0 ]; then
		echo >&2
		git --no-pager show --no-show-signature --stat HEAD >&2
		echo >&2
	fi
	if ! confirm "Push $branch and open a pull request into $base"; then
		log "skipped; run the same command again to open it later, or delete $branch"
		return 0
	fi

	body=$(format_commit %b HEAD)
	is_on_main "$sha" || body="$body

**$sha is not on \`main\`.**"

	debug "pushing $branch to $REMOTE"
	git push --quiet -u "$REMOTE" "$branch"
	debug "opening pull request into $base"
	gh pr create --base "$base" --head "$branch" \
		--title "$(format_commit %s HEAD)" --body "$body"
}

# Print how to resolve the cherry-pick conflict on BRANCH and continue
# backporting from SHA.
conflict_help() {
	minor=$1
	branch=$2
	start=$3
	sha=$4
	commits=$5

	opts=""
	[ "$verbose" = 0 ] || opts="-v "
	[ "$skip_confirm" = 0 ] || opts="$opts-y "
	rest=$(echo "$commits" | sed -n "/^$sha\$/,\$p" | cut -c1-12 | tr '\n' ' ')
	log "cherry-pick stopped on $branch. Resolve the conflicts, then run:"
	log "  git cherry-pick --continue"
	log "  git switch ${start:-<previous branch>}"
	log "  $0 $opts$minor $rest"
}

main() {
	while getopts hvy opt; do
		case "$opt" in
		v) verbose=1 ;;
		y) skip_confirm=1 ;;
		h) usage 0 ;;
		*) usage ;;
		esac
	done
	shift $((OPTIND - 1))
	[ $# -ge 2 ] || usage

	minor=$1
	base="release/$minor"
	shift
	check_ready "$minor"

	# resolve every commit before opening any pull request
	for c in "$@"; do
		sha=$(resolve_commit "$base" "$c") || exit
		shift
		[ -n "$sha" ] || continue
		if is_on_main "$sha"; then
			debug "$c is $sha, on $REMOTE/main"
		else
			debug "$c is $sha, not on $REMOTE/main"
			confirm_off_main "$sha"
		fi
		set -- "$@" "$sha"
	done
	if [ $# -eq 0 ]; then
		log "nothing to backport"
		return
	fi
	commits=$(sort_commits "$@")
	debug "backporting in order: $(echo "$commits" | cut -c1-12 | tr '\n' ' ')"

	start=$(git symbolic-ref --quiet --short HEAD) || start=""
	for sha in $commits; do
		# fixed length, as --short can grow between runs and break resuming
		branch="backport/$minor-$(printf '%.12s' "$sha")"
		log "$(format_commit '%h %s' "$sha")"

		pr=$(gh pr list --head "$branch" --base "$base" --state open --json url --jq '.[0].url')
		if [ -n "$pr" ]; then
			log "skipping, $branch already has a pull request: $pr"
			continue
		fi
		debug "no open pull request for $branch"

		if ! cherry_pick "$base" "$branch" "$sha"; then
			conflict_help "$minor" "$branch" "$start" "$sha" "$commits"
			exit 1
		fi
		open_pr "$base" "$branch" "$sha"
	done

	if [ -n "$start" ]; then
		debug "switching back to $start"
		git switch --quiet "$start"
	fi
}

main "$@"; exit
