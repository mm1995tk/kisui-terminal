package core

import "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/widget"

// The text fields the screen draws. They live in widget, which ui/ cannot
// import, so core names them for it.
type (
	InputField = widget.InputField
	TextArea   = widget.TextArea
)
