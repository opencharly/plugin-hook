package hook

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesAHookAndNothingElse(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#Hook": {
			`{"description":"d","location":"g.sh","event":"pre_tool_use","matcher":"Bash","when":{"contains":"git push"},"mode":"0755"}`: true,
			`{"description":"d","location":"g.sh","event":"stop","wire":false}`:                                                          true,
			`{"description":"d","event":"stop"}`:                                   false,
			`{"description":"d","location":"g.sh","event":"PreToolUse"}`:           false,
			`{"description":"d","location":"g.sh","event":"stop","language":"sh"}`: false,
		},
	})
}
