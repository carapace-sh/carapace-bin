package snippet

import (
	"fmt"
	"runtime"
	"slices"
	"strings"

	"github.com/carapace-sh/carapace-bin/pkg/env"
	shlex "github.com/carapace-sh/carapace-shlex/v2"
)

func Powershell(completers []string) string {
	oldVars := `        CARAPACE_SHELL = $env:CARAPACE_SHELL
        CARAPACE_COMPLINE = $env:CARAPACE_COMPLINE`
	builtins := ""
	if slices.Contains(env.Builtins(), "powershell") {
		oldVars = `        CARAPACE_SHELL = $env:CARAPACE_SHELL
        CARAPACE_COMPLINE = $env:CARAPACE_COMPLINE
        CARAPACE_SHELL_ALIASES = $env:CARAPACE_SHELL_ALIASES
        CARAPACE_SHELL_BUILTINS = $env:CARAPACE_SHELL_BUILTINS
        CARAPACE_SHELL_FUNCTIONS = $env:CARAPACE_SHELL_FUNCTIONS
        CARAPACE_SHELL_VARIABLES = $env:CARAPACE_SHELL_VARIABLES`
		builtins = `        $env:CARAPACE_SHELL_ALIASES = ((Get-Alias).Name -join [char]10)
        $env:CARAPACE_SHELL_BUILTINS = ((Get-Command -CommandType Cmdlet).Name -join [char]10)
        $env:CARAPACE_SHELL_FUNCTIONS = ((Get-Command -CommandType Function).Name -join [char]10)
        $env:CARAPACE_SHELL_VARIABLES = ((Get-Variable).Name -join [char]10)
`
	}

	snippet := `using namespace System.Management.Automation
using namespace System.Management.Automation.Language

%v%v

$_carapace_completer = {
    [System.Diagnostics.CodeAnalysis.SuppressMessageAttribute("PSAvoidUsingInvokeExpression", "", Scope="Function", Target="*")]
    param($wordToComplete, $commandAst, $cursorPosition)

    $commandElements = $commandAst.CommandElements

    $compline = ''
    foreach ($_ in $commandElements) {
      if ($_.Extent.StartOffset -gt $cursorPosition) {
          break
      }
      $t = $_.Extent.Text
      if ($_.Extent.EndOffset -gt $cursorPosition) {
          $t = $t.Substring(0, $_.Extent.Text.get_Length() - ($_.Extent.EndOffset - $cursorPosition))
      }
      if ($compline -ne '') {
          $compline += ' '
      }
      $compline += $t
    }
    if ($cursorPosition -gt $commandAst.Extent.EndOffset) {
      $compline += ' ' * ($cursorPosition - $commandAst.Extent.EndOffset)
    }

    $completions = @(
      $old = @{
%v
      }
      $env:CARAPACE_COMPLINE = $compline
      try {
        $env:CARAPACE_SHELL = "powershell"
%v
        carapace ($commandAst.GetCommandName() -replace ('\.exe$', '')) powershell | ConvertFrom-Json | ForEach-Object { [CompletionResult]::new($_.CompletionText, $_.ListItemText.replace('` + "`" + `e[', "` + "`" + `e["), [CompletionResultType]::ParameterValue, $_.ToolTip.replace('` + "`" + `e[', "` + "`" + `e[")) }
      } finally {
        foreach ($kv in $old.GetEnumerator()) {
          if ($null -eq $kv.Value) {
            Remove-Item "env:$($kv.Key)" -ErrorAction SilentlyContinue
          } else {
            Set-Item "env:$($kv.Key)" $kv.Value
          }
        }
      }
    )

    if ($completions.count -eq 0) {
      return "" # prevent default file completion
    }

    $completions
}

%v
`

	prefix := " # "
	if runtime.GOOS == "windows" {
		prefix = ""
	}

	complete := make([]string, 0, len(completers)*2)
	for _, completer := range completers {
		name := shlex.Quote(completer, shlex.Powershell)
		exe := shlex.Quote(completer+".exe", shlex.Powershell)
		complete = append(complete, fmt.Sprintf(`Register-ArgumentCompleter -Native -ScriptBlock $_carapace_completer -CommandName %v%v,%v`, name, prefix, exe))
	}
	return fmt.Sprintf(snippet, pathSnippet("powershell"), envSnippet("powershell"), oldVars, builtins, strings.Join(complete, "\n"))
}
