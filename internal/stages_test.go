package internal

import (
	"os"
	"regexp"
	"testing"

	tester_utils_testing "github.com/codecrafters-io/tester-utils/testing"
)

func TestStages(t *testing.T) {
	os.Setenv("CODECRAFTERS_RANDOM_SEED", "1234567890")

	testCases := map[string]tester_utils_testing.TesterOutputTestCase{}
	// pass_all runs the real tiktoken behind the challenge's commands.
	for _, slug := range []string{"ym1", "xq7", "iq1", "jg9", "bu7", "km9", "fu9"} {
		testCases[slug+"_pass"] = tester_utils_testing.TesterOutputTestCase{
			UntilStageSlug:      slug,
			CodePath:            "./test_helpers/pass_all",
			ExpectedExitCode:    0,
			StdoutFixturePath:   "./test_helpers/fixtures/" + slug + "/pass",
			NormalizeOutputFunc: normalizeTesterOutput,
		}
	}
	// Programs with a mistake each, to show how the tester reports it.
	for name, stage := range map[string]string{
		"comma_separated":         "ym1",
		"strict_utf8_decode":      "xq7",
		"one_replacement_per_run": "xq7",
		"byte_value_ids":          "iq1",
		"merge_left_to_right":     "jg9",
		"no_split":                "bu7",
		"gpt2_pattern":            "km9",
		"special_as_text":         "fu9",
		"endofprompt_wrong_id":    "fu9",
	} {
		testCases[name] = tester_utils_testing.TesterOutputTestCase{
			StageSlugs:          []string{stage},
			CodePath:            "./test_helpers/stages/" + name,
			ExpectedExitCode:    1,
			StdoutFixturePath:   "./test_helpers/fixtures/" + stage + "/" + name,
			NormalizeOutputFunc: normalizeTesterOutput,
		}
	}

	tester_utils_testing.TestTesterOutput(t, testerDefinition, testCases)
}

var tempDirPattern = regexp.MustCompile(`[^\s']*tokenizer-\d+`)

// The files a test writes go in a temporary folder whose name changes on every run.
func normalizeTesterOutput(testerOutput []byte) []byte {
	return tempDirPattern.ReplaceAll(testerOutput, []byte("/tmp/tokenizer-<random>"))
}
