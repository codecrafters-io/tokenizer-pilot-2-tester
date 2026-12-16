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
		"comma_separated":               "ym1",
		"zero_padded":                   "ym1",
		"drop_control_bytes":            "ym1",
		"strict_utf8_decode":            "xq7",
		"one_replacement_per_run":       "xq7",
		"no_four_byte_decode":           "xq7",
		"drop_byte_255":                 "xq7",
		"strip_decoded":                 "xq7",
		"byte_value_ids":                "iq1",
		"row_position_ids":              "iq1",
		"strict_ranked_decode":          "iq1",
		"merge_left_to_right":           "jg9",
		"merge_characters":              "jg9",
		"no_split":                      "bu7",
		"ascii_digits_gpt2":             "bu7",
		"no_space_before_punctuation":   "bu7",
		"case_insensitive_contractions": "bu7",
		"gpt2_pattern":                  "km9",
		"ascii_digits_cl100k":           "km9",
		"case_sensitive_contractions":   "km9",
		"special_as_text":               "fu9",
		"endofprompt_wrong_id":          "fu9",
		"refuse_only_whole_words":       "fu9",
		"drop_text_after_last_special":  "fu9",
		"repeated_special_once":         "fu9",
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
