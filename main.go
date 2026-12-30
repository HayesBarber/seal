package main

import (
	"context"
	"errors"
	"fmt"
	"golang.org/x/term"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type request struct {
	jobs                                  int
	ops                                   *operations
	interrupt                             *context.Context
	out                                   io.Writer
	operation, path                       string
	recursive, obfuscate, noProgress, yes bool
	record                                *[]result
}

const defaultJobs = 4

var reported = errors.New("operation failed")

func execute(args []string, prompt promptFunc, out, diagnostics io.Writer) int {
	return (operations{}).execute(context.Background(), args, prompt, out, diagnostics)
}

func (ops operations) execute(ctx context.Context, args []string, prompt promptFunc, out, diagnostics io.Writer) int {
	var stop context.CancelFunc
	defer func() {
		if stop != nil {
			stop()
		}
	}()
	readPassword := prompt
	prompt = func(encrypt bool) ([]byte, error) {
		password, err := readPassword(encrypt)
		if err == nil {
			ctx, stop = signal.NotifyContext(ctx, os.Interrupt)
		}
		return password, err
	}
	root := newRoot(func(r request) error {
		var records []result
		r.record = &records
		r.ops = &ops
		r.interrupt = &ctx
		info, statErr := os.Lstat(r.path)
		if statErr == nil && info.IsDir() {
			if !r.recursive {
				return fmt.Errorf("%s: directory requires -r or --recursive\nUsage: seal %s -r <path>", r.path, r.operation)
			}
			return walk(r, prompt, diagnostics)
		}
		r.out = out
		prompt, wipe := oncePrompt(prompt)
		defer wipe()
		skip, err := process(r, prompt)

		changed, skipped, failed := 1, 0, 0
		if errors.Is(err, context.Canceled) {
			changed = 0
		} else if err != nil {
			fmt.Fprintf(diagnostics, "%s: %v\n", r.path, err)
			changed, failed = 0, 1
		} else if skip != "" {
			fmt.Fprintf(diagnostics, "%s: %s\n", r.path, skip)
			changed, skipped = 0, 1
		}
		deleted, issues := r.cleanup(diagnostics)
		failed += issues
		if r.interruption() != nil {
			fmt.Fprint(diagnostics, "Interrupted. ")
		}
		fmt.Fprintf(diagnostics, "%d %sed, %d skipped, %d failed, %d deleted\n", changed, r.operation, skipped, failed, deleted)
		if failed > 0 {
			return reported
		}
		return nil
	})
	root.SetArgs(args)
	root.SetOut(out)
	root.SetErr(diagnostics)
	root.SilenceErrors = true
	err := root.Execute()
	if ctx.Err() != nil {
		if errors.Is(err, context.Canceled) {
			fmt.Fprintln(diagnostics, "Interrupted")
		}
		return 130
	}
	if err != nil {
		if err != reported {
			fmt.Fprintln(diagnostics, "Error:", err)
		}
		return 1
	}
	return 0
}

func main() {
	os.Exit(execute(os.Args[1:], terminalPrompt(os.Stdin, os.Stderr), os.Stdout, os.Stderr))
}

func newRoot(dispatch func(request) error) *cobra.Command {
	root := &cobra.Command{Use: "seal", Short: "Encrypt or decrypt files"}
	root.Long = "Encrypt or decrypt files."
	root.Example = "  seal encrypt notes.txt\n  seal decrypt notes.txt.seal"
	root.RunE = func(cmd *cobra.Command, args []string) error {
		cmd.Println("Usage: seal encrypt|decrypt [flags] <path>\nUse --help for instructions.")
		return nil
	}
	root.SilenceUsage = true
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return fmt.Errorf("%w\nUsage: seal encrypt|decrypt [flags] <path>", err)
	})
	root.CompletionOptions.DisableDefaultCmd = true
	for _, operation := range []string{"encrypt", "decrypt"} {
		r := request{operation: operation}
		var jobs string
		cmd := &cobra.Command{
			Use:   operation + " [--] <path>",
			Short: operation + " a file",
			Args: func(c *cobra.Command, args []string) error {
				if err := cobra.ExactArgs(1)(c, args); err != nil {
					return fmt.Errorf("%w\nUsage: %s", err, c.UseLine())
				}
				return nil
			},
			RunE: func(cmd *cobra.Command, args []string) error {
				if cmd.Flags().Changed("jobs") {
					n, err := strconv.ParseInt(jobs, 10, 0)
					if err != nil || n < 1 || strings.HasPrefix(jobs, "+") {
						return fmt.Errorf("--jobs requires a positive decimal integer\nUsage: %s", cmd.UseLine())
					}
					r.jobs = int(n)
				}
				r.path = args[0]
				return dispatch(r)
			},
		}
		cmd.Flags().BoolVarP(&r.yes, "yes", "y", false, "Delete successful sources after processing without confirmation")
		cmd.Flags().BoolVarP(&r.recursive, "recursive", "r", false, "Process all files, including hidden files and directories such as .git")
		cmd.Flags().StringVar(&jobs, "jobs", strconv.Itoa(defaultJobs), "Maximum concurrent transfers per tree. Allow about 256 MiB for scrypt per command plus file buffers per job. Use 1 for sequential processing.")
		cmd.Flags().BoolVar(&r.noProgress, "no-progress", false, "Hide the directory spinner")
		if operation == "encrypt" {
			cmd.Flags().BoolVarP(&r.obfuscate, "obfuscate", "o", false, "Hide the filename")
		} else {
			cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
				message := err.Error()
				if strings.HasPrefix(message, "unknown shorthand flag: \x27o\x27") || message == "unknown flag: --obfuscate" {
					return fmt.Errorf("%w. Decryption restores the original filename automatically.\nUsage: seal decrypt [-r] [--] <path>", err)
				}
				return fmt.Errorf("%w\nUsage: seal decrypt [-r] [--] <path>", err)
			})
		}
		cmd.Long = cmd.Short + " or a directory with -r. This includes hidden directories such as .git."
		cmd.Example = "  seal " + operation + " notes.txt\n  seal " + operation + " -- -notes.txt"
		root.AddCommand(cmd)
	}
	return root
}

