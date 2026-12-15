package cli_test

import (
	"aws-cli-guard/internal/cli"
	"aws-cli-guard/internal/complete"
	"reflect"
	"testing"
)

func TestCompletionCommandNamesMatchDispatch(t *testing.T) {
	t.Parallel()

	dispatch := cli.DispatchCommandNames()
	topLevel := complete.TopLevelCommandNames()

	if !reflect.DeepEqual(dispatch, topLevel) {
		t.Fatalf("dispatch %v top-level %v", dispatch, topLevel)
	}
}
