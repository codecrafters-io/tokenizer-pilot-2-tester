package internal

import (
	"github.com/codecrafters-io/tester-utils/tester_definition"
)

var testerDefinition = tester_definition.TesterDefinition{
	AntiCheatTestCases: []tester_definition.TestCase{},
	ExecutableFileName: "your_program.sh",
	TestCases: []tester_definition.TestCase{
		{Slug: "ym1", TestFunc: testEncodeTextAsBytes},
		{Slug: "xq7", TestFunc: testEncodeAndDecodeUTF8},
		{Slug: "iq1", TestFunc: testReadARanksFile},
		{Slug: "jg9", TestFunc: testMergeBytePairs},
		{Slug: "bu7", TestFunc: testSplitTextIntoPieces},
		{Slug: "km9", TestFunc: testEncodeWithCl100kBase},
		{Slug: "fu9", TestFunc: testHandleSpecialTokens},
	},
}
