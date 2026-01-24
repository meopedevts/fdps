package constants

const (
	BorderPadding   = 2
	BoxPadding      = 1
	TextAreaPadding = 4
	ViewportPadding = 4

	HeaderHeight    = 4
	FooterHeight    = 2
	ProgressHeight  = 2
	MinWindowHeight = 20

	MinWindowWidth = 60

	TopMargin    = 2
	BottomMargin = 2
	SideMargin   = 2

	SectionSpacing = 2
	LineSpacing    = 1
)

func CalculateContentHeight(windowHeight int) int {
	return windowHeight - HeaderHeight - FooterHeight - (BorderPadding * 2)
}

func CalculateContentWidth(windowWidth int) int {
	return windowWidth - (BorderPadding * 2) - (SideMargin * 2)
}

func CalculateTextAreaHeight(windowHeight int) int {
	return CalculateContentHeight(windowHeight) - 10
}

func CalculateViewportHeight(windowHeight int) int {
	return CalculateContentHeight(windowHeight) - ProgressHeight - 8
}
