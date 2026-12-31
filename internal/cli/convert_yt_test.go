package cli_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NitinRamesh25/edl/internal/cli"
	"github.com/NitinRamesh25/edl/internal/edl"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockClipboard struct {
	copied string
	err    error
}

func (m *mockClipboard) WriteAll(text string) error {
	if m.err != nil {
		return m.err
	}
	m.copied = text
	return nil
}

func writeSampleEDL(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fight_scenes.edl")
	content := strings.Join([]string{
		"TITLE: fight_scenes",
		"FCM: NON-DROP FRAME",
		"001  001      V     C        00:00:00:00 00:00:00:01 00:00:00:00 00:00:00:01",
		" |C:ResolveColorBlue |M:Boss Fight: Vita et Mors |D:1",
		"002  001      V     C        00:05:04:00 00:05:04:01 00:05:04:00 00:05:04:01",
		" |C:ResolveColorBlue |M:Werewolf |D:1",
		"003  001      V     C        00:06:34:00 00:06:34:01 00:06:34:00 00:06:34:01",
		" |C:ResolveColorBlue |M:First Gang Muscle |D:1",
	}, "\n")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func TestConvertYT_StdoutStderrAndCopy(t *testing.T) {
	edlPath := writeSampleEDL(t)
	clip := &mockClipboard{}

	var stdout, stderr bytes.Buffer
	cmd := cli.NewRootCmd(cli.AppDeps{
		Stdin:     strings.NewReader(""),
		Stdout:    &stdout,
		Stderr:    &stderr,
		Clipboard: clip,
	})
	cmd.SetArgs([]string{"convert", "yt", "--file", edlPath, "--copy"})
	require.NoError(t, cmd.Execute())

	wantLines := "0:00 Boss Fight: Vita et Mors\n5:04 Werewolf\n6:34 First Gang Muscle"
	assert.Equal(t, wantLines, strings.TrimSpace(stdout.String()))
	assert.Equal(t, wantLines, clip.copied)
	assert.Contains(t, stderr.String(), "Copied 3 YouTube timestamps to clipboard")
}

func TestConvertYT_ClipboardFailureStillOutputsStdout(t *testing.T) {
	edlPath := writeSampleEDL(t)
	clip := &mockClipboard{err: errors.New("no display")}

	var stdout, stderr bytes.Buffer
	cmd := cli.NewRootCmd(cli.AppDeps{
		Stdin:     strings.NewReader(""),
		Stdout:    &stdout,
		Stderr:    &stderr,
		Clipboard: clip,
	})
	cmd.SetArgs([]string{"convert", "yt", "--file", edlPath, "--copy"})
	require.Error(t, cmd.Execute())

	assert.Contains(t, stdout.String(), "0:00 Boss Fight: Vita et Mors")
	assert.Contains(t, stderr.String(), "failed to copy to clipboard")
}

func TestConvertYT_PickToggleAndRename(t *testing.T) {
	edlPath := writeSampleEDL(t)

	var stdout, stderr bytes.Buffer
	cmd := cli.NewRootCmd(cli.AppDeps{
		Stdin:  strings.NewReader(""),
		Stdout: &stdout,
		Stderr: &stderr,
		Picker: func(chapters []edl.Chapter) ([]edl.Chapter, bool, error) {
			chapters[1].Enabled = false
			chapters[2].Title = "Gang Ambush"
			return chapters, true, nil
		},
	})
	cmd.SetArgs([]string{"convert", "yt", "--file", edlPath, "--pick"})
	require.NoError(t, cmd.Execute())

	wantLines := "0:00 Boss Fight: Vita et Mors\n6:34 Gang Ambush"
	assert.Equal(t, wantLines, strings.TrimSpace(stdout.String()))
}

func TestConvertYT_MissingFileFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	cmd := cli.NewRootCmd(cli.AppDeps{
		Stdin:  strings.NewReader(""),
		Stdout: &stdout,
		Stderr: &stderr,
	})
	cmd.SetArgs([]string{"convert", "yt"})
	require.Error(t, cmd.Execute())
	assert.Contains(t, stderr.String(), "--file is required")
}
