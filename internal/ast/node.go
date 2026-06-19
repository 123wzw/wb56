package ast

type NodeType string

const (
	NodeProgram       NodeType = "Program"
	NodeFunction      NodeType = "Function"
	NodeClass         NodeType = "Class"
	NodeVariableDecl  NodeType = "VariableDeclaration"
	NodeVariable      NodeType = "Variable"
	NodeExpression    NodeType = "Expression"
	NodeCallExpr      NodeType = "CallExpression"
	NodeBinaryExpr    NodeType = "BinaryExpression"
	NodeUnaryExpr     NodeType = "UnaryExpression"
	NodeIdentifier    NodeType = "Identifier"
	NodeLiteral       NodeType = "Literal"
	NodeString        NodeType = "StringLiteral"
	NodeNumber        NodeType = "NumberLiteral"
	NodeBoolean       NodeType = "BooleanLiteral"
	NodeNull          NodeType = "NullLiteral"
	NodeArray         NodeType = "ArrayExpression"
	NodeObject        NodeType = "ObjectExpression"
	NodeProperty      NodeType = "Property"
	NodeReturn        NodeType = "ReturnStatement"
	NodeIf            NodeType = "IfStatement"
	NodeFor           NodeType = "ForStatement"
	NodeWhile         NodeType = "WhileStatement"
	NodeBlock         NodeType = "BlockStatement"
	NodeComment       NodeType = "Comment"
	NodeImport        NodeType = "ImportDeclaration"
	NodeExport        NodeType = "ExportDeclaration"
	NodeArrowFunction NodeType = "ArrowFunction"
	NodeTemplateLit   NodeType = "TemplateLiteral"
	NodeMethod        NodeType = "MethodDefinition"
	NodeAssign        NodeType = "AssignmentExpression"
	NodeMember        NodeType = "MemberExpression"
	NodeDecorator     NodeType = "Decorator"
	NodeTry           NodeType = "TryStatement"
	NodeCatch         NodeType = "CatchClause"
	NodeThrow         NodeType = "ThrowStatement"
	NodeNew           NodeType = "NewExpression"
	NodeThis          NodeType = "ThisExpression"
	NodeSuper         NodeType = "SuperExpression"
	NodeSpread        NodeType = "SpreadElement"
	NodeAwait         NodeType = "AwaitExpression"
	NodeYield         NodeType = "YieldExpression"
	NodeMultiString   NodeType = "MultilineString"
	NodeListComp      NodeType = "ListComprehension"
	NodeDictComp      NodeType = "DictComprehension"
	NodeLambda        NodeType = "Lambda"
	NodeGenerator     NodeType = "GeneratorExpression"
	NodeArgument      NodeType = "Argument"
	NodeKeyValue      NodeType = "KeyValuePair"
	NodeCondition     NodeType = "Condition"
	NodeConsequence   NodeType = "Consequence"
	NodeAlternative   NodeType = "Alternative"
	NodeParams        NodeType = "Parameters"
	NodeBody          NodeType = "Body"
	NodeInit          NodeType = "Init"
	NodeTest          NodeType = "Test"
	NodeUpdate        NodeType = "Update"
	NodeLeft          NodeType = "Left"
	NodeRight         NodeType = "Right"
	NodeOperator      NodeType = "Operator"
	NodeCallee        NodeType = "Callee"
	NodeArguments     NodeType = "Arguments"
	NodeValue         NodeType = "Value"
	NodeKey           NodeType = "Key"
	NodeName          NodeType = "Name"
)

type Node struct {
	Type       NodeType
	Value      string
	Children   []*Node
	Line       int
	Column     int
	EndLine    int
	EndColumn  int
	Extra      map[string]string
}

func NewNode(typ NodeType, value string, line, col int) *Node {
	return &Node{
		Type:     typ,
		Value:    value,
		Children: make([]*Node, 0),
		Line:     line,
		Column:   col,
		Extra:    make(map[string]string),
	}
}

func (n *Node) AddChild(child *Node) {
	if child != nil {
		n.Children = append(n.Children, child)
	}
}

func (n *Node) PrependChild(child *Node) {
	if child != nil {
		n.Children = append([]*Node{child}, n.Children...)
	}
}

func (n *Node) AddChildren(children ...*Node) {
	for _, child := range children {
		if child != nil {
			n.Children = append(n.Children, child)
		}
	}
}

func (n *Node) SetEnd(line, col int) {
	n.EndLine = line
	n.EndColumn = col
}

func (n *Node) Label() string {
	if n.Value != "" {
		return string(n.Type) + ": " + n.Value
	}
	return string(n.Type)
}
