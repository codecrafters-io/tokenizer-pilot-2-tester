package internal

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/codecrafters-io/tester-utils/executable"
	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
)

// tokenizerProgram runs the learner's program once per command and logs each command before it runs.
type tokenizerProgram struct {
	harness   *test_case_harness.TestCaseHarness
	workDir   string
	fileNames map[string]bool
}

func newTokenizerProgram(harness *test_case_harness.TestCaseHarness) *tokenizerProgram {
	return &tokenizerProgram{harness: harness, fileNames: map[string]bool{}}
}

// run logs the command as a shell would take it, then runs it. Only a program that can't be started or doesn't
// exit in time is an error here: exit codes and output are for the caller to check.
func (p *tokenizerProgram) run(args ...string) (executable.ExecutableResult, error) {
	p.harness.Logger.Infof("$ ./%s %s", path.Base(p.harness.Executable.Path), shellJoin(args))
	result, err := p.harness.Executable.Run(args...)
	if err != nil {
		if strings.Contains(err.Error(), "timed out") {
			return result, fmt.Errorf("Your program didn't exit in time. It should print its output and exit")
		}
		return result, fmt.Errorf("Couldn't run your program: %v", err)
	}
	return result, nil
}

// writeFile writes a file into a folder of this test's own, removed when the test ends, and returns its path.
func (p *tokenizerProgram) writeFile(name string, contents []byte) (string, error) {
	if p.workDir == "" {
		dir, err := os.MkdirTemp("", "tokenizer-")
		if err != nil {
			return "", err
		}
		p.workDir = dir
		p.harness.RegisterTeardownFunc(func() { os.RemoveAll(dir) })
	}
	filePath := filepath.Join(p.workDir, name)
	if err := os.WriteFile(filePath, contents, 0o644); err != nil {
		return "", err
	}
	return filePath, nil
}

// writeRanksFile writes a vocabulary as a ranks file with a random name, a new one for each file, and logs
// what's in it.
func (p *tokenizerProgram) writeRanksFile(v *Vocabulary) (string, error) {
	name := random.RandomWord() + ".tiktoken"
	for p.fileNames[name] {
		name = random.RandomWord() + "-" + randomDigits(2) + ".tiktoken"
	}
	p.fileNames[name] = true
	filePath, err := p.writeFile(name, v.TiktokenFile())
	if err != nil {
		return "", err
	}
	p.harness.Logger.Infof("Wrote %s with %d tokens. Its tokens of more than one byte:", filePath, v.Size())
	for _, rank := range v.Ranks() {
		if token, _ := v.Token(rank); len(token) > 1 {
			p.harness.Logger.Infof("  %d %q", rank, token)
		}
	}
	return filePath, nil
}

// writeCl100kBaseFile writes the real cl100k_base.tiktoken.
func (p *tokenizerProgram) writeCl100kBaseFile() (string, error) {
	filePath, err := p.writeFile("cl100k_base.tiktoken", cl100kBaseFile())
	if err != nil {
		return "", err
	}
	p.harness.Logger.Infof("Wrote cl100k_base.tiktoken, GPT-4's ranks file, to %s", filePath)
	return filePath, nil
}

var plainArgument = regexp.MustCompile(`^[A-Za-z0-9_./:=,+@%-]+$`)

// shellJoin quotes arguments the way a learner would type them in a shell, so a logged command can be pasted
// and run as is.
func shellJoin(args []string) string {
	quoted := make([]string, len(args))
	for i, arg := range args {
		quoted[i] = shellQuote(arg)
	}
	return strings.Join(quoted, " ")
}

func shellQuote(arg string) string {
	if plainArgument.MatchString(arg) {
		return arg
	}
	if strings.ContainsAny(arg, "\n\r\t") {
		// Bash's $'...' quoting, so control characters show as escapes.
		var out strings.Builder
		out.WriteString("$'")
		for _, r := range arg {
			switch r {
			case '\n':
				out.WriteString(`\n`)
			case '\r':
				out.WriteString(`\r`)
			case '\t':
				out.WriteString(`\t`)
			case '\'', '\\':
				out.WriteRune('\\')
				out.WriteRune(r)
			default:
				out.WriteRune(r)
			}
		}
		out.WriteString("'")
		return out.String()
	}
	return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
}
