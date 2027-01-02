package dict

// This file has the strings about the search in a file and in the whole folder.

import "fmt"

func (d Dict) FindCount(at, n int) string { return d.pick(same(fmt.Sprintf("%d / %d", at, n))) }

func (d Dict) FindNone() string {
	return d.pick({
		ja: "一致なし",
		en: "No results",
	})
}

func (d Dict) SearchBusy() string {
	return d.pick({
		ja: "検索中です。結果が出てから実行してください",
		en: "Searching. Run this after the results appear",
	})
}

func (d Dict) SearchExclude() string { return d.pick(same("Exclude")) }

func (d Dict) SearchExcludePlaceholder() string {
	return d.pick({
		ja: "除外するファイル（例: vendor/**）",
		en: "Files to exclude (e.g. vendor/**)",
	})
}

func (d Dict) SearchInclude() string { return d.pick(same("Include")) }

func (d Dict) SearchIncludePlaceholder() string {
	return d.pick({
		ja: "含めるファイル（例: *.go）",
		en: "Files to include (e.g. *.go)",
	})
}

func (d Dict) SearchMore() string {
	return d.pick({
		ja: " 以上",
		en: " or more",
	})
}

func (d Dict) SearchNeedQuery() string {
	return d.pick({
		ja: " 検索する文字列を入力してください",
		en: " Enter text to search for",
	})
}

func (d Dict) SearchNoLines() string {
	return d.pick({
		ja: "  一致する行はありません",
		en: "  No matching lines",
	})
}

func (d Dict) SearchNothingToReplace() string {
	return d.pick({
		ja: "置換する行がありません",
		en: "No lines to replace",
	})
}

func (d Dict) SearchOpenFail(paths string) string {
	return d.pick({
		ja: fmt.Sprintf("開けなかったファイル: %s", paths),
		en: fmt.Sprintf("Files that could not be opened: %s", paths),
	})
}

func (d Dict) SearchReplace() string { return d.pick(same("Replace")) }

func (d Dict) SearchReplaced(lines, files int) string {
	return d.pick({
		ja: fmt.Sprintf("%d 行 (%d ファイル) を置換しました。保存するまでディスクは変わりません（u で元に戻せます）", lines, files),
		en: fmt.Sprintf("Replaced %d lines (%d files). The disk does not change until you save (u to undo)", lines, files),
	})
}

func (d Dict) SearchReplaceTargets(lines, skipped int) string {
	return d.pick({
		ja: fmt.Sprintf(" ・ 置換対象 %d 件（%d 件を除外）", lines, skipped),
		en: fmt.Sprintf(" · %d to replace (%d excluded)", lines, skipped),
	})
}

func (d Dict) SearchSearching() string {
	return d.pick({
		ja: " 検索中…",
		en: " Searching…",
	})
}

func (d Dict) SearchSignCase() string     { return d.pick(same("[Aa]")) }
func (d Dict) SearchSignPreserve() string { return d.pick(same("[AB]")) }
func (d Dict) SearchSignRegex() string    { return d.pick(same("[.*]")) }
func (d Dict) SearchSignWord() string     { return d.pick(same("[ab]")) }

func (d Dict) SearchSkipped(result fmt.Stringer, files int) string {
	return d.pick({
		ja: fmt.Sprintf("%s。検索後に内容が変わった %d 行はスキップしました", result, files),
		en: fmt.Sprintf("%s. Skipped %d lines that changed after the search", result, files),
	})
}

func (d Dict) SearchSummary(files, hits int, more fmt.Stringer) string {
	return d.pick({
		ja: fmt.Sprintf(" %d ファイル / %d 件%s", files, hits, more),
		en: fmt.Sprintf(" %d files / %d matches%s", files, hits, more),
	})
}

func (d Dict) SearchTitle() string { return d.pick(same(" Search in files ")) }

func (d Dict) SearchTooMany(n int) string {
	return d.pick({
		ja: fmt.Sprintf("一致が %d 件を超えているため全置換できません。条件を絞ってください", n),
		en: fmt.Sprintf("More than %d matches, so Replace All is unavailable. Narrow the search", n),
	})
}
