package dict

// This file has the strings about the Markdown preview.

import "fmt"

func (d Dict) PreviewNeedMd() string {
	return d.pick({
		ja: "Markdown ファイル（.md）を開いてください",
		en: "Open a Markdown file (.md)",
	})
}

func (d Dict) PreviewNoMermaid() string {
	return d.pick({
		ja: "mermaid-command が未設定のため図を描画できません",
		en: "Cannot render the diagram because mermaid-command is not set",
	})
}

func (d Dict) PreviewRendering() string {
	return d.pick({
		ja: "⏳ mermaid を描画中…",
		en: "⏳ Rendering mermaid…",
	})
}

func (d Dict) PreviewDetailsOpen() string  { return d.pick(same("click: open")) }
func (d Dict) PreviewDetailsClose() string { return d.pick(same("click: close")) }

func (d Dict) PreviewDetailsName() string {
	return d.pick({
		ja: "詳細",
		en: "Details",
	})
}

func (d Dict) PreviewSelCopied(chars int) string {
	return d.pick({
		ja: fmt.Sprintf("プレビューから %d 文字をコピーしました", chars),
		en: fmt.Sprintf("Copied %d characters from the preview", chars),
	})
}

func (d Dict) PreviewLoadingImage() string {
	return d.pick({
		ja: "⏳ 画像を読み込み中…",
		en: "⏳ Loading the image…",
	})
}
