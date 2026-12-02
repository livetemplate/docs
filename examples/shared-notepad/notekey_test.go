package notepad

import (
	"context"
	"testing"

	"github.com/livetemplate/livetemplate"
)

// Two anonymous browsers must not share notes, and a signed-in user keeps
// one set of notes across browsers.
func TestNoteKey(t *testing.T) {
	ctxFor := func(user, group string) *livetemplate.Context {
		return livetemplate.NewContext(context.Background(), "", nil).WithUserID(user).WithGroupID(group)
	}
	if a, b := noteKey(ctxFor("", "browser-a")), noteKey(ctxFor("", "browser-b")); a == b {
		t.Errorf("two anonymous browsers share the key %q", a)
	}
	if a, b := noteKey(ctxFor("ada", "g1")), noteKey(ctxFor("ada", "g2")); a != b {
		t.Errorf("one user got two keys: %q and %q", a, b)
	}
	if a, b := noteKey(ctxFor("x", "")), noteKey(ctxFor("", "x")); a == b {
		t.Errorf("a user named like a group ID shares its key %q", a)
	}
}
