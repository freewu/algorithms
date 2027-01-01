#!/usr/bin/env bash
# 生成发布里程碑的 Release Notes：
# 对比当前标签与上一个里程碑标签，按目录汇总本次里程碑的文件变更。
# 标签取自 RELEASE_TAG（优先）或 GITHUB_REF_NAME（tag push 时由 GitHub Actions 注入）。
set -euo pipefail

TAG="${RELEASE_TAG:-${GITHUB_REF_NAME:-}}"
if [[ -z "${TAG}" ]]; then
    echo "错误：未指定标签（请设置 RELEASE_TAG 或 GITHUB_REF_NAME）" >&2
    exit 1
fi
MAX_PER_DIR="${RELEASE_NOTES_MAX_PER_DIR:-50}"

if ! git rev-parse -q --verify "refs/tags/${TAG}" >/dev/null; then
    echo "错误：标签 ${TAG} 不存在" >&2
    exit 1
fi

target=$(git rev-parse "${TAG}^{commit}")
# 上一个里程碑：在可合并进当前提交的其它标签中，按提交日期取最新的一个
prev_tag=$(git tag --merged "$target" --sort=-creatordate | grep -vxF "$TAG" | head -1 || true)

echo "## 里程碑 ${TAG}"
echo

if [[ -z "${prev_tag}" ]]; then
    # 首个里程碑：汇总仓库全部内容
    total=$(git ls-tree -r --name-only "$TAG" | wc -l | tr -d ' ')
    echo "这是仓库的首个里程碑，共包含 **${total}** 个文件："
    echo
    git ls-tree -r --name-only "$TAG" \
        | awk -F/ '{ if (NF == 1) print "(根目录)"; else print $1 }' \
        | sort | uniq -c | sort -k1,1nr \
        | awk '{ name = $0; sub(/^ *[0-9]+ /, "", name); printf "- %s：%s 个文件\n", name, $1 }'
    exit 0
fi

tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT

# 列出相对上一里程碑的文件变更：目录 \t 动作 \t 路径
git diff --name-status --find-renames "${prev_tag}" "${TAG}" \
    | awk -F'\t' -v OFS='\t' '
        {
            code = substr($1, 1, 1)
            if (code == "A")      label = "1新增"
            else if (code == "M") label = "2修改"
            else if (code == "D") label = "3删除"
            else if (code == "R") label = "4重命名"
            else if (code == "C") label = "5复制"
            else                  label = "9变更"

            path = (code == "R" || code == "C") ? ($2 " → " $3) : $2

            n = split($2, seg, "/")
            dir = (n > 1) ? seg[1] : "(根目录)"
            print dir, label, path
        }
    ' | sort -t$'\t' -k1,1 -k2,2 -k3,3 > "$tmp"

total=$(wc -l < "$tmp" | tr -d ' ')
summary=$(awk -F'\t' '{ c[substr($2, 1, 1)]++ } END {
    printf "新增 %d / 修改 %d / 删除 %d / 重命名 %d / 复制 %d / 其他 %d",
        c["1"]+0, c["2"]+0, c["3"]+0, c["4"]+0, c["5"]+0, c["9"]+0
}' "$tmp")

echo "相对上一里程碑 \`${prev_tag}\` 的变更，共 **${total}** 个文件（${summary}）。"
echo

# 按目录分组，目录按变更数量降序排列
awk -F'\t' '{ c[$1]++ } END { for (d in c) print c[d], d }' "$tmp" \
    | sort -k1,1nr -k2,2 \
    | while read -r dir_count dir; do
        echo "### ${dir}（${dir_count} 项）"
        echo
        awk -F'\t' -v d="$dir" -v max="$MAX_PER_DIR" '
            $1 == d {
                shown++
                if (shown <= max) printf "- [%s] %s\n", substr($2, 2), $3
            }
            END {
                if (shown > max) printf "- 其余 %d 项已省略\n", shown - max
            }
        ' "$tmp"
        echo
    done
