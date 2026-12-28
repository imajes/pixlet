package cmd

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tronbyt/pixlet/runtime"
)

func TestVersionNotices(t *testing.T) {
	cmd := NewVersionCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{})
	require.NoError(t, cmd.Execute())
	require.Equal(t, "Pixlet version: "+runtime.Version+"\n", out.String())
	out.Reset()
	cmd.SetArgs([]string{"--fido-notices"})
	require.NoError(t, cmd.Execute())
	for _, s := range []string{"Copyright 2026 imajes", "SIL OPEN FONT LICENSE Version 1.1", "MIT License", "Copyright (c) 2026 imajes", "THE SOFTWARE IS PROVIDED"} {
		require.Contains(t, out.String(), s)
	}
}
