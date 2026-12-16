package tangled

import (
	jjtemplate "github.com/carapace-sh/carapace-jjlex/pkg/template"
)

// tangled's template language reuses jj's grammar (jj-dsl template.pest);
// the vocabulary below mirrors tangled-template's compile.rs and
// tangled-render's schema.rs.

var stringMethods = map[string]jjtemplate.Method{
	"len":         {Return: "Integer", NoArgs: true},
	"contains":    {Return: "Boolean"},
	"starts_with": {Return: "Boolean"},
	"ends_with":   {Return: "Boolean"},
	"first_line":  {Return: "String", NoArgs: true},
	"lines":       {Return: "List<String>", NoArgs: true},
	"upper":       {Return: "String", NoArgs: true},
	"lower":       {Return: "String", NoArgs: true},
	"capitalize":  {Return: "String", NoArgs: true},
	"trim":        {Return: "String", NoArgs: true},
	"substr":      {Return: "String"},
	"replace":     {Return: "String"},
}

func objectFields(fields map[string]string) map[string]jjtemplate.Method {
	methods := make(map[string]jjtemplate.Method, len(fields)+len(stringMethods))
	for name, ret := range fields {
		methods[name] = jjtemplate.Method{Return: ret, NoArgs: true}
	}
	for name, method := range stringMethods {
		methods[name] = method
	}
	return methods
}

var tangledTypeMethods = map[string]map[string]jjtemplate.Method{
	"Ticket": objectFields(map[string]string{
		"id":            "Id",
		"title":         "InlineMarkdown",
		"body":          "Markdown",
		"state":         "State",
		"author":        "Account",
		"labels":        "List<Label>",
		"assignees":     "List<Account>",
		"created":       "Timestamp",
		"comments":      "List<Comment>",
		"url":           "String",
		"kind":          "String",
		"is_pull":       "Boolean",
		"target_branch": "String",
		"source_branch": "String",
		"repo":          "String",
		"at_uri":        "String",
	}),
	"Markdown":       objectFields(nil),
	"InlineMarkdown": objectFields(nil),
	"Id": objectFields(map[string]string{
		"key": "String",
	}),
	"State": objectFields(map[string]string{
		"name":      "String",
		"is_open":   "Boolean",
		"is_closed": "Boolean",
	}),
	"Account": objectFields(map[string]string{
		"name":   "String",
		"handle": "String",
		"did":    "String",
		"avatar": "Template",
	}),
	"Label": objectFields(map[string]string{
		"name":  "String",
		"key":   "String",
		"color": "String",
	}),
	"Comment": objectFields(map[string]string{
		"id":           "String",
		"at_uri":       "String",
		"ticket":       "Id",
		"author":       "Account",
		"body":         "Markdown",
		"created":      "Timestamp",
		"reply_to":     "String",
		"commit":       "String",
		"ticket_title": "InlineMarkdown",
		"kind":         "String",
		"url":          "String",
	}),
	"Repo": objectFields(map[string]string{
		"name":                "String",
		"owner":               "Account",
		"did":                 "String",
		"knot":                "String",
		"description":         "String",
		"website":             "String",
		"spindle":             "String",
		"topics":              "List<String>",
		"default_branch":      "String",
		"object_format":       "String",
		"source":              "String",
		"contribution_policy": "String",
		"url":                 "String",
		"at_uri":              "String",
	}),
	"Pipeline": objectFields(map[string]string{
		"id":          "String",
		"status":      "Status",
		"passed":      "Integer",
		"total":       "Integer",
		"commit":      "CommitId",
		"trigger":     "String",
		"ref":         "String",
		"source":      "String",
		"created":     "Timestamp",
		"source_repo": "String",
		"workflows":   "List<Workflow>",
		"url":         "String",
		"repo":        "String",
	}),
	"Secret": objectFields(map[string]string{
		"key":        "String",
		"created":    "Timestamp",
		"created_by": "Account",
	}),
	"Collaborator": objectFields(map[string]string{
		"user":  "Account",
		"since": "Timestamp",
	}),
	"Login": objectFields(map[string]string{
		"current": "Boolean",
		"user":    "Account",
		"method":  "String",
		"via":     "String",
		"valid":   "Boolean",
		"status":  "String",
	}),
	"Artifact": objectFields(map[string]string{
		"id":      "String",
		"name":    "String",
		"tag":     "String",
		"commit":  "CommitId",
		"size":    "String",
		"bytes":   "Integer",
		"mime":    "String",
		"created": "Timestamp",
		"author":  "Account",
		"url":     "String",
		"at_uri":  "String",
	}),
	"Workflow": objectFields(map[string]string{
		"name":          "String",
		"status":        "Status",
		"duration":      "String",
		"duration_secs": "Integer",
		"error":         "String",
		"path":          "String",
		"url":           "String",
	}),
	"Status": objectFields(map[string]string{
		"name":        "String",
		"symbol":      "String",
		"is_success":  "Boolean",
		"is_failed":   "Boolean",
		"is_running":  "Boolean",
		"is_finished": "Boolean",
	}),
	"Listing": objectFields(map[string]string{
		"kind":  "String",
		"count": "Integer",
	}),
	"Write": objectFields(map[string]string{
		"action":      "String",
		"kind":        "String",
		"id":          "Id",
		"name":        "String",
		"repo":        "String",
		"uri":         "String",
		"url":         "String",
		"cid":         "String",
		"branch":      "String",
		"attestation": "Attestation",
	}),
	"Attestation": objectFields(map[string]string{
		"state": "String",
		"uri":   "String",
		"error": "String",
	}),
	"String": stringMethods,
	"Timestamp": {
		"ago":    {Return: "String", NoArgs: true},
		"date":   {Return: "String", NoArgs: true},
		"format": {Return: "String"},
		"unix":   {Return: "Integer", NoArgs: true},
	},
	"CommitId": {
		"normal_hex": {Return: "String", NoArgs: true},
		"short":      {Return: "String"},
		"shortest":   {Return: "ShortestIdPrefix"},
	},
	"ShortestIdPrefix": {
		"prefix": {Return: "String", NoArgs: true},
		"rest":   {Return: "String", NoArgs: true},
		"upper":  {Return: "String", NoArgs: true},
		"lower":  {Return: "String", NoArgs: true},
	},
	"List": {
		"len":    {Return: "Integer", NoArgs: true},
		"join":   {Return: "Template"},
		"filter": {Return: "List"},
		"map":    {Return: "AnyList"},
		"any":    {Return: "Boolean"},
		"all":    {Return: "Boolean"},
		"first":  {Return: "", NoArgs: true},
		"skip":   {Return: "List"},
		"take":   {Return: "List"},
	},
}

