package core

import (
	"strings"
	"testing"
)

// A pull request whose base branch or head commit git would misread is not
// used.
func TestUsablePR(t *testing.T) {
	oid := strings.Repeat("a", 40)
	for _, base := range []string{"main", "release/1.2", "feature/x-y_z", "v1.0"} {
		if !usablePR(&PrInfo{BaseRefName: base, HeadRefOid: oid}) {
			t.Errorf("a pull request onto %q is refused", base)
		}
	}
	for _, bad := range []*PrInfo{
		{BaseRefName: "--upload-pack=x", HeadRefOid: oid},
		{BaseRefName: "", HeadRefOid: oid},
		{BaseRefName: "+refs/heads/main:refs/heads/keep", HeadRefOid: oid},
		{BaseRefName: "main:keep", HeadRefOid: oid},
		{BaseRefName: "main^", HeadRefOid: oid},
		{BaseRefName: "main~1", HeadRefOid: oid},
		{BaseRefName: "main@{1}", HeadRefOid: oid},
		{BaseRefName: "a..b", HeadRefOid: oid},
		{BaseRefName: "ma*n", HeadRefOid: oid},
		{BaseRefName: "ma?n", HeadRefOid: oid},
		{BaseRefName: "ma[n", HeadRefOid: oid},
		{BaseRefName: "ma\\n", HeadRefOid: oid},
		{BaseRefName: "ma n", HeadRefOid: oid},
		{BaseRefName: "ma\nn", HeadRefOid: oid},
		{BaseRefName: "/main", HeadRefOid: oid},
		{BaseRefName: "main/", HeadRefOid: oid},
		{BaseRefName: "a//b", HeadRefOid: oid},
		{BaseRefName: ".main", HeadRefOid: oid},
		{BaseRefName: "a/.b", HeadRefOid: oid},
		{BaseRefName: "main.lock", HeadRefOid: oid},
		{BaseRefName: "main.", HeadRefOid: oid},
		{BaseRefName: "@", HeadRefOid: oid},
		{BaseRefName: "main", HeadRefOid: "--output=x"},
		{BaseRefName: "main", HeadRefOid: strings.Repeat("g", 40)},
	} {
		if usablePR(bad) {
			t.Errorf("%+v is used", *bad)
		}
	}
}
