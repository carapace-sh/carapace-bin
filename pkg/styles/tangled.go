package styles

import "github.com/carapace-sh/carapace/pkg/style"

type tangled struct {
	AccountCurrent string `description:"current account" tag:"account styles"`
	AccountInvalid string `description:"invalid account" tag:"account styles"`
	StateClosed    string `description:"closed issues/pulls" tag:"issue styles"`
	StateCompleted string `description:"completed pulls" tag:"issue styles"`
	StateMerged    string `description:"merged pulls" tag:"issue styles"`
	StateOpen      string `description:"open issues/pulls" tag:"issue styles"`
}

var Tangled = tangled{
	AccountCurrent: style.Bold,
	AccountInvalid: style.Red,
	StateClosed:    style.Red,
	StateCompleted: style.Blue,
	StateMerged:    style.Magenta,
	StateOpen:      style.Green,
}

func init() {
	style.Register("tangled", &Tangled)
}

func (_tangled *tangled) ForState(s string, _ style.Context) string {
	switch s {
	case "closed":
		return _tangled.StateClosed
	case "completed":
		return _tangled.StateCompleted
	case "merged":
		return _tangled.StateMerged
	case "open":
		return _tangled.StateOpen
	default:
		return style.Default
	}
}
