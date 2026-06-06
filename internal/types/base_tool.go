package types

type BaseTool struct {
	ReadOnly         bool
	Destructive      bool
	ConcurrencySafe  bool
	Deferred         bool
	Hint             string
	MaxResultCharCnt int
}

func (b BaseTool) IsReadOnly() bool        { return b.ReadOnly }
func (b BaseTool) IsDestructive() bool     { return b.Destructive }
func (b BaseTool) IsConcurrencySafe() bool { return b.ConcurrencySafe }
func (b BaseTool) AlwaysLoad() bool        { return !b.Deferred }
func (b BaseTool) SearchHint() string      { return b.Hint }
func (b BaseTool) MaxResultChars() int {
	if b.MaxResultCharCnt == 0 {
		return 100000
	}
	return b.MaxResultCharCnt
}
