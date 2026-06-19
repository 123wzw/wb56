package color

import "astview/internal/ast"

const (
	Reset   = "\033[0m"
	Bold    = "\033[1m"
	Dim     = "\033[2m"
	Italic  = "\033[3m"
	Underline = "\033[4m"

	Black   = "\033[30m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"
	Gray    = "\033[90m"
	LightRed     = "\033[91m"
	LightGreen   = "\033[92m"
	LightYellow  = "\033[93m"
	LightBlue    = "\033[94m"
	LightMagenta = "\033[95m"
	LightCyan    = "\033[96m"
	LightWhite   = "\033[97m"

	BgBlack   = "\033[40m"
	BgRed     = "\033[41m"
	BgGreen   = "\033[42m"
	BgYellow  = "\033[43m"
	BgBlue    = "\033[44m"
	BgMagenta = "\033[45m"
	BgCyan    = "\033[46m"
	BgWhite   = "\033[47m"
)

type ColorScheme map[ast.NodeType]string

var DefaultScheme = ColorScheme{
	ast.NodeProgram:       Cyan + Bold,
	ast.NodeFunction:      Magenta + Bold,
	ast.NodeClass:         Blue + Bold,
	ast.NodeVariableDecl:  Yellow,
	ast.NodeVariable:      Yellow,
	ast.NodeIdentifier:    White,
	ast.NodeString:        Green,
	ast.NodeNumber:        LightCyan,
	ast.NodeBoolean:       Cyan,
	ast.NodeNull:          Gray,
	ast.NodeLiteral:       LightGreen,
	ast.NodeBinaryExpr:    Yellow,
	ast.NodeUnaryExpr:     Yellow,
	ast.NodeAssign:        Yellow + Bold,
	ast.NodeCallExpr:      LightBlue,
	ast.NodeIf:            Red + Bold,
	ast.NodeFor:           Red + Bold,
	ast.NodeWhile:         Red + Bold,
	ast.NodeDo:            Red + Bold,
	ast.NodeSwitch:        Red + Bold,
	ast.NodeReturn:        Magenta + Bold,
	ast.NodeBreak:         Red,
	ast.NodeContinue:      Red,
	ast.NodeTry:           Yellow + Bold,
	ast.NodeCatch:         Yellow + Bold,
	ast.NodeThrow:         Red + Bold,
	ast.NodeImport:        Blue + Bold,
	ast.NodeExport:        Blue + Bold,
	ast.NodeArrowFunction: Magenta + Bold,
	ast.NodeLambda:        Magenta,
	ast.NodeDecorator:     Cyan + Italic,
	ast.NodeMethod:        Magenta,
	ast.NodeComment:       Gray + Italic,
	ast.NodeMultiString:   Green,
	ast.NodeTemplateLit:   Green,
	ast.NodeSpread:        LightYellow,
	ast.NodeNew:           Blue + Bold,
	ast.NodeThis:          Blue,
	ast.NodeAwait:         Magenta + Bold,
	ast.NodeYield:         Magenta + Bold,
	ast.NodeListComp:      Cyan,
	ast.NodeDictComp:      Cyan,
	ast.NodeGenerator:     Cyan,
	ast.NodeWith:          Yellow + Bold,
	ast.NodeExpression:    White,
	ast.NodeBlock:         White,
}

var PastelScheme = ColorScheme{
	ast.NodeProgram:       LightCyan + Bold,
	ast.NodeFunction:      LightMagenta + Bold,
	ast.NodeClass:         LightBlue + Bold,
	ast.NodeVariableDecl:  LightYellow,
	ast.NodeVariable:      LightYellow,
	ast.NodeIdentifier:    LightWhite,
	ast.NodeString:        LightGreen,
	ast.NodeNumber:        LightCyan,
	ast.NodeBoolean:       Cyan,
	ast.NodeNull:          Gray,
	ast.NodeLiteral:       LightGreen,
	ast.NodeBinaryExpr:    LightYellow,
	ast.NodeUnaryExpr:     LightYellow,
	ast.NodeAssign:        LightYellow + Bold,
	ast.NodeCallExpr:      LightBlue,
	ast.NodeIf:            LightRed + Bold,
	ast.NodeFor:           LightRed + Bold,
	ast.NodeWhile:         LightRed + Bold,
	ast.NodeReturn:        LightMagenta + Bold,
	ast.NodeTry:           LightYellow + Bold,
	ast.NodeImport:        LightBlue + Bold,
	ast.NodeExport:        LightBlue + Bold,
	ast.NodeArrowFunction: LightMagenta + Bold,
	ast.NodeDecorator:     LightCyan + Italic,
	ast.NodeComment:       Gray + Italic,
	ast.NodeAwait:         LightMagenta + Bold,
	ast.NodeYield:         LightMagenta + Bold,
}

var MonokaiScheme = ColorScheme{
	ast.NodeProgram:       LightBlue + Bold,
	ast.NodeFunction:      Green + Bold,
	ast.NodeClass:         Green + Bold,
	ast.NodeVariableDecl:  LightCyan,
	ast.NodeVariable:      LightCyan,
	ast.NodeIdentifier:    LightWhite,
	ast.NodeString:        Yellow,
	ast.NodeNumber:        Magenta,
	ast.NodeBoolean:       Cyan,
	ast.NodeNull:          Gray,
	ast.NodeLiteral:       Yellow,
	ast.NodeBinaryExpr:    LightRed,
	ast.NodeUnaryExpr:     LightRed,
	ast.NodeAssign:        LightRed + Bold,
	ast.NodeCallExpr:      LightGreen,
	ast.NodeIf:            Red + Bold,
	ast.NodeFor:           Red + Bold,
	ast.NodeWhile:         Red + Bold,
	ast.NodeReturn:        Green + Bold,
	ast.NodeTry:           Yellow + Bold,
	ast.NodeImport:        Cyan + Bold,
	ast.NodeExport:        Cyan + Bold,
	ast.NodeArrowFunction: Green + Bold,
	ast.NodeComment:       Gray + Italic,
	ast.NodeDecorator:     Cyan + Italic,
}

func GetColor(nodeType ast.NodeType, scheme ColorScheme) string {
	if color, ok := scheme[nodeType]; ok {
		return color
	}
	return White
}

func Wrap(text string, color string) string {
	return color + text + Reset
}

func WrapNodeType(nodeType ast.NodeType, scheme ColorScheme) string {
	color := GetColor(nodeType, scheme)
	return Wrap(string(nodeType), color)
}
