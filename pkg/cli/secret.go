package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

func jsonLine(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func terminalSecret() func(context.Context, string) (string, error) {
	fd := os.Stdin.Fd()
	if !isTerminal(fd) {
		return nil
	}
	return func(ctx context.Context, prompt string) (string, error) {
		restore, err := hideInput(fd)
		if err != nil {
			return "", fmt.Errorf("the terminal cannot hide the input: %w", err)
		}
		defer func() {
			restore()
			fmt.Fprintln(os.Stderr)
		}()
		fmt.Fprint(os.Stderr, prompt)
		type answer struct {
			text string
			err  error
		}
		got := make(chan answer, 1)
		go func() {
			var b strings.Builder
			one := make([]byte, 1)
			for {
				n, err := os.Stdin.Read(one)
				if n == 1 {
					if one[0] == '\n' {
						got <- answer{strings.TrimRight(b.String(), "\r"), nil}
						return
					}
					b.WriteByte(one[0])
				}
				if err != nil {
					got <- answer{b.String(), err}
					return
				}
			}
		}()
		select {
		case <-ctx.Done():
			return "", errInterrupted
		case a := <-got:
			return a.text, a.err
		}
	}
}
