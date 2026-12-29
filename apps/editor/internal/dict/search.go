package dict

// search is the strings about the search in a file and in the whole folder.
var search = table{
	"find.count": same("%d / %d"),
	"find.none": {
		ja: "一致なし",
		en: "No results",
	},
	"search.busy": {
		ja: "検索中です。結果が出てから実行してください",
		en: "Searching. Run this after the results appear",
	},
	"search.exclude": same("Exclude"),
	"search.excludeph": {
		ja: "除外するファイル（例: vendor/**）",
		en: "Files to exclude (e.g. vendor/**)",
	},
	"search.include": same("Include"),
	"search.includeph": {
		ja: "含めるファイル（例: *.go）",
		en: "Files to include (e.g. *.go)",
	},
	"search.more": {
		ja: " 以上",
		en: " or more",
	},
	"search.needquery": {
		ja: " 検索する文字列を入力してください",
		en: " Enter text to search for",
	},
	"search.nolines": {
		ja: "  一致する行はありません",
		en: "  No matching lines",
	},
	"search.nothingtoreplace": {
		ja: "置換する行がありません",
		en: "No lines to replace",
	},
	"search.openfail": {
		ja: "開けなかったファイル: %s",
		en: "Files that could not be opened: %s",
	},
	"search.replace": same("Replace"),
	"search.replaced": {
		ja: "%d 行 (%d ファイル) を置換しました。保存するまでディスクは変わりません（u で元に戻せます）",
		en: "Replaced %d lines (%d files). The disk does not change until you save (u to undo)",
	},
	"search.replacetargets": {
		ja: " ・ 置換対象 %d 件（%d 件を除外）",
		en: " · %d to replace (%d excluded)",
	},
	"search.searching": {
		ja: " 検索中…",
		en: " Searching…",
	},
	"search.sign.case":     same("[Aa]"),
	"search.sign.preserve": same("[AB]"),
	"search.sign.regex":    same("[.*]"),
	"search.sign.word":     same("[ab]"),
	"search.skipped": {
		ja: "%s。検索後に内容が変わった %d 行はスキップしました",
		en: "%s. Skipped %d lines that changed after the search",
	},
	"search.summary": {
		ja: " %d ファイル / %d 件%s",
		en: " %d files / %d matches%s",
	},
	"search.title": same(" Search in files "),
	"search.toomany": {
		ja: "一致が %d 件を超えているため全置換できません。条件を絞ってください",
		en: "More than %d matches, so Replace All is unavailable. Narrow the search",
	},
}