var tangledSelfKeywords = map[string]map[string]string{
	"Ticket": {
		"id": "Id", "title": "InlineMarkdown", "body": "Markdown", "state": "State",
		"author": "Account", "labels": "List<Label>", "assignees": "List<Account>",
		"created": "Timestamp", "comments": "List<Comment>", "url": "String",
		"kind": "String", "is_pull": "Boolean", "target_branch": "String",
		"source_branch": "String", "repo": "String", "at_uri": "String",
	},
	"Comment": {
		"id": "String", "at_uri": "String", "ticket": "Id", "author": "Account",
		"body": "Markdown", "created": "Timestamp", "reply_to": "String",
		"commit": "String", "ticket_title": "InlineMarkdown", "kind": "String", "url": "String",
	},
	"Repo": {
		"name": "String", "owner": "Account", "did": "String", "knot": "String",
		"description": "String", "website": "String", "spindle": "String",
		"topics": "List<String>", "default_branch": "String", "object_format": "String",
		"source": "String", "contribution_policy": "String", "url": "String", "at_uri": "String",
	},
	"Pipeline": {
		"id": "String", "status": "Status", "passed": "Integer", "total": "Integer",
		"commit": "CommitId", "trigger": "String", "ref": "String", "source": "String",
		"created": "Timestamp", "source_repo": "String", "workflows": "List<Workflow>",
		"url": "String", "repo": "String",
	},
	"Secret": {
		"key": "String", "created": "Timestamp", "created_by": "Account",
	},
	"Collaborator": {
		"user": "Account", "since": "Timestamp",
	},
	"Artifact": {
		"id": "String", "name": "String", "tag": "String", "commit": "CommitId",
		"size": "String", "bytes": "Integer", "mime": "String", "created": "Timestamp",
		"author": "Account", "url": "String", "at_uri": "String",
	},
	"Login": {
		"current": "Boolean", "user": "Account", "method": "String", "via": "String",
		"valid": "Boolean", "status": "String",
	},
	"Write": {
		"action": "String", "kind": "String", "id": "Id", "name": "String",
		"repo": "String", "uri": "String", "url": "String", "cid": "String",
		"branch": "String", "attestation": "Attestation",
	},
	"Listing": {
		"kind": "String", "count": "Integer",
	},
}

var tangledGlobalFuncTypes = map[string]string{
	"if":              "",
	"concat":          "Template",
	"separate":        "Template",
	"join":            "Template",
	"surround":        "Template",
	"coalesce":        "Template",
	"label":           "Template",
	"color":           "Template",
	"background":      "Template",
	"hyperlink":       "Template",
	"row":             "Template",
	"pad_start":       "Template",
	"pad_end":         "Template",
	"pad_centered":    "Template",
	"truncate_start":  "Template",
	"truncate_end":    "Template",
	"indent":          "Template",
	"markdown":        "Template",
	"markdown_inline": "Template",
	"stringify":       "String",
	"json":            "String",
}

var tangledVocabulary = &jjtemplate.Vocabulary{
	TypeMethods:     tangledTypeMethods,
	SelfKeywords:    tangledSelfKeywords,
	GlobalFuncTypes: tangledGlobalFuncTypes,
}
