package agentlink

import "testing"

func TestIsMedia(t *testing.T) {
	for p, want := range map[string]bool{
		"a.mp4": true, "/x/A.MOV": true, "a.avif": true, "/x/A.PDF": true,
		"a.png": false, "a.txt": false, "a": false, "a.mp4.txt": false, "a.pdf.bak": false,
	} {
		if got := isMedia(p); got != want {
			t.Errorf("isMedia(%q) = %v, want %v", p, got, want)
		}
	}
}
