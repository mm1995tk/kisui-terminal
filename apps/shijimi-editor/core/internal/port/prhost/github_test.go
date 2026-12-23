package prhost

import (
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/prdata"
)

// A pull request whose base branch or head commit git would misread is not
// used.
func TestUsablePR(t *testing.T) {
	oid := strings.Repeat("a", 40)
	for _, base := range []string{"main", "release/1.2", "feature/x-y_z", "v1.0"} {
		info := prdata.Info{
			BaseRefName: base,
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		}
		if !usablePR(&info) {
			t.Errorf("a pull request onto %q is refused", base)
		}
	}
	for _, bad := range []*prdata.Info{
		{
			BaseRefName: "--upload-pack=x",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "+refs/heads/main:refs/heads/keep",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main:keep",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main^",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main~1",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main@{1}",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "a..b",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "ma*n",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "ma?n",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "ma[n",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "ma\\n",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "ma n",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "ma\nn",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "/main",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main/",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "a//b",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: ".main",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "a/.b",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main.lock",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main.",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "@",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main",
			HeadRefOid:  "--output=x",
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main",
			HeadRefOid:  strings.Repeat("g", 40),
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
	} {
		if usablePR(bad) {
			t.Errorf("%+v is used", *bad)
		}
	}
}
