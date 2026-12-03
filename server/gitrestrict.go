package server

// shj がフォルダを制限モードで開いているとき（ユーザーが信頼していない。shijimi-editor#693）に、kisui が
// そのワークスペースで動かす git の制限（#581）。shj の core/trust.go と同じ指定にする。
// kisui が動かす git は読むだけ（status・rev-parse・rev-list）なので、断る git は無い。

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

// repoFilterKey は、リポジトリの config のうち、コマンドを動かす filter の項目。
var repoFilterKey = regexp.MustCompile(`^filter\.(.+)\.(clean|smudge|process)$`)

// repoFilters は、リポジトリ自身の config（local と worktree。読み込むファイルも含む）で、コマンドを指す
// filter の名前。config は git config で読む（コマンドは動かない）。
func repoFilters(root string) []string {
	out, err := gitRawRun(root, nil, "config", "--list", "--show-scope", "--includes", "-z")
	if err != nil {
		return nil
	}
	var names []string
	// scope NUL key NEWLINE value NUL の繰り返し
	f := strings.Split(string(out), "\x00")
	for i := 0; i+1 < len(f); i += 2 {
		if f[i] != "local" && f[i] != "worktree" {
			continue
		}
		key, _, _ := strings.Cut(f[i+1], "\n")
		m := repoFilterKey.FindStringSubmatch(strings.ToLower(key))
		if m == nil {
			continue
		}
		// 名前は大文字と小文字を区別する（filter.<name>.* の小節）
		name := key[len("filter.") : len(key)-len(m[2])-1]
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

// restrictedGitEnv は、制限モードのフォルダ root で動かす git の環境。git を動かすたびに、そのときの config から作る
// （開いたあとに足された filter も切る）。
func restrictedGitEnv(root string) []string {
	var kv [][2]string
	for _, f := range repoFilters(root) {
		for _, k := range []string{"clean", "smudge", "process"} {
			kv = append(kv, [2]string{"filter." + f + "." + k, ""})
		}
		kv = append(kv, [2]string{"filter." + f + ".required", "false"})
	}
	// リモートとやりとりしない：足りないオブジェクトを取りにいく git は、status でも動く（プロトコルは 1 つずつ
	// 指定する。プロトコルごとの指定が protocol.allow より優先されるため）
	kv = append(kv, [2]string{"protocol.allow", "never"})
	for _, p := range []string{"file", "ssh", "git", "http", "https", "ext"} {
		kv = append(kv, [2]string{"protocol." + p + ".allow", "never"})
	}
	kv = append(kv,
		// サブモジュールは自分の config を持つ。中をのぞかない
		[2]string{"diff.ignoreSubmodules", "all"}, [2]string{"status.submoduleSummary", "false"})
	env := []string{"GIT_NO_LAZY_FETCH=1", fmt.Sprintf("GIT_CONFIG_COUNT=%d", len(kv))}
	for i, p := range kv {
		env = append(env, fmt.Sprintf("GIT_CONFIG_KEY_%d=%s", i, p[0]), fmt.Sprintf("GIT_CONFIG_VALUE_%d=%s", i, p[1]))
	}
	return append(os.Environ(), env...)
}
