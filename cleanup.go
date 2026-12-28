package main

import (
	"bufio"
	"context"
	"fmt"
	"golang.org/x/term"
	"io"
	"os"
	"strings"
)

func confirmDeletion(ctx context.Context, in io.Reader, out io.Writer, count int) bool {
	fmt.Fprintf(out, "Delete %d source file(s)? [y/N] ", count)
	answer := make(chan bool, 1)
	go func() {
		line, err := bufio.NewReader(in).ReadString('\n')
		value := strings.TrimSpace(line)
		answer <- err == nil && (strings.EqualFold(value, "yes") || strings.EqualFold(value, "y"))
	}()
	select {
	case <-ctx.Done():
		return false
	case yes := <-answer:
		return yes
	}
}

func (r request) cleanup(log io.Writer) (deleted, failed int) {
	records := *r.record
	if len(records) == 0 || r.interruption() != nil {
		return
	}
	if !r.yes {
		in := r.ops.input
		if in == nil {
			if !term.IsTerminal(int(os.Stdin.Fd())) {
				return
			}
			in = os.Stdin
		}
		if !confirmDeletion(*r.interrupt, in, log, len(records)) {
			return
		}
	}
	remove := r.ops.remove
	if remove == nil {
		remove = os.Remove
	}
	for _, pair := range records {
		if r.interruption() != nil {
			break
		}
		err := pair.output.check()
		if err == nil {
			err = pair.source.check()
		}
		if r.interruption() != nil {
			break
		}
		if err == nil {
			err = remove(pair.source.path)
		}
		if err != nil {
			failed++
			fmt.Fprintf(log, "%s: cannot delete source: %v\n", pair.source.path, err)
		} else {
			deleted++
		}
	}
	return
}
