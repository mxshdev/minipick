#!/bin/sh
set -eu
mkdir -p .scratch/research/issues
for repo in OnionUI/Onion Amiga500/Onion Rparadise-Team/Koriki goweiwen/Allium Turro75/MyMinUI shauninman/MinUI spruceUI/sprigUI spruceUI/spruceOS LoveRetro/NextUI; do
    output=".scratch/research/issues/${repo%/*}-${repo#*/}.tsv"
    gh api --paginate "repos/$repo/issues?state=all&per_page=100" \
        -q '.[]|select(.pull_request==null)|[.html_url,.state,.title]|@tsv' > "$output.part"
    mv "$output.part" "$output"
done
wc -l .scratch/research/issues/*.tsv
