package goruntime

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
)

// SetLogger must accept any Logger implementation. Its atomic.Value used to
// hold concrete types, so swapping in anything other than the *slogAdapter
// installed at startup panicked with "store of inconsistently typed value into
// Value".
func TestSetLoggerAcceptsDifferentImplementation(t *testing.T) {
	// SetLogLevel stores the same concrete type as the startup logger, so this
	// restores the default whether or not the assertions below pass.
	t.Cleanup(func() { SetLogLevel(slog.LevelWarn) })

	require.NotPanics(t, func() { SetLogger(DiscardLogger()) })

	// The swap must actually take effect, not merely be tolerated. Log stays the
	// *atomicLogger wrapper; the implementation it forwards to is what changes.
	require.IsType(t, DiscardLogger(), Log.(*atomicLogger).get())
}
