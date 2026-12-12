package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// promptLine asks a question on stderr and returns the line typed in reply,
// without its line ending.
func promptLine(cmd *cobra.Command, question string) (string, error) {
	fmt.Fprintf(cmd.ErrOrStderr(), "%s: ", question)
	line, err := readLine(cmd.InOrStdin())
	if err != nil {
		return "", fmt.Errorf("reading the answer to %q: %w", question, err)
	}
	return line, nil
}

// readLine reads up to the next line ending, one byte at a time so that
// nothing beyond the line is consumed: the next prompt reads from the same
// input. Input that ends before any character was read is an error.
func readLine(r io.Reader) (string, error) {
	var line strings.Builder
	buf := make([]byte, 1)
	for {
		n, err := r.Read(buf)
		if n == 1 {
			if buf[0] == '\n' {
				break
			}
			line.WriteByte(buf[0])
		}
		if errors.Is(err, io.EOF) && line.Len() > 0 {
			break
		}
		if err != nil {
			return "", err
		}
	}
	return strings.TrimRight(line.String(), "\r"), nil
}

// promptDefault is promptLine with a value used when the answer is empty.
func promptDefault(cmd *cobra.Command, question, defaultValue string) (string, error) {
	answer, err := promptLine(cmd, fmt.Sprintf("%s [default %s]", question, defaultValue))
	if err != nil {
		return "", err
	}
	if answer = strings.TrimSpace(answer); answer == "" {
		return defaultValue, nil
	}
	return answer, nil
}

// promptSecret asks for a value without echoing it when typed at a terminal.
func promptSecret(cmd *cobra.Command, question string) (string, error) {
	stdin, ok := cmd.InOrStdin().(*os.File)
	if !ok || !term.IsTerminal(int(stdin.Fd())) {
		return promptLine(cmd, question)
	}
	fmt.Fprintf(cmd.ErrOrStderr(), "%s: ", question)
	secret, err := term.ReadPassword(int(stdin.Fd()))
	fmt.Fprintln(cmd.ErrOrStderr())
	if err != nil {
		return "", err
	}
	return string(secret), nil
}
