package install

import (
	"testing"
)

// SetExecutableForTest は、テスト t の間、Executable が f の返すものを返すようにする。
func SetExecutableForTest(t testing.TB, f func() (string, error)) {
	t.Helper()
	old := executable
	executable = f
	t.Cleanup(func() { executable = old })
}
