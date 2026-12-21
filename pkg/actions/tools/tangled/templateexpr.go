package tangled

import (
	"slices"
	"strings"

	"github.com/carapace-sh/carapace"
	jj "github.com/carapace-sh/carapace-jjlex/pkg/actions/tools/jj"
	jjtemplate "github.com/carapace-sh/carapace-jjlex/pkg/template"
)

// tangled's templates reuse jj's grammar; the completion parser and shared
// grammar-level actions come from carapace-jjlex, with tangled's vocabulary
// from templatevocab.go.

// sharedTemplateFunctions are tangled's template functions that jj provides as
// well; their documentation identity is shared with jj.
var sharedTemplateFunctions = []string{
	"coalesce", "concat", "hyperlink", "if", "indent", "join", "json", "label",
	"pad_centered", "pad_end", "pad_start", "separate", "stringify", "surround",
	"truncate_end", "truncate_start",
}

// tangledTemplateFunctions are tangled-specific template functions.
var tangledTemplateFunctions = []jj.TemplateFunction{
	{Name: "background", Description: "sets a hex background color", Args: true},
	{Name: "color", Description: "colors the content with a hex color such as #a855f7", Args: true},
	{Name: "markdown", Description: "renders Markdown text with `md` color labels", Args: true},
	{Name: "markdown_inline", Description: "renders one line of Markdown inline", Args: true},
	{Name: "row", Description: "one table row; consecutive rows are aligned into columns", Args: true},
}

// actionTemplateFunctions completes tangled's template global functions.
//
//	concat (the same as `a ++ b ++ ...`)
//	row (one table row)
func actionTemplateFunctions() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		batch := carapace.Batch()
		for _, name := range append([]string{"false", "true"}, sharedTemplateFunctions...) {
			if fn, ok := jj.TemplateFunctions[name]; ok {
				batch = append(batch, jj.ActionTemplateFunction("jj", fn))
			}
		}
		for _, fn := range tangledTemplateFunctions {
			batch = append(batch, jj.ActionTemplateFunction("tangled", fn))
		}
		return batch.ToA().NoSpace().Tag("template functions")
	})
}

// actionTemplateKeywords completes keyword identifiers for a self type
// (equivalent to self.field() calls). Falls back to deriving keywords from
// the type's zero-arg methods when no curated set exists.
func actionTemplateKeywords(self string) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		keywords := tangledVocabulary.SelfKeywordsOf(self)
		if len(keywords) == 0 {
			return carapace.ActionValues()
		}
		vals := make([]string, 0, len(keywords)*2)
		for name, ret := range keywords {
			vals = append(vals, name, ret)
		}
		return carapace.ActionValuesDescribed(vals...).
			Uid("tangled", "template-method-"+strings.ToLower(self)).
			Tag(strings.ToLower(self) + " keywords")
	})
}

// actionTemplateMethods completes method names for a template type.
func actionTemplateMethods(typeName string) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		if inner, ok := strings.CutPrefix(typeName, "Option<"); ok {
			return actionTemplateMethods(strings.TrimSuffix(inner, ">"))
		}
		if _, ok := strings.CutPrefix(typeName, "List<"); ok || typeName == "List" || typeName == "AnyList" {
			typeName = "List"
		}
		methods := tangledVocabulary.TypeMethods[typeName]
		noArgs := make([]string, 0)
		withArgs := make([]string, 0)
		for name, method := range methods {
			if method.NoArgs {
				noArgs = append(noArgs, name, method.Return)
			} else {
				withArgs = append(withArgs, name, method.Return)
			}
		}
		batch := carapace.Batch()
		if len(noArgs) > 0 {
			batch = append(batch, carapace.ActionValuesDescribed(noArgs...).
				Uid("tangled", "template-method-"+strings.ToLower(typeName), "args", "false").
				Suffix("()"))
		}
		if len(withArgs) > 0 {
			batch = append(batch, carapace.ActionValuesDescribed(withArgs...).
				Uid("tangled", "template-method-"+strings.ToLower(typeName), "args", "true").
				Suffix("("))
		}
		return batch.ToA().NoSpace().Tag(strings.ToLower(typeName) + " methods")
	})
}

// actionTemplateExpression completes expressions for a self type. Tangled
// has no string patterns, so no pattern prefixes are offered.
func actionTemplateExpression(self string) carapace.Action {
	return carapace.Batch(
		actionTemplateFunctions(),
		actionTemplateKeywords(self),
		carapace.ActionValuesDescribed("self", "Current context object ("+self+")").
			Uid("tangled", "template-keyword", "name", "self"),
	).ToA().NoSpace()
}

