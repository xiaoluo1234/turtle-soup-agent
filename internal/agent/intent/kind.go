package intent

type Kind string

const (
	Ask   Kind = "ask"
	Start Kind = "start"
	Hint  Kind = "hint"
	Solve Kind = "solve"
)

func (k Kind) Valid(text string) bool {
	switch k {
	case Ask, Solve:
		return text != ""
	case Start, Hint:
		return text == ""
	default:
		return false
	}
}
