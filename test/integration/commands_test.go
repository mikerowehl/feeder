/*
Copyright (c) Mike Rowehl <mikerowehl@gmail.com>
This software may be modified and distributed under the terms of the MIT license.
See LICENSE in the project root for full license information.
*/
package integration

import (
	"bytes"
	"testing"

	"github.com/mikerowehl/feeder/cmd"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func executeCommand(t *testing.T, args ...string) (string, string, error) {
	t.Helper()

	viper.Reset()
	rootCmd := cmd.NewRootCommand(true)

	stdoutBuf := new(bytes.Buffer)
	rootCmd.SetOut(stdoutBuf)
	stderrBuf := new(bytes.Buffer)
	rootCmd.SetErr(stderrBuf)
	rootCmd.SetArgs(args)

	err := rootCmd.Execute()
	return stdoutBuf.String(), stderrBuf.String(), err
}

// Just make sure the help for each registered command outputs a Usage section
func TestIntegration_Help(t *testing.T) {
	subcommands := cmd.NewRootCommand(true).Commands()
	require.NotEmpty(t, subcommands, "root command should have subcommands")

	for _, subcommand := range subcommands {
		name := subcommand.Name()
		t.Run(name, func(t *testing.T) {
			stdout, _, err := executeCommand(t, name, "--help")
			require.NoError(t, err)
			assert.NotEmpty(t, stdout)
			assert.Contains(t, stdout, "Usage:", "help should show usage")
		})
	}
}

// Make sure we can add a feed and that it fetches the feed title to use in
// the list command
func TestIntegration_Add(t *testing.T) {
	tmpDir := t.TempDir()
	server := startTestFeedServer(t)
	feedURL := getTestFeedURL(server, "basic.xml")
	testArgs := []string{"--db-dir", tmpDir, "--db-file", "test.db"}

	_, _, err := executeCommand(t, append(testArgs, "add", feedURL)...)
	require.NoError(t, err)

	stdout, _, err := executeCommand(t, append(testArgs, "list")...)
	require.NoError(t, err)
	assert.Contains(t, stdout, "Feeder Basic Integration Test")
}

// Add a feed by giving the URL to content that points to a feed using an
// alternative link header. The alternate link is relative, so this also tests
// the URL resolution in the feed discovery logic
func TestIntegration_AddDiscovery(t *testing.T) {
	tmpDir := t.TempDir()
	server := startTestFeedServer(t)
	contentURL := getTestFeedURL(server, "basic.html")
	testArgs := []string{"--db-dir", tmpDir, "--db-file", "test.db"}

	_, _, err := executeCommand(t, append(testArgs, "add", contentURL)...)
	require.NoError(t, err)

	stdout, _, err := executeCommand(t, append(testArgs, "list")...)
	require.NoError(t, err)
	assert.Contains(t, stdout, "Feeder Basic Integration Test")
}
