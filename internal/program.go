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
	// ranksFileLines holds the lines of each ranks file this test wrote, by path, so a failure can show them.
	ranksFileLines map[string][]string
}

func newTokenizerProgram(harness *test_case_harness.TestCaseHarness) *tokenizerProgram {
	return &tokenizerProgram{harness: harness, fileNames: map[string]bool{}, ranksFileLines: map[string][]string{}}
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

// writeRanksFile writes a vocabulary as a ranks file with a random name, a new one for each file, and logs its
// tokens of more than one byte. Its lines are in a random order, as nothing in the format says they're sorted,
// so a program that takes a line's position as its rank fails.
func (p *tokenizerProgram) writeRanksFile(v *Vocabulary) (string, error) {
	name := random.RandomWord() + ".tiktoken"
	for p.fileNames[name] {
		name = random.RandomWord() + "-" + randomDigits(2) + ".tiktoken"
	}
	p.fileNames[name] = true
	lines := random.ShuffleArray(v.TiktokenLines())
	filePath, err := p.writeFile(name, []byte(strings.Join(lines, "\n")+"\n"))
	if err != nil {
		return "", err
	}
	p.ranksFileLines[filePath] = lines
	p.harness.Logger.Infof("Wrote %s with %d tokens, in a random order. Its tokens of more than one byte:", filePath, v.Size())
	for _, rank := range v.Ranks() {
		if token, _ := v.Token(rank); len(token) > 1 {
			p.harness.Logger.Infof("  %d %q", rank, token)
		}
	}
	return filePath, nil
}

// logRanksFile logs every line of a ranks file this test wrote, in order, so a learner can rebuild the file
// exactly after the test removes it.
func (p *tokenizerProgram) logRanksFile(filePath string) {
	lines, ok := p.ranksFileLines[filePath]
	if !ok {
		return
	}
	p.harness.Logger.Infof("To rebuild %s, save these %d lines to it, in this order:", path.Base(filePath), len(lines))
	for _, line := range lines {
		p.harness.Logger.Plainf("%s", line)
	}
}

// writeCl100kBaseFile writes the real cl100k_base.tiktoken.
func (p *tokenizerProgram) writeCl100kBaseFile() (string, error) {
	filePath, err := p.writeFile("cl100k_base.tiktoken", cl100kBaseFile())
	if err != nil {
		return "", err
	}
	p.harness.Logger.Infof("Wrote cl100k_base.tiktoken, GPT-4's ranks file from https://openaipublic.blob.core.windows.net/encodings/cl100k_base.tiktoken, to %s", filePath)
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
