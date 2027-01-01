#!/bin/sh
# Review upstream drift in an isolated tree. Never change the build pins here.
set -eu
mkdir -p .scratch
work=$(mktemp -d .scratch/upstream.XXXXXXXX)
for owner in Amiga500 OnionUI; do
    repo="$owner/Onion"
    gh api --paginate "repos/$repo/branches?per_page=100" -q '.[]|[.name,.commit.sha]|@tsv' > "$work/$owner.tsv"
    gh api "repos/$repo/releases/latest" -q .tag_name > "$work/$owner.tag"
    printf '%s: %s (%s branches)\n' "$repo" "$(cat "$work/$owner.tag")" "$(wc -l < "$work/$owner.tsv")"
done
ref=${1:-$(cat "$work/Amiga500.tag")}
cp apps/os/minipick.patch "$work/patch"
cd "$work"
git init -q
for file in static/build/.tmp_update/runtime.sh static/dist/miyoo/app/.tmp_update/install.sh; do
    mkdir -p "$(dirname "$file")"
    gh api --method GET "repos/Amiga500/Onion/contents/$file" -f ref="$ref" -H "Accept: application/vnd.github.raw+json" > "$file"
done
if git apply --check patch 2>/dev/null; then
    git apply patch
else
    # RedOnion 4.6.2 wraps the unchanged MainUI block with fast boot calls.
    # Reduce context only for this replacement in the disposable review tree.
    runtime=static/build/.tmp_update/runtime.sh
    test "$(grep -c '^    fast_boot_hold_mode$' "$runtime")" -eq 1
    git apply --include='static/dist/*' patch
    git apply -C0 --include='static/build/*' patch
    grep -A 3 '^    fast_boot_hold_mode$' "$runtime" | grep -q 'MiniPick hands'
    grep -B 2 '^    fast_boot_hold_end$' "$runtime" | grep -q './MainUI '
    echo 'Fast boot context changed. Human review required before adopting this build.'
fi
sh -n static/build/.tmp_update/runtime.sh
sh -n static/dist/miyoo/app/.tmp_update/install.sh
echo "Both hooks apply to $ref. Inspect $work before updating pins."
