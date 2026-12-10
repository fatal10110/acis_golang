package wireconst

// ShortcutType is the client shortcut category ordinal.
type ShortcutType int32

const (
	ShortcutNone ShortcutType = iota
	ShortcutItem
	ShortcutSkill
	ShortcutAction
	ShortcutMacro
	ShortcutRecipe
)
