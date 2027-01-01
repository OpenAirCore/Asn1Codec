package goruntime

import (
	"fmt"
	"log/slog"
	"testing"
)

type countingStringer struct{ calls *int }

func (s countingStringer) String() string { *s.calls++; return "formatted" }

func TestDisabledLogDoesNotFormat(t *testing.T) {
	t.Cleanup(func() { SetLogLevel(slog.LevelWarn) })
	SetLogLevel(slog.LevelWarn)
	calls := 0
	value := countingStringer{&calls}
	Log.Debugf("%s", value)
	if calls != 0 {
		t.Fatal("disabled debug log formatted its arguments")
	}
	_ = fmt.Sprint(value)
	if calls != 1 {
		t.Fatal("test stringer not exercised")
	}
}
