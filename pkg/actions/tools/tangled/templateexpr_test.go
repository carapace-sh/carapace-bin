package tangled

import (
	"testing"

	"github.com/carapace-sh/carapace"
	jj "github.com/carapace-sh/carapace-jjlex/pkg/actions/tools/jj"
	"github.com/carapace-sh/carapace/pkg/sandbox"
)

// TestActionWriteTemplatesAfterCompletedMethodCall verifies the reported
// scenarios: after a completed zero-arg method call, operators like ++ are
// offered instead of stale function-argument completions.
func TestActionWriteTemplatesAfterCompletedMethodCall(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionWriteTemplates()
	})(func(s *sandbox.Sandbox) {
		run := s.Run(`assignees.first().name()`)
		run.Expect(carapace.Batch(
			jj.ActionTemplateOperators().NoSpace().Prefix(`assignees.first().name()`),
			ActionTemplates(),
		).Invoke(s.NewContext(`assignees.first().name()`)).Merge().ToA())

		run = s.Run(`assignees.first().name() +`)
		run.Expect(carapace.Batch(
			actionTemplateExpression("Write").Prefix(`assignees.first().name() +`),
			jj.ActionTemplateOperators().NoSpace().Prefix(`assignees.first().name() +`),
			ActionTemplates(),
		).Invoke(s.NewContext(`assignees.first().name()`)).Merge().ToA())
	})
}