// actionForTemplateFunctionArg completes the arguments of a function call.
func actionForTemplateFunctionArg(ctx *jjtemplate.CompletionContext) carapace.Action {
	if ctx.StringQuote != 0 {
		// Free text inside a string literal.
		return carapace.ActionValues()
	}
	if ctx.Function != nil && ctx.Function.IsZeroArg {
		return carapace.ActionValues(")")
	}
	// The parser expects `=` grammar-wise for any partial identifier in
	// argument position, but tangled registers no keyword arguments.
	if slices.Contains(ctx.ExpectedTokens, jjtemplate.ExpectedEquals) {
		return carapace.ActionValues()
	}
	return actionTemplateFunctions().NoSpace()
}

// actionForTemplatePatternValue completes the value of a string pattern.
// Tangled has no string patterns, so nothing is completed here.
func actionForTemplatePatternValue(ctx *jjtemplate.CompletionContext) carapace.Action {
	return carapace.ActionValues()
}

// actionTemplateContext dispatches completion for a template position, with
// tangled's vocabulary hooks.
func actionTemplateContext(ctx *jjtemplate.CompletionContext, value string, expression carapace.Action) carapace.Action {
	return jj.ActionTemplateContext(ctx, value, expression, jj.TemplateContextHooks{
		PatternValue: actionForTemplatePatternValue,
		Methods:      actionTemplateMethods,
		FunctionArg:  actionForTemplateFunctionArg,
	})
}

// actionTemplates completes template expressions for a self type, merged with
// the built-in and configured template names.
func actionTemplates(self string) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		ctx := jjtemplate.ParseForCompletionDialect(c.Value, tangledVocabulary, self)
		expression := actionTemplateExpression(self)
		return carapace.Batch(
			actionTemplateContext(ctx, c.Value, expression),
			ActionTemplates(),
		).Invoke(c).Merge().ToA()
	})
}

// ActionTicketTemplates completes Ticket template expressions.
func ActionTicketTemplates() carapace.Action { return actionTemplates("Ticket") }

// ActionCommentTemplates completes Comment template expressions.
func ActionCommentTemplates() carapace.Action { return actionTemplates("Comment") }

// ActionRepoTemplates completes Repo template expressions.
func ActionRepoTemplates() carapace.Action { return actionTemplates("Repo") }

// ActionPipelineTemplates completes Pipeline template expressions.
func ActionPipelineTemplates() carapace.Action { return actionTemplates("Pipeline") }

// ActionSecretTemplates completes Secret template expressions.
func ActionSecretTemplates() carapace.Action { return actionTemplates("Secret") }

// ActionCollaboratorTemplates completes Collaborator template expressions.
func ActionCollaboratorTemplates() carapace.Action { return actionTemplates("Collaborator") }

// ActionArtifactTemplates completes Artifact template expressions.
func ActionArtifactTemplates() carapace.Action { return actionTemplates("Artifact") }

// ActionLoginTemplates completes Login template expressions.
func ActionLoginTemplates() carapace.Action { return actionTemplates("Login") }

// ActionWriteTemplates completes Write template expressions.
func ActionWriteTemplates() carapace.Action { return actionTemplates("Write") }

// templateConfigViews maps the view name of templates.default.* and
// templates.markdown.* config keys to the type of the template's `self`.
var templateConfigViews = map[string]string{
	"account":           "Account",
	"artifact_list":     "Artifact",
	"auth_status":       "Login",
	"changed":           "Write",
	"collaborator_list": "Collaborator",
	"comment":           "Comment",
	"comment_view":      "Comment",
	"created":           "Write",
	"deleted":           "Write",
	"editor_comment":    "Draft",
	"editor_ticket":     "Draft",
	"id":                "Id",
	"label":             "Label",
	"label_list":        "Label",
	"markdown":          "Markdown",
	"markdown_inline":   "InlineMarkdown",
	"pipeline_list":     "Pipeline",
	"pipeline_view":     "Pipeline",
	"repo_view":         "Repo",
	"secret_list":       "Secret",
	"state":             "State",
	"status":            "Status",
	"ticket_list":       "Ticket",
	"ticket_view":       "Ticket",
	"timestamp":         "Timestamp",
}

// actionTemplateConfigValue completes the value of a template config key,
// such as templates.default.ticket_list or template-aliases."dim(content)":
// a template expression for the view's `self` type, merged with the
// configured template names. Markdown header views take a Listing and
// `color` a boolean; aliases take arbitrary content.
func actionTemplateConfigValue(key string) carapace.Action {
	if view, ok := strings.CutPrefix(key, "templates.default."); ok {
		if self, ok := templateConfigViews[view]; ok {
			return actionTemplates(self)
		}
		return carapace.ActionValues()
	}
	if view, ok := strings.CutPrefix(key, "templates.markdown."); ok {
		self, ok := templateConfigViews[view]
		switch {
		case ok:
		case view == "color":
			self = "Boolean"
		case strings.HasSuffix(view, "_header"):
			self = "Listing"
		default:
			return carapace.ActionValues()
		}
		return actionTemplates(self)
	}
	if strings.HasPrefix(key, "template-aliases.") {
		return actionTemplates("Template")
	}
	return carapace.ActionValues()
}