func oncePrompt(prompt promptFunc) (promptFunc, func()) {
	var password []byte
	var err error
	var asked bool
	return func(encrypt bool) ([]byte, error) {
		if !asked {
			asked = true
			password, err = prompt(encrypt)
		}
		return password, err
	}, func() { clear(password) }
}

// Stop waits for the last frame to clear before any other terminal output.
func spinner(out io.Writer, disabled bool) func(bool) {
	file, ok := out.(*os.File)
	if disabled || !ok || !term.IsTerminal(int(file.Fd())) {
		return func(bool) {}
	}
	var stop, done chan struct{}
	return func(start bool) {
		if !start {
			close(stop)
			<-done
			return
		}
		stop, done = make(chan struct{}), make(chan struct{})
		go func() {
			defer close(done)
			ticker := time.NewTicker(100 * time.Millisecond)
			defer ticker.Stop()
			for i := 0; ; i++ {
				fmt.Fprintf(out, "\r%c", "|/-\\"[i%4])
				select {
				case <-stop:
					fmt.Fprint(out, "\r \r")
					return
				case <-ticker.C:
				}
			}
		}()
	}
}

var temporaryName = regexp.MustCompile(`^\.seal-tmp-[0-9a-f]{32}$`)

func walk(r request, prompt promptFunc, diagnostics io.Writer) error {
	spin := spinner(diagnostics, r.noProgress)
	var keys *commandKeys
	read := prompt
	prompt, wipe := oncePrompt(func(encrypt bool) ([]byte, error) {
		spin(false)
		password, err := read(encrypt)
		spin(true)
		return password, err
	})
	defer wipe()

	type outcome struct {
		path    string
		records []result
		err     error
	}
	results := make(chan outcome)
	active := 0
	limit := r.jobs
	if limit == 0 {
		limit = defaultJobs
	}
	var changed, skipped, failed int
	report := func(path, skip string, err error, records []result) {
		switch {
		case errors.Is(err, context.Canceled):
			return
		case err != nil:
			failed++
			spin(false)
			fmt.Fprintf(diagnostics, "%s: %v\n", path, err)
			spin(true)
		case skip != "":
			skipped++
			if skip == "multiple hard links" {
				spin(false)
				fmt.Fprintf(diagnostics, "%s: %s\n", path, skip)
				spin(true)
			}
		default:
			changed++
			*r.record = append(*r.record, records...)
		}
	}
	collect := func() {
		done := <-results
		active--
		report(done.path, "", done.err, done.records)
	}
	spin(true)
	err := filepath.WalkDir(r.path, func(path string, entry os.DirEntry, err error) error {
		if r.interruption() != nil {
			return filepath.SkipAll
		}
		if err != nil {
			report(path, "", err, nil)
			return nil
		}
		if entry.IsDir() || temporaryName.MatchString(entry.Name()) {
			return nil
		}
		if active == limit {
			collect()
		}
		if r.interruption() != nil {
			return filepath.SkipAll
		}
		file := r
		file.path = path
		input, skip, err := prepare(file)
		if input == nil {
			report(path, skip, err, nil)
			return nil
		}
		password, err := prompt(r.operation == "encrypt")
		if err != nil || r.interruption() != nil {
			input.file.Close()
			if err != nil {
				report(path, "", err, nil)
			}
			return filepath.SkipAll
		}
		if keys == nil {
			keys = newCommandKeys(password)
		}
		active++
		go func() {
			done := outcome{path: path}
			input.record = &done.records
			done.err = input.transfer(keys, file.renameFunc())
			input.file.Close()
			results <- done
		}()
		return nil
	})
	for active > 0 {
		collect()
	}
	spin(false)
	if err != nil {
		return err
	}
	deleted, issues := r.cleanup(diagnostics)
	failed += issues
	if r.interruption() != nil {
		fmt.Fprint(diagnostics, "Interrupted. ")
	}
	fmt.Fprintf(diagnostics, "%d %sed, %d skipped, %d failed, %d deleted\n", changed, r.operation, skipped, failed, deleted)
	if failed > 0 {
		return reported
	}
	return nil
}
