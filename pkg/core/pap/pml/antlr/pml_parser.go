// Code generated from PMLParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package antlr // PMLParser
import (
	"fmt"
	"strconv"
	"sync"

	"github.com/antlr4-go/antlr/v4"
)

// Suppress unused import errors
var _ = fmt.Printf
var _ = strconv.Itoa
var _ = sync.Once{}

type PMLParser struct {
	*antlr.BaseParser
}

var PMLParserParserStaticData struct {
	once                   sync.Once
	serializedATN          []int32
	LiteralNames           []string
	SymbolicNames          []string
	RuleNames              []string
	PredictionContextCache *antlr.PredictionContextCache
	atn                    *antlr.ATN
	decisionToDFA          []*antlr.DFA
}

func pmlparserParserInit() {
	staticData := &PMLParserParserStaticData
	staticData.LiteralNames = []string{
		"", "", "", "", "", "'adminop'", "'resourceop'", "'@Node'", "'@ReqCap'",
		"'@EventCtx'", "'node'", "'require'", "'routine'", "'function'", "'operation'",
		"'query'", "'?'", "'create'", "'delete'", "'if exists'", "'rule'", "'when'",
		"'performs'", "'on'", "'in'", "'do'", "'any'", "", "'union'", "'process'",
		"'set resource access rights'", "'assign'", "'deassign'", "'from'",
		"'set properties'", "'of'", "'to'", "'associate'", "'with'", "'dissociate'",
		"'deny'", "'prohibition'", "'obligation'", "'arset'", "", "", "", "",
		"", "'user'", "'break'", "'default'", "'map'", "'else'", "'const'",
		"'if'", "'range'", "'continue'", "'foreach'", "'return'", "'var'", "'string'",
		"'bool'", "'void'", "'array'", "'int64'", "'nil'", "'true'", "'false'",
		"", "'('", "')'", "'{'", "'}'", "'['", "']'", "'='", "','", "';'", "':'",
		"'.'", "':='", "'||'", "'&&'", "'=='", "'!='", "'!'", "'+'",
	}
	staticData.SymbolicNames = []string{
		"", "DISJ", "CONJ", "INCLUDE", "EXCLUDE", "ADMIN_OP", "RESOURCE_OP",
		"NODE_ARG", "REQ_CAP", "EVENT_CTX", "NODE", "REQUIRE", "ROUTINE", "FUNCTION",
		"OPERATION", "QUERY", "OPTIONAL_PARAM", "CREATE", "DELETE", "IF_EXISTS",
		"RULE", "WHEN", "PERFORMS", "ON", "IN", "DO", "ANY", "INTERSECTION",
		"UNION", "PROCESS", "SET_RESOURCE_ACCESS_RIGHTS", "ASSIGN", "DEASSIGN",
		"FROM", "SET_PROPERTIES", "OF", "TO", "ASSOCIATE", "WITH", "DISSOCIATE",
		"DENY", "PROHIBITION", "OBLIGATION", "ARSET", "PC", "OA", "UA", "U",
		"O", "USER", "BREAK", "DEFAULT", "MAP", "ELSE", "CONST", "IF", "RANGE",
		"CONTINUE", "FOREACH", "RETURN", "VAR", "STRING_TYPE", "BOOL_TYPE",
		"VOID_TYPE", "ARRAY_TYPE", "INT64_TYPE", "NIL_LIT", "TRUE", "FALSE",
		"ID", "OPEN_PAREN", "CLOSE_PAREN", "OPEN_CURLY", "CLOSE_CURLY", "OPEN_BRACKET",
		"CLOSE_BRACKET", "ASSIGN_EQUALS", "COMMA", "SEMI", "COLON", "DOT", "DECLARE_ASSIGN",
		"LOGICAL_OR", "LOGICAL_AND", "EQUALS", "NOT_EQUALS", "EXCLAMATION",
		"PLUS", "DOUBLE_QUOTE_STRING", "INT64_DECIMAL", "WS", "COMMENT", "LINE_COMMENT",
	}
	staticData.RuleNames = []string{
		"pml", "statement", "basicStatement", "adminOperationStatement", "statementBlock",
		"createPolicyStatement", "createNonPCStatement", "nonPCNodeType", "createObligationStatement",
		"eventPattern", "subjectPattern", "subjectPatternExpression", "operationPattern",
		"onPattern", "onPatternBlock", "argNames", "response", "responseBlock",
		"createProhibitionStatement", "setNodePropertiesStatement", "assignStatement",
		"deassignStatement", "associateStatement", "dissociateStatement", "setResourceAccessRightsStatement",
		"deleteStatement", "deleteType", "variableDeclarationStatement", "varSpec",
		"variableAssignmentStatement", "adminOpDefinitionStatement", "queryOpDefinitionStatement",
		"resourceOpDefinitionStatement", "routineDefinitionStatement", "functionDefinitionStatement",
		"adminOpSignature", "queryOpSignature", "resourceOpSignature", "routineSignature",
		"functionSignature", "annotations", "eventCtxArgs", "eventCtxArg", "reqCap",
		"operationFormalParamList", "operationFormalParam", "formalParamList",
		"formalParam", "returnStatement", "requireStatement", "basicStatementBlock",
		"idArr", "operationInvokeStatement", "foreachStatement", "breakStatement",
		"continueStatement", "ifStatement", "elseIfStatement", "elseStatement",
		"variableType", "mapType", "arrayType", "expression", "expressionList",
		"literal", "int64Lit", "stringLit", "boolLit", "arrayLit", "stringArrayLit",
		"mapLit", "element", "variableReference", "index", "operationInvoke",
		"operationInvokeArgs", "operationInvokeArg", "idIndex",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 1, 92, 743, 2, 0, 7, 0, 2, 1, 7, 1, 2, 2, 7, 2, 2, 3, 7, 3, 2, 4, 7,
		4, 2, 5, 7, 5, 2, 6, 7, 6, 2, 7, 7, 7, 2, 8, 7, 8, 2, 9, 7, 9, 2, 10, 7,
		10, 2, 11, 7, 11, 2, 12, 7, 12, 2, 13, 7, 13, 2, 14, 7, 14, 2, 15, 7, 15,
		2, 16, 7, 16, 2, 17, 7, 17, 2, 18, 7, 18, 2, 19, 7, 19, 2, 20, 7, 20, 2,
		21, 7, 21, 2, 22, 7, 22, 2, 23, 7, 23, 2, 24, 7, 24, 2, 25, 7, 25, 2, 26,
		7, 26, 2, 27, 7, 27, 2, 28, 7, 28, 2, 29, 7, 29, 2, 30, 7, 30, 2, 31, 7,
		31, 2, 32, 7, 32, 2, 33, 7, 33, 2, 34, 7, 34, 2, 35, 7, 35, 2, 36, 7, 36,
		2, 37, 7, 37, 2, 38, 7, 38, 2, 39, 7, 39, 2, 40, 7, 40, 2, 41, 7, 41, 2,
		42, 7, 42, 2, 43, 7, 43, 2, 44, 7, 44, 2, 45, 7, 45, 2, 46, 7, 46, 2, 47,
		7, 47, 2, 48, 7, 48, 2, 49, 7, 49, 2, 50, 7, 50, 2, 51, 7, 51, 2, 52, 7,
		52, 2, 53, 7, 53, 2, 54, 7, 54, 2, 55, 7, 55, 2, 56, 7, 56, 2, 57, 7, 57,
		2, 58, 7, 58, 2, 59, 7, 59, 2, 60, 7, 60, 2, 61, 7, 61, 2, 62, 7, 62, 2,
		63, 7, 63, 2, 64, 7, 64, 2, 65, 7, 65, 2, 66, 7, 66, 2, 67, 7, 67, 2, 68,
		7, 68, 2, 69, 7, 69, 2, 70, 7, 70, 2, 71, 7, 71, 2, 72, 7, 72, 2, 73, 7,
		73, 2, 74, 7, 74, 2, 75, 7, 75, 2, 76, 7, 76, 2, 77, 7, 77, 1, 0, 5, 0,
		158, 8, 0, 10, 0, 12, 0, 161, 9, 0, 1, 0, 1, 0, 1, 1, 1, 1, 3, 1, 167,
		8, 1, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 3, 2,
		179, 8, 2, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3,
		1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 3, 3, 196, 8, 3, 1, 4, 1, 4, 5, 4, 200, 8,
		4, 10, 4, 12, 4, 203, 9, 4, 1, 4, 1, 4, 1, 5, 1, 5, 1, 5, 1, 5, 1, 6, 1,
		6, 1, 6, 1, 6, 1, 6, 1, 6, 1, 7, 1, 7, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1,
		8, 1, 9, 1, 9, 1, 9, 1, 9, 1, 9, 1, 10, 1, 10, 1, 10, 3, 10, 233, 8, 10,
		1, 11, 1, 11, 1, 11, 1, 11, 1, 11, 1, 11, 1, 11, 1, 11, 1, 11, 1, 11, 1,
		11, 1, 11, 1, 11, 1, 11, 3, 11, 249, 8, 11, 1, 11, 1, 11, 1, 11, 5, 11,
		254, 8, 11, 10, 11, 12, 11, 257, 9, 11, 1, 12, 1, 12, 1, 12, 1, 12, 3,
		12, 263, 8, 12, 3, 12, 265, 8, 12, 1, 13, 1, 13, 1, 13, 3, 13, 270, 8,
		13, 1, 13, 1, 13, 3, 13, 274, 8, 13, 1, 14, 1, 14, 5, 14, 278, 8, 14, 10,
		14, 12, 14, 281, 9, 14, 1, 14, 1, 14, 1, 15, 1, 15, 1, 15, 5, 15, 288,
		8, 15, 10, 15, 12, 15, 291, 9, 15, 1, 16, 1, 16, 1, 16, 1, 16, 1, 16, 1,
		16, 1, 17, 1, 17, 5, 17, 301, 8, 17, 10, 17, 12, 17, 304, 9, 17, 1, 17,
		1, 17, 1, 18, 1, 18, 1, 18, 1, 18, 1, 18, 1, 18, 1, 18, 1, 18, 1, 18, 3,
		18, 317, 8, 18, 1, 18, 1, 18, 1, 18, 1, 18, 3, 18, 323, 8, 18, 1, 18, 1,
		18, 3, 18, 327, 8, 18, 1, 19, 1, 19, 1, 19, 1, 19, 1, 19, 1, 19, 1, 20,
		1, 20, 1, 20, 1, 20, 1, 20, 1, 21, 1, 21, 1, 21, 1, 21, 1, 21, 1, 22, 1,
		22, 1, 22, 1, 22, 1, 22, 1, 22, 1, 22, 1, 23, 1, 23, 1, 23, 1, 23, 1, 23,
		1, 24, 1, 24, 1, 24, 1, 25, 1, 25, 3, 25, 362, 8, 25, 1, 25, 1, 25, 1,
		25, 1, 26, 1, 26, 1, 26, 1, 26, 3, 26, 371, 8, 26, 1, 27, 1, 27, 1, 27,
		1, 27, 5, 27, 377, 8, 27, 10, 27, 12, 27, 380, 9, 27, 1, 27, 3, 27, 383,
		8, 27, 1, 27, 1, 27, 1, 27, 3, 27, 388, 8, 27, 1, 28, 1, 28, 1, 28, 1,
		28, 1, 29, 1, 29, 3, 29, 396, 8, 29, 1, 29, 1, 29, 1, 29, 1, 30, 1, 30,
		1, 30, 1, 31, 1, 31, 1, 31, 1, 32, 1, 32, 3, 32, 409, 8, 32, 1, 33, 1,
		33, 1, 33, 1, 34, 1, 34, 1, 34, 1, 35, 5, 35, 418, 8, 35, 10, 35, 12, 35,
		421, 9, 35, 1, 35, 1, 35, 1, 35, 1, 35, 1, 35, 1, 35, 3, 35, 429, 8, 35,
		1, 36, 5, 36, 432, 8, 36, 10, 36, 12, 36, 435, 9, 36, 1, 36, 1, 36, 1,
		36, 1, 36, 1, 36, 1, 36, 3, 36, 443, 8, 36, 1, 37, 5, 37, 446, 8, 37, 10,
		37, 12, 37, 449, 9, 37, 1, 37, 1, 37, 1, 37, 1, 37, 1, 37, 1, 37, 3, 37,
		457, 8, 37, 1, 38, 1, 38, 1, 38, 1, 38, 1, 38, 1, 38, 3, 38, 465, 8, 38,
		1, 39, 1, 39, 1, 39, 1, 39, 1, 39, 1, 39, 3, 39, 473, 8, 39, 1, 40, 1,
		40, 3, 40, 477, 8, 40, 1, 41, 1, 41, 1, 41, 1, 41, 1, 41, 5, 41, 484, 8,
		41, 10, 41, 12, 41, 487, 9, 41, 3, 41, 489, 8, 41, 1, 41, 1, 41, 1, 42,
		3, 42, 494, 8, 42, 1, 42, 1, 42, 3, 42, 498, 8, 42, 1, 43, 1, 43, 1, 43,
		1, 43, 1, 43, 1, 44, 1, 44, 1, 44, 5, 44, 508, 8, 44, 10, 44, 12, 44, 511,
		9, 44, 3, 44, 513, 8, 44, 1, 45, 3, 45, 516, 8, 45, 1, 45, 1, 45, 1, 45,
		3, 45, 521, 8, 45, 1, 46, 1, 46, 1, 46, 5, 46, 526, 8, 46, 10, 46, 12,
		46, 529, 9, 46, 3, 46, 531, 8, 46, 1, 47, 1, 47, 1, 47, 3, 47, 536, 8,
		47, 1, 48, 1, 48, 3, 48, 540, 8, 48, 1, 49, 1, 49, 1, 49, 1, 49, 1, 49,
		1, 50, 1, 50, 5, 50, 549, 8, 50, 10, 50, 12, 50, 552, 9, 50, 1, 50, 1,
		50, 1, 51, 1, 51, 1, 51, 1, 51, 5, 51, 560, 8, 51, 10, 51, 12, 51, 563,
		9, 51, 3, 51, 565, 8, 51, 1, 51, 1, 51, 1, 52, 1, 52, 1, 53, 1, 53, 1,
		53, 1, 53, 3, 53, 575, 8, 53, 1, 53, 1, 53, 1, 53, 1, 53, 1, 54, 1, 54,
		1, 55, 1, 55, 1, 56, 1, 56, 1, 56, 1, 56, 5, 56, 589, 8, 56, 10, 56, 12,
		56, 592, 9, 56, 1, 56, 3, 56, 595, 8, 56, 1, 57, 1, 57, 1, 57, 1, 57, 1,
		57, 1, 58, 1, 58, 1, 58, 1, 59, 1, 59, 1, 59, 1, 59, 1, 59, 1, 59, 3, 59,
		611, 8, 59, 1, 60, 1, 60, 1, 60, 1, 60, 1, 60, 1, 60, 1, 61, 1, 61, 1,
		61, 1, 61, 1, 62, 1, 62, 1, 62, 1, 62, 1, 62, 1, 62, 1, 62, 1, 62, 1, 62,
		1, 62, 3, 62, 633, 8, 62, 1, 62, 1, 62, 1, 62, 1, 62, 1, 62, 1, 62, 1,
		62, 1, 62, 1, 62, 1, 62, 1, 62, 1, 62, 1, 62, 1, 62, 5, 62, 649, 8, 62,
		10, 62, 12, 62, 652, 9, 62, 1, 63, 1, 63, 1, 63, 5, 63, 657, 8, 63, 10,
		63, 12, 63, 660, 9, 63, 1, 64, 1, 64, 1, 64, 1, 64, 1, 64, 3, 64, 667,
		8, 64, 1, 65, 1, 65, 1, 66, 1, 66, 1, 67, 1, 67, 1, 68, 1, 68, 3, 68, 677,
		8, 68, 1, 68, 1, 68, 1, 69, 1, 69, 1, 69, 1, 69, 5, 69, 685, 8, 69, 10,
		69, 12, 69, 688, 9, 69, 3, 69, 690, 8, 69, 1, 69, 1, 69, 1, 70, 1, 70,
		1, 70, 1, 70, 5, 70, 698, 8, 70, 10, 70, 12, 70, 701, 9, 70, 3, 70, 703,
		8, 70, 1, 70, 1, 70, 1, 71, 1, 71, 1, 71, 1, 71, 1, 72, 1, 72, 1, 73, 1,
		73, 1, 73, 1, 73, 1, 73, 1, 73, 3, 73, 719, 8, 73, 1, 74, 1, 74, 1, 74,
		1, 75, 1, 75, 1, 75, 1, 75, 5, 75, 728, 8, 75, 10, 75, 12, 75, 731, 9,
		75, 3, 75, 733, 8, 75, 1, 75, 1, 75, 1, 76, 1, 76, 1, 76, 1, 76, 1, 77,
		1, 77, 1, 77, 0, 2, 22, 124, 78, 0, 2, 4, 6, 8, 10, 12, 14, 16, 18, 20,
		22, 24, 26, 28, 30, 32, 34, 36, 38, 40, 42, 44, 46, 48, 50, 52, 54, 56,
		58, 60, 62, 64, 66, 68, 70, 72, 74, 76, 78, 80, 82, 84, 86, 88, 90, 92,
		94, 96, 98, 100, 102, 104, 106, 108, 110, 112, 114, 116, 118, 120, 122,
		124, 126, 128, 130, 132, 134, 136, 138, 140, 142, 144, 146, 148, 150, 152,
		154, 0, 7, 1, 0, 45, 48, 1, 0, 82, 83, 1, 0, 1, 2, 2, 0, 10, 10, 29, 29,
		1, 0, 84, 85, 1, 0, 67, 68, 6, 0, 1, 6, 9, 15, 17, 18, 20, 29, 31, 33,
		35, 69, 769, 0, 159, 1, 0, 0, 0, 2, 166, 1, 0, 0, 0, 4, 178, 1, 0, 0, 0,
		6, 195, 1, 0, 0, 0, 8, 197, 1, 0, 0, 0, 10, 206, 1, 0, 0, 0, 12, 210, 1,
		0, 0, 0, 14, 216, 1, 0, 0, 0, 16, 218, 1, 0, 0, 0, 18, 224, 1, 0, 0, 0,
		20, 232, 1, 0, 0, 0, 22, 248, 1, 0, 0, 0, 24, 264, 1, 0, 0, 0, 26, 266,
		1, 0, 0, 0, 28, 275, 1, 0, 0, 0, 30, 284, 1, 0, 0, 0, 32, 292, 1, 0, 0,
		0, 34, 298, 1, 0, 0, 0, 36, 307, 1, 0, 0, 0, 38, 328, 1, 0, 0, 0, 40, 334,
		1, 0, 0, 0, 42, 339, 1, 0, 0, 0, 44, 344, 1, 0, 0, 0, 46, 351, 1, 0, 0,
		0, 48, 356, 1, 0, 0, 0, 50, 359, 1, 0, 0, 0, 52, 370, 1, 0, 0, 0, 54, 387,
		1, 0, 0, 0, 56, 389, 1, 0, 0, 0, 58, 393, 1, 0, 0, 0, 60, 400, 1, 0, 0,
		0, 62, 403, 1, 0, 0, 0, 64, 406, 1, 0, 0, 0, 66, 410, 1, 0, 0, 0, 68, 413,
		1, 0, 0, 0, 70, 419, 1, 0, 0, 0, 72, 433, 1, 0, 0, 0, 74, 447, 1, 0, 0,
		0, 76, 458, 1, 0, 0, 0, 78, 466, 1, 0, 0, 0, 80, 476, 1, 0, 0, 0, 82, 478,
		1, 0, 0, 0, 84, 493, 1, 0, 0, 0, 86, 499, 1, 0, 0, 0, 88, 512, 1, 0, 0,
		0, 90, 515, 1, 0, 0, 0, 92, 530, 1, 0, 0, 0, 94, 532, 1, 0, 0, 0, 96, 537,
		1, 0, 0, 0, 98, 541, 1, 0, 0, 0, 100, 546, 1, 0, 0, 0, 102, 555, 1, 0,
		0, 0, 104, 568, 1, 0, 0, 0, 106, 570, 1, 0, 0, 0, 108, 580, 1, 0, 0, 0,
		110, 582, 1, 0, 0, 0, 112, 584, 1, 0, 0, 0, 114, 596, 1, 0, 0, 0, 116,
		601, 1, 0, 0, 0, 118, 610, 1, 0, 0, 0, 120, 612, 1, 0, 0, 0, 122, 618,
		1, 0, 0, 0, 124, 632, 1, 0, 0, 0, 126, 653, 1, 0, 0, 0, 128, 666, 1, 0,
		0, 0, 130, 668, 1, 0, 0, 0, 132, 670, 1, 0, 0, 0, 134, 672, 1, 0, 0, 0,
		136, 674, 1, 0, 0, 0, 138, 680, 1, 0, 0, 0, 140, 693, 1, 0, 0, 0, 142,
		706, 1, 0, 0, 0, 144, 710, 1, 0, 0, 0, 146, 718, 1, 0, 0, 0, 148, 720,
		1, 0, 0, 0, 150, 723, 1, 0, 0, 0, 152, 736, 1, 0, 0, 0, 154, 740, 1, 0,
		0, 0, 156, 158, 3, 2, 1, 0, 157, 156, 1, 0, 0, 0, 158, 161, 1, 0, 0, 0,
		159, 157, 1, 0, 0, 0, 159, 160, 1, 0, 0, 0, 160, 162, 1, 0, 0, 0, 161,
		159, 1, 0, 0, 0, 162, 163, 5, 0, 0, 1, 163, 1, 1, 0, 0, 0, 164, 167, 3,
		4, 2, 0, 165, 167, 3, 6, 3, 0, 166, 164, 1, 0, 0, 0, 166, 165, 1, 0, 0,
		0, 167, 3, 1, 0, 0, 0, 168, 179, 3, 58, 29, 0, 169, 179, 3, 54, 27, 0,
		170, 179, 3, 106, 53, 0, 171, 179, 3, 96, 48, 0, 172, 179, 3, 108, 54,
		0, 173, 179, 3, 110, 55, 0, 174, 179, 3, 104, 52, 0, 175, 179, 3, 112,
		56, 0, 176, 179, 3, 68, 34, 0, 177, 179, 3, 98, 49, 0, 178, 168, 1, 0,
		0, 0, 178, 169, 1, 0, 0, 0, 178, 170, 1, 0, 0, 0, 178, 171, 1, 0, 0, 0,
		178, 172, 1, 0, 0, 0, 178, 173, 1, 0, 0, 0, 178, 174, 1, 0, 0, 0, 178,
		175, 1, 0, 0, 0, 178, 176, 1, 0, 0, 0, 178, 177, 1, 0, 0, 0, 179, 5, 1,
		0, 0, 0, 180, 196, 3, 10, 5, 0, 181, 196, 3, 12, 6, 0, 182, 196, 3, 16,
		8, 0, 183, 196, 3, 36, 18, 0, 184, 196, 3, 38, 19, 0, 185, 196, 3, 40,
		20, 0, 186, 196, 3, 42, 21, 0, 187, 196, 3, 44, 22, 0, 188, 196, 3, 46,
		23, 0, 189, 196, 3, 48, 24, 0, 190, 196, 3, 50, 25, 0, 191, 196, 3, 60,
		30, 0, 192, 196, 3, 64, 32, 0, 193, 196, 3, 66, 33, 0, 194, 196, 3, 62,
		31, 0, 195, 180, 1, 0, 0, 0, 195, 181, 1, 0, 0, 0, 195, 182, 1, 0, 0, 0,
		195, 183, 1, 0, 0, 0, 195, 184, 1, 0, 0, 0, 195, 185, 1, 0, 0, 0, 195,
		186, 1, 0, 0, 0, 195, 187, 1, 0, 0, 0, 195, 188, 1, 0, 0, 0, 195, 189,
		1, 0, 0, 0, 195, 190, 1, 0, 0, 0, 195, 191, 1, 0, 0, 0, 195, 192, 1, 0,
		0, 0, 195, 193, 1, 0, 0, 0, 195, 194, 1, 0, 0, 0, 196, 7, 1, 0, 0, 0, 197,
		201, 5, 72, 0, 0, 198, 200, 3, 2, 1, 0, 199, 198, 1, 0, 0, 0, 200, 203,
		1, 0, 0, 0, 201, 199, 1, 0, 0, 0, 201, 202, 1, 0, 0, 0, 202, 204, 1, 0,
		0, 0, 203, 201, 1, 0, 0, 0, 204, 205, 5, 73, 0, 0, 205, 9, 1, 0, 0, 0,
		206, 207, 5, 17, 0, 0, 207, 208, 5, 44, 0, 0, 208, 209, 3, 124, 62, 0,
		209, 11, 1, 0, 0, 0, 210, 211, 5, 17, 0, 0, 211, 212, 3, 14, 7, 0, 212,
		213, 3, 124, 62, 0, 213, 214, 5, 24, 0, 0, 214, 215, 3, 124, 62, 0, 215,
		13, 1, 0, 0, 0, 216, 217, 7, 0, 0, 0, 217, 15, 1, 0, 0, 0, 218, 219, 5,
		17, 0, 0, 219, 220, 5, 42, 0, 0, 220, 221, 3, 124, 62, 0, 221, 222, 3,
		18, 9, 0, 222, 223, 3, 32, 16, 0, 223, 17, 1, 0, 0, 0, 224, 225, 5, 21,
		0, 0, 225, 226, 3, 20, 10, 0, 226, 227, 5, 22, 0, 0, 227, 228, 3, 24, 12,
		0, 228, 19, 1, 0, 0, 0, 229, 230, 5, 26, 0, 0, 230, 233, 5, 49, 0, 0, 231,
		233, 3, 22, 11, 0, 232, 229, 1, 0, 0, 0, 232, 231, 1, 0, 0, 0, 233, 21,
		1, 0, 0, 0, 234, 235, 6, 11, -1, 0, 235, 236, 5, 86, 0, 0, 236, 249, 3,
		22, 11, 6, 237, 238, 5, 70, 0, 0, 238, 239, 3, 22, 11, 0, 239, 240, 5,
		71, 0, 0, 240, 249, 1, 0, 0, 0, 241, 242, 5, 49, 0, 0, 242, 249, 3, 124,
		62, 0, 243, 244, 5, 29, 0, 0, 244, 249, 3, 124, 62, 0, 245, 246, 5, 49,
		0, 0, 246, 247, 5, 24, 0, 0, 247, 249, 3, 124, 62, 0, 248, 234, 1, 0, 0,
		0, 248, 237, 1, 0, 0, 0, 248, 241, 1, 0, 0, 0, 248, 243, 1, 0, 0, 0, 248,
		245, 1, 0, 0, 0, 249, 255, 1, 0, 0, 0, 250, 251, 10, 4, 0, 0, 251, 252,
		7, 1, 0, 0, 252, 254, 3, 22, 11, 5, 253, 250, 1, 0, 0, 0, 254, 257, 1,
		0, 0, 0, 255, 253, 1, 0, 0, 0, 255, 256, 1, 0, 0, 0, 256, 23, 1, 0, 0,
		0, 257, 255, 1, 0, 0, 0, 258, 259, 5, 26, 0, 0, 259, 265, 5, 14, 0, 0,
		260, 262, 3, 132, 66, 0, 261, 263, 3, 26, 13, 0, 262, 261, 1, 0, 0, 0,
		262, 263, 1, 0, 0, 0, 263, 265, 1, 0, 0, 0, 264, 258, 1, 0, 0, 0, 264,
		260, 1, 0, 0, 0, 265, 25, 1, 0, 0, 0, 266, 267, 5, 23, 0, 0, 267, 269,
		5, 70, 0, 0, 268, 270, 3, 30, 15, 0, 269, 268, 1, 0, 0, 0, 269, 270, 1,
		0, 0, 0, 270, 271, 1, 0, 0, 0, 271, 273, 5, 71, 0, 0, 272, 274, 3, 28,
		14, 0, 273, 272, 1, 0, 0, 0, 273, 274, 1, 0, 0, 0, 274, 27, 1, 0, 0, 0,
		275, 279, 5, 72, 0, 0, 276, 278, 3, 4, 2, 0, 277, 276, 1, 0, 0, 0, 278,
		281, 1, 0, 0, 0, 279, 277, 1, 0, 0, 0, 279, 280, 1, 0, 0, 0, 280, 282,
		1, 0, 0, 0, 281, 279, 1, 0, 0, 0, 282, 283, 5, 73, 0, 0, 283, 29, 1, 0,
		0, 0, 284, 289, 5, 69, 0, 0, 285, 286, 5, 77, 0, 0, 286, 288, 5, 69, 0,
		0, 287, 285, 1, 0, 0, 0, 288, 291, 1, 0, 0, 0, 289, 287, 1, 0, 0, 0, 289,
		290, 1, 0, 0, 0, 290, 31, 1, 0, 0, 0, 291, 289, 1, 0, 0, 0, 292, 293, 5,
		25, 0, 0, 293, 294, 5, 70, 0, 0, 294, 295, 5, 69, 0, 0, 295, 296, 5, 71,
		0, 0, 296, 297, 3, 34, 17, 0, 297, 33, 1, 0, 0, 0, 298, 302, 5, 72, 0,
		0, 299, 301, 3, 2, 1, 0, 300, 299, 1, 0, 0, 0, 301, 304, 1, 0, 0, 0, 302,
		300, 1, 0, 0, 0, 302, 303, 1, 0, 0, 0, 303, 305, 1, 0, 0, 0, 304, 302,
		1, 0, 0, 0, 305, 306, 5, 73, 0, 0, 306, 35, 1, 0, 0, 0, 307, 308, 5, 17,
		0, 0, 308, 309, 7, 2, 0, 0, 309, 310, 7, 3, 0, 0, 310, 311, 5, 41, 0, 0,
		311, 312, 3, 124, 62, 0, 312, 313, 5, 40, 0, 0, 313, 316, 3, 124, 62, 0,
		314, 315, 5, 29, 0, 0, 315, 317, 3, 124, 62, 0, 316, 314, 1, 0, 0, 0, 316,
		317, 1, 0, 0, 0, 317, 318, 1, 0, 0, 0, 318, 319, 5, 43, 0, 0, 319, 322,
		3, 124, 62, 0, 320, 321, 5, 3, 0, 0, 321, 323, 3, 124, 62, 0, 322, 320,
		1, 0, 0, 0, 322, 323, 1, 0, 0, 0, 323, 326, 1, 0, 0, 0, 324, 325, 5, 4,
		0, 0, 325, 327, 3, 124, 62, 0, 326, 324, 1, 0, 0, 0, 326, 327, 1, 0, 0,
		0, 327, 37, 1, 0, 0, 0, 328, 329, 5, 34, 0, 0, 329, 330, 5, 35, 0, 0, 330,
		331, 3, 124, 62, 0, 331, 332, 5, 36, 0, 0, 332, 333, 3, 124, 62, 0, 333,
		39, 1, 0, 0, 0, 334, 335, 5, 31, 0, 0, 335, 336, 3, 124, 62, 0, 336, 337,
		5, 36, 0, 0, 337, 338, 3, 124, 62, 0, 338, 41, 1, 0, 0, 0, 339, 340, 5,
		32, 0, 0, 340, 341, 3, 124, 62, 0, 341, 342, 5, 33, 0, 0, 342, 343, 3,
		124, 62, 0, 343, 43, 1, 0, 0, 0, 344, 345, 5, 37, 0, 0, 345, 346, 3, 124,
		62, 0, 346, 347, 5, 36, 0, 0, 347, 348, 3, 124, 62, 0, 348, 349, 5, 38,
		0, 0, 349, 350, 3, 124, 62, 0, 350, 45, 1, 0, 0, 0, 351, 352, 5, 39, 0,
		0, 352, 353, 3, 124, 62, 0, 353, 354, 5, 33, 0, 0, 354, 355, 3, 124, 62,
		0, 355, 47, 1, 0, 0, 0, 356, 357, 5, 30, 0, 0, 357, 358, 3, 124, 62, 0,
		358, 49, 1, 0, 0, 0, 359, 361, 5, 18, 0, 0, 360, 362, 5, 19, 0, 0, 361,
		360, 1, 0, 0, 0, 361, 362, 1, 0, 0, 0, 362, 363, 1, 0, 0, 0, 363, 364,
		3, 52, 26, 0, 364, 365, 3, 124, 62, 0, 365, 51, 1, 0, 0, 0, 366, 371, 5,
		10, 0, 0, 367, 371, 5, 42, 0, 0, 368, 371, 5, 41, 0, 0, 369, 371, 5, 14,
		0, 0, 370, 366, 1, 0, 0, 0, 370, 367, 1, 0, 0, 0, 370, 368, 1, 0, 0, 0,
		370, 369, 1, 0, 0, 0, 371, 53, 1, 0, 0, 0, 372, 382, 5, 60, 0, 0, 373,
		383, 3, 56, 28, 0, 374, 378, 5, 70, 0, 0, 375, 377, 3, 56, 28, 0, 376,
		375, 1, 0, 0, 0, 377, 380, 1, 0, 0, 0, 378, 376, 1, 0, 0, 0, 378, 379,
		1, 0, 0, 0, 379, 381, 1, 0, 0, 0, 380, 378, 1, 0, 0, 0, 381, 383, 5, 71,
		0, 0, 382, 373, 1, 0, 0, 0, 382, 374, 1, 0, 0, 0, 383, 388, 1, 0, 0, 0,
		384, 385, 5, 69, 0, 0, 385, 386, 5, 81, 0, 0, 386, 388, 3, 124, 62, 0,
		387, 372, 1, 0, 0, 0, 387, 384, 1, 0, 0, 0, 388, 55, 1, 0, 0, 0, 389, 390,
		5, 69, 0, 0, 390, 391, 5, 76, 0, 0, 391, 392, 3, 124, 62, 0, 392, 57, 1,
		0, 0, 0, 393, 395, 5, 69, 0, 0, 394, 396, 5, 87, 0, 0, 395, 394, 1, 0,
		0, 0, 395, 396, 1, 0, 0, 0, 396, 397, 1, 0, 0, 0, 397, 398, 5, 76, 0, 0,
		398, 399, 3, 124, 62, 0, 399, 59, 1, 0, 0, 0, 400, 401, 3, 70, 35, 0, 401,
		402, 3, 8, 4, 0, 402, 61, 1, 0, 0, 0, 403, 404, 3, 72, 36, 0, 404, 405,
		3, 100, 50, 0, 405, 63, 1, 0, 0, 0, 406, 408, 3, 74, 37, 0, 407, 409, 3,
		100, 50, 0, 408, 407, 1, 0, 0, 0, 408, 409, 1, 0, 0, 0, 409, 65, 1, 0,
		0, 0, 410, 411, 3, 76, 38, 0, 411, 412, 3, 8, 4, 0, 412, 67, 1, 0, 0, 0,
		413, 414, 3, 78, 39, 0, 414, 415, 3, 100, 50, 0, 415, 69, 1, 0, 0, 0, 416,
		418, 3, 80, 40, 0, 417, 416, 1, 0, 0, 0, 418, 421, 1, 0, 0, 0, 419, 417,
		1, 0, 0, 0, 419, 420, 1, 0, 0, 0, 420, 422, 1, 0, 0, 0, 421, 419, 1, 0,
		0, 0, 422, 423, 5, 5, 0, 0, 423, 424, 5, 69, 0, 0, 424, 425, 5, 70, 0,
		0, 425, 426, 3, 88, 44, 0, 426, 428, 5, 71, 0, 0, 427, 429, 3, 118, 59,
		0, 428, 427, 1, 0, 0, 0, 428, 429, 1, 0, 0, 0, 429, 71, 1, 0, 0, 0, 430,
		432, 3, 80, 40, 0, 431, 430, 1, 0, 0, 0, 432, 435, 1, 0, 0, 0, 433, 431,
		1, 0, 0, 0, 433, 434, 1, 0, 0, 0, 434, 436, 1, 0, 0, 0, 435, 433, 1, 0,
		0, 0, 436, 437, 5, 15, 0, 0, 437, 438, 5, 69, 0, 0, 438, 439, 5, 70, 0,
		0, 439, 440, 3, 88, 44, 0, 440, 442, 5, 71, 0, 0, 441, 443, 3, 118, 59,
		0, 442, 441, 1, 0, 0, 0, 442, 443, 1, 0, 0, 0, 443, 73, 1, 0, 0, 0, 444,
		446, 3, 80, 40, 0, 445, 444, 1, 0, 0, 0, 446, 449, 1, 0, 0, 0, 447, 445,
		1, 0, 0, 0, 447, 448, 1, 0, 0, 0, 448, 450, 1, 0, 0, 0, 449, 447, 1, 0,
		0, 0, 450, 451, 5, 6, 0, 0, 451, 452, 5, 69, 0, 0, 452, 453, 5, 70, 0,
		0, 453, 454, 3, 88, 44, 0, 454, 456, 5, 71, 0, 0, 455, 457, 3, 118, 59,
		0, 456, 455, 1, 0, 0, 0, 456, 457, 1, 0, 0, 0, 457, 75, 1, 0, 0, 0, 458,
		459, 5, 12, 0, 0, 459, 460, 5, 69, 0, 0, 460, 461, 5, 70, 0, 0, 461, 462,
		3, 92, 46, 0, 462, 464, 5, 71, 0, 0, 463, 465, 3, 118, 59, 0, 464, 463,
		1, 0, 0, 0, 464, 465, 1, 0, 0, 0, 465, 77, 1, 0, 0, 0, 466, 467, 5, 13,
		0, 0, 467, 468, 5, 69, 0, 0, 468, 469, 5, 70, 0, 0, 469, 470, 3, 92, 46,
		0, 470, 472, 5, 71, 0, 0, 471, 473, 3, 118, 59, 0, 472, 471, 1, 0, 0, 0,
		472, 473, 1, 0, 0, 0, 473, 79, 1, 0, 0, 0, 474, 477, 3, 82, 41, 0, 475,
		477, 3, 86, 43, 0, 476, 474, 1, 0, 0, 0, 476, 475, 1, 0, 0, 0, 477, 81,
		1, 0, 0, 0, 478, 479, 5, 9, 0, 0, 479, 488, 5, 70, 0, 0, 480, 485, 3, 84,
		42, 0, 481, 482, 5, 77, 0, 0, 482, 484, 3, 84, 42, 0, 483, 481, 1, 0, 0,
		0, 484, 487, 1, 0, 0, 0, 485, 483, 1, 0, 0, 0, 485, 486, 1, 0, 0, 0, 486,
		489, 1, 0, 0, 0, 487, 485, 1, 0, 0, 0, 488, 480, 1, 0, 0, 0, 488, 489,
		1, 0, 0, 0, 489, 490, 1, 0, 0, 0, 490, 491, 5, 71, 0, 0, 491, 83, 1, 0,
		0, 0, 492, 494, 3, 118, 59, 0, 493, 492, 1, 0, 0, 0, 493, 494, 1, 0, 0,
		0, 494, 495, 1, 0, 0, 0, 495, 497, 5, 69, 0, 0, 496, 498, 5, 16, 0, 0,
		497, 496, 1, 0, 0, 0, 497, 498, 1, 0, 0, 0, 498, 85, 1, 0, 0, 0, 499, 500,
		5, 8, 0, 0, 500, 501, 5, 70, 0, 0, 501, 502, 3, 100, 50, 0, 502, 503, 5,
		71, 0, 0, 503, 87, 1, 0, 0, 0, 504, 509, 3, 90, 45, 0, 505, 506, 5, 77,
		0, 0, 506, 508, 3, 90, 45, 0, 507, 505, 1, 0, 0, 0, 508, 511, 1, 0, 0,
		0, 509, 507, 1, 0, 0, 0, 509, 510, 1, 0, 0, 0, 510, 513, 1, 0, 0, 0, 511,
		509, 1, 0, 0, 0, 512, 504, 1, 0, 0, 0, 512, 513, 1, 0, 0, 0, 513, 89, 1,
		0, 0, 0, 514, 516, 5, 7, 0, 0, 515, 514, 1, 0, 0, 0, 515, 516, 1, 0, 0,
		0, 516, 517, 1, 0, 0, 0, 517, 518, 3, 118, 59, 0, 518, 520, 5, 69, 0, 0,
		519, 521, 5, 16, 0, 0, 520, 519, 1, 0, 0, 0, 520, 521, 1, 0, 0, 0, 521,
		91, 1, 0, 0, 0, 522, 527, 3, 94, 47, 0, 523, 524, 5, 77, 0, 0, 524, 526,
		3, 94, 47, 0, 525, 523, 1, 0, 0, 0, 526, 529, 1, 0, 0, 0, 527, 525, 1,
		0, 0, 0, 527, 528, 1, 0, 0, 0, 528, 531, 1, 0, 0, 0, 529, 527, 1, 0, 0,
		0, 530, 522, 1, 0, 0, 0, 530, 531, 1, 0, 0, 0, 531, 93, 1, 0, 0, 0, 532,
		533, 3, 118, 59, 0, 533, 535, 5, 69, 0, 0, 534, 536, 5, 16, 0, 0, 535,
		534, 1, 0, 0, 0, 535, 536, 1, 0, 0, 0, 536, 95, 1, 0, 0, 0, 537, 539, 5,
		59, 0, 0, 538, 540, 3, 124, 62, 0, 539, 538, 1, 0, 0, 0, 539, 540, 1, 0,
		0, 0, 540, 97, 1, 0, 0, 0, 541, 542, 5, 11, 0, 0, 542, 543, 3, 124, 62,
		0, 543, 544, 5, 23, 0, 0, 544, 545, 3, 124, 62, 0, 545, 99, 1, 0, 0, 0,
		546, 550, 5, 72, 0, 0, 547, 549, 3, 4, 2, 0, 548, 547, 1, 0, 0, 0, 549,
		552, 1, 0, 0, 0, 550, 548, 1, 0, 0, 0, 550, 551, 1, 0, 0, 0, 551, 553,
		1, 0, 0, 0, 552, 550, 1, 0, 0, 0, 553, 554, 5, 73, 0, 0, 554, 101, 1, 0,
		0, 0, 555, 564, 5, 74, 0, 0, 556, 561, 5, 69, 0, 0, 557, 558, 5, 77, 0,
		0, 558, 560, 5, 69, 0, 0, 559, 557, 1, 0, 0, 0, 560, 563, 1, 0, 0, 0, 561,
		559, 1, 0, 0, 0, 561, 562, 1, 0, 0, 0, 562, 565, 1, 0, 0, 0, 563, 561,
		1, 0, 0, 0, 564, 556, 1, 0, 0, 0, 564, 565, 1, 0, 0, 0, 565, 566, 1, 0,
		0, 0, 566, 567, 5, 75, 0, 0, 567, 103, 1, 0, 0, 0, 568, 569, 3, 148, 74,
		0, 569, 105, 1, 0, 0, 0, 570, 571, 5, 58, 0, 0, 571, 574, 5, 69, 0, 0,
		572, 573, 5, 77, 0, 0, 573, 575, 5, 69, 0, 0, 574, 572, 1, 0, 0, 0, 574,
		575, 1, 0, 0, 0, 575, 576, 1, 0, 0, 0, 576, 577, 5, 24, 0, 0, 577, 578,
		3, 124, 62, 0, 578, 579, 3, 8, 4, 0, 579, 107, 1, 0, 0, 0, 580, 581, 5,
		50, 0, 0, 581, 109, 1, 0, 0, 0, 582, 583, 5, 57, 0, 0, 583, 111, 1, 0,
		0, 0, 584, 585, 5, 55, 0, 0, 585, 586, 3, 124, 62, 0, 586, 590, 3, 8, 4,
		0, 587, 589, 3, 114, 57, 0, 588, 587, 1, 0, 0, 0, 589, 592, 1, 0, 0, 0,
		590, 588, 1, 0, 0, 0, 590, 591, 1, 0, 0, 0, 591, 594, 1, 0, 0, 0, 592,
		590, 1, 0, 0, 0, 593, 595, 3, 116, 58, 0, 594, 593, 1, 0, 0, 0, 594, 595,
		1, 0, 0, 0, 595, 113, 1, 0, 0, 0, 596, 597, 5, 53, 0, 0, 597, 598, 5, 55,
		0, 0, 598, 599, 3, 124, 62, 0, 599, 600, 3, 8, 4, 0, 600, 115, 1, 0, 0,
		0, 601, 602, 5, 53, 0, 0, 602, 603, 3, 8, 4, 0, 603, 117, 1, 0, 0, 0, 604,
		611, 5, 61, 0, 0, 605, 611, 5, 62, 0, 0, 606, 611, 5, 65, 0, 0, 607, 611,
		3, 122, 61, 0, 608, 611, 3, 120, 60, 0, 609, 611, 5, 26, 0, 0, 610, 604,
		1, 0, 0, 0, 610, 605, 1, 0, 0, 0, 610, 606, 1, 0, 0, 0, 610, 607, 1, 0,
		0, 0, 610, 608, 1, 0, 0, 0, 610, 609, 1, 0, 0, 0, 611, 119, 1, 0, 0, 0,
		612, 613, 5, 52, 0, 0, 613, 614, 5, 74, 0, 0, 614, 615, 3, 118, 59, 0,
		615, 616, 5, 75, 0, 0, 616, 617, 3, 118, 59, 0, 617, 121, 1, 0, 0, 0, 618,
		619, 5, 74, 0, 0, 619, 620, 5, 75, 0, 0, 620, 621, 3, 118, 59, 0, 621,
		123, 1, 0, 0, 0, 622, 623, 6, 62, -1, 0, 623, 633, 3, 148, 74, 0, 624,
		633, 3, 144, 72, 0, 625, 633, 3, 128, 64, 0, 626, 627, 5, 70, 0, 0, 627,
		628, 3, 124, 62, 0, 628, 629, 5, 71, 0, 0, 629, 633, 1, 0, 0, 0, 630, 631,
		5, 86, 0, 0, 631, 633, 3, 124, 62, 5, 632, 622, 1, 0, 0, 0, 632, 624, 1,
		0, 0, 0, 632, 625, 1, 0, 0, 0, 632, 626, 1, 0, 0, 0, 632, 630, 1, 0, 0,
		0, 633, 650, 1, 0, 0, 0, 634, 635, 10, 4, 0, 0, 635, 636, 5, 87, 0, 0,
		636, 649, 3, 124, 62, 5, 637, 638, 10, 3, 0, 0, 638, 639, 7, 4, 0, 0, 639,
		649, 3, 124, 62, 4, 640, 641, 10, 2, 0, 0, 641, 642, 5, 83, 0, 0, 642,
		649, 3, 124, 62, 3, 643, 644, 10, 1, 0, 0, 644, 645, 5, 82, 0, 0, 645,
		649, 3, 124, 62, 2, 646, 647, 10, 6, 0, 0, 647, 649, 3, 146, 73, 0, 648,
		634, 1, 0, 0, 0, 648, 637, 1, 0, 0, 0, 648, 640, 1, 0, 0, 0, 648, 643,
		1, 0, 0, 0, 648, 646, 1, 0, 0, 0, 649, 652, 1, 0, 0, 0, 650, 648, 1, 0,
		0, 0, 650, 651, 1, 0, 0, 0, 651, 125, 1, 0, 0, 0, 652, 650, 1, 0, 0, 0,
		653, 658, 3, 124, 62, 0, 654, 655, 5, 77, 0, 0, 655, 657, 3, 124, 62, 0,
		656, 654, 1, 0, 0, 0, 657, 660, 1, 0, 0, 0, 658, 656, 1, 0, 0, 0, 658,
		659, 1, 0, 0, 0, 659, 127, 1, 0, 0, 0, 660, 658, 1, 0, 0, 0, 661, 667,
		3, 132, 66, 0, 662, 667, 3, 130, 65, 0, 663, 667, 3, 134, 67, 0, 664, 667,
		3, 136, 68, 0, 665, 667, 3, 140, 70, 0, 666, 661, 1, 0, 0, 0, 666, 662,
		1, 0, 0, 0, 666, 663, 1, 0, 0, 0, 666, 664, 1, 0, 0, 0, 666, 665, 1, 0,
		0, 0, 667, 129, 1, 0, 0, 0, 668, 669, 5, 89, 0, 0, 669, 131, 1, 0, 0, 0,
		670, 671, 5, 88, 0, 0, 671, 133, 1, 0, 0, 0, 672, 673, 7, 5, 0, 0, 673,
		135, 1, 0, 0, 0, 674, 676, 5, 74, 0, 0, 675, 677, 3, 126, 63, 0, 676, 675,
		1, 0, 0, 0, 676, 677, 1, 0, 0, 0, 677, 678, 1, 0, 0, 0, 678, 679, 5, 75,
		0, 0, 679, 137, 1, 0, 0, 0, 680, 689, 5, 74, 0, 0, 681, 686, 3, 132, 66,
		0, 682, 683, 5, 77, 0, 0, 683, 685, 3, 132, 66, 0, 684, 682, 1, 0, 0, 0,
		685, 688, 1, 0, 0, 0, 686, 684, 1, 0, 0, 0, 686, 687, 1, 0, 0, 0, 687,
		690, 1, 0, 0, 0, 688, 686, 1, 0, 0, 0, 689, 681, 1, 0, 0, 0, 689, 690,
		1, 0, 0, 0, 690, 691, 1, 0, 0, 0, 691, 692, 5, 75, 0, 0, 692, 139, 1, 0,
		0, 0, 693, 702, 5, 72, 0, 0, 694, 699, 3, 142, 71, 0, 695, 696, 5, 77,
		0, 0, 696, 698, 3, 142, 71, 0, 697, 695, 1, 0, 0, 0, 698, 701, 1, 0, 0,
		0, 699, 697, 1, 0, 0, 0, 699, 700, 1, 0, 0, 0, 700, 703, 1, 0, 0, 0, 701,
		699, 1, 0, 0, 0, 702, 694, 1, 0, 0, 0, 702, 703, 1, 0, 0, 0, 703, 704,
		1, 0, 0, 0, 704, 705, 5, 73, 0, 0, 705, 141, 1, 0, 0, 0, 706, 707, 3, 124,
		62, 0, 707, 708, 5, 79, 0, 0, 708, 709, 3, 124, 62, 0, 709, 143, 1, 0,
		0, 0, 710, 711, 5, 69, 0, 0, 711, 145, 1, 0, 0, 0, 712, 713, 5, 74, 0,
		0, 713, 714, 3, 124, 62, 0, 714, 715, 5, 75, 0, 0, 715, 719, 1, 0, 0, 0,
		716, 717, 5, 80, 0, 0, 717, 719, 3, 154, 77, 0, 718, 712, 1, 0, 0, 0, 718,
		716, 1, 0, 0, 0, 719, 147, 1, 0, 0, 0, 720, 721, 5, 69, 0, 0, 721, 722,
		3, 150, 75, 0, 722, 149, 1, 0, 0, 0, 723, 732, 5, 70, 0, 0, 724, 729, 3,
		152, 76, 0, 725, 726, 5, 77, 0, 0, 726, 728, 3, 152, 76, 0, 727, 725, 1,
		0, 0, 0, 728, 731, 1, 0, 0, 0, 729, 727, 1, 0, 0, 0, 729, 730, 1, 0, 0,
		0, 730, 733, 1, 0, 0, 0, 731, 729, 1, 0, 0, 0, 732, 724, 1, 0, 0, 0, 732,
		733, 1, 0, 0, 0, 733, 734, 1, 0, 0, 0, 734, 735, 5, 71, 0, 0, 735, 151,
		1, 0, 0, 0, 736, 737, 5, 69, 0, 0, 737, 738, 5, 76, 0, 0, 738, 739, 3,
		124, 62, 0, 739, 153, 1, 0, 0, 0, 740, 741, 7, 6, 0, 0, 741, 155, 1, 0,
		0, 0, 66, 159, 166, 178, 195, 201, 232, 248, 255, 262, 264, 269, 273, 279,
		289, 302, 316, 322, 326, 361, 370, 378, 382, 387, 395, 408, 419, 428, 433,
		442, 447, 456, 464, 472, 476, 485, 488, 493, 497, 509, 512, 515, 520, 527,
		530, 535, 539, 550, 561, 564, 574, 590, 594, 610, 632, 648, 650, 658, 666,
		676, 686, 689, 699, 702, 718, 729, 732,
	}
	deserializer := antlr.NewATNDeserializer(nil)
	staticData.atn = deserializer.Deserialize(staticData.serializedATN)
	atn := staticData.atn
	staticData.decisionToDFA = make([]*antlr.DFA, len(atn.DecisionToState))
	decisionToDFA := staticData.decisionToDFA
	for index, state := range atn.DecisionToState {
		decisionToDFA[index] = antlr.NewDFA(state, index)
	}
}

// PMLParserInit initializes any static state used to implement PMLParser. By default the
// static state used to implement the parser is lazily initialized during the first call to
// NewPMLParser(). You can call this function if you wish to initialize the static state ahead
// of time.
func PMLParserInit() {
	staticData := &PMLParserParserStaticData
	staticData.once.Do(pmlparserParserInit)
}

// NewPMLParser produces a new parser instance for the optional input antlr.TokenStream.
func NewPMLParser(input antlr.TokenStream) *PMLParser {
	PMLParserInit()
	this := new(PMLParser)
	this.BaseParser = antlr.NewBaseParser(input)
	staticData := &PMLParserParserStaticData
	this.Interpreter = antlr.NewParserATNSimulator(this, staticData.atn, staticData.decisionToDFA, staticData.PredictionContextCache)
	this.RuleNames = staticData.RuleNames
	this.LiteralNames = staticData.LiteralNames
	this.SymbolicNames = staticData.SymbolicNames
	this.GrammarFileName = "PMLParser.g4"

	return this
}

// PMLParser tokens.
const (
	PMLParserEOF                        = antlr.TokenEOF
	PMLParserDISJ                       = 1
	PMLParserCONJ                       = 2
	PMLParserINCLUDE                    = 3
	PMLParserEXCLUDE                    = 4
	PMLParserADMIN_OP                   = 5
	PMLParserRESOURCE_OP                = 6
	PMLParserNODE_ARG                   = 7
	PMLParserREQ_CAP                    = 8
	PMLParserEVENT_CTX                  = 9
	PMLParserNODE                       = 10
	PMLParserREQUIRE                    = 11
	PMLParserROUTINE                    = 12
	PMLParserFUNCTION                   = 13
	PMLParserOPERATION                  = 14
	PMLParserQUERY                      = 15
	PMLParserOPTIONAL_PARAM             = 16
	PMLParserCREATE                     = 17
	PMLParserDELETE                     = 18
	PMLParserIF_EXISTS                  = 19
	PMLParserRULE                       = 20
	PMLParserWHEN                       = 21
	PMLParserPERFORMS                   = 22
	PMLParserON                         = 23
	PMLParserIN                         = 24
	PMLParserDO                         = 25
	PMLParserANY                        = 26
	PMLParserINTERSECTION               = 27
	PMLParserUNION                      = 28
	PMLParserPROCESS                    = 29
	PMLParserSET_RESOURCE_ACCESS_RIGHTS = 30
	PMLParserASSIGN                     = 31
	PMLParserDEASSIGN                   = 32
	PMLParserFROM                       = 33
	PMLParserSET_PROPERTIES             = 34
	PMLParserOF                         = 35
	PMLParserTO                         = 36
	PMLParserASSOCIATE                  = 37
	PMLParserWITH                       = 38
	PMLParserDISSOCIATE                 = 39
	PMLParserDENY                       = 40
	PMLParserPROHIBITION                = 41
	PMLParserOBLIGATION                 = 42
	PMLParserARSET                      = 43
	PMLParserPC                         = 44
	PMLParserOA                         = 45
	PMLParserUA                         = 46
	PMLParserU                          = 47
	PMLParserO                          = 48
	PMLParserUSER                       = 49
	PMLParserBREAK                      = 50
	PMLParserDEFAULT                    = 51
	PMLParserMAP                        = 52
	PMLParserELSE                       = 53
	PMLParserCONST                      = 54
	PMLParserIF                         = 55
	PMLParserRANGE                      = 56
	PMLParserCONTINUE                   = 57
	PMLParserFOREACH                    = 58
	PMLParserRETURN                     = 59
	PMLParserVAR                        = 60
	PMLParserSTRING_TYPE                = 61
	PMLParserBOOL_TYPE                  = 62
	PMLParserVOID_TYPE                  = 63
	PMLParserARRAY_TYPE                 = 64
	PMLParserINT64_TYPE                 = 65
	PMLParserNIL_LIT                    = 66
	PMLParserTRUE                       = 67
	PMLParserFALSE                      = 68
	PMLParserID                         = 69
	PMLParserOPEN_PAREN                 = 70
	PMLParserCLOSE_PAREN                = 71
	PMLParserOPEN_CURLY                 = 72
	PMLParserCLOSE_CURLY                = 73
	PMLParserOPEN_BRACKET               = 74
	PMLParserCLOSE_BRACKET              = 75
	PMLParserASSIGN_EQUALS              = 76
	PMLParserCOMMA                      = 77
	PMLParserSEMI                       = 78
	PMLParserCOLON                      = 79
	PMLParserDOT                        = 80
	PMLParserDECLARE_ASSIGN             = 81
	PMLParserLOGICAL_OR                 = 82
	PMLParserLOGICAL_AND                = 83
	PMLParserEQUALS                     = 84
	PMLParserNOT_EQUALS                 = 85
	PMLParserEXCLAMATION                = 86
	PMLParserPLUS                       = 87
	PMLParserDOUBLE_QUOTE_STRING        = 88
	PMLParserINT64_DECIMAL              = 89
	PMLParserWS                         = 90
	PMLParserCOMMENT                    = 91
	PMLParserLINE_COMMENT               = 92
)

// PMLParser rules.
const (
	PMLParserRULE_pml                              = 0
	PMLParserRULE_statement                        = 1
	PMLParserRULE_basicStatement                   = 2
	PMLParserRULE_adminOperationStatement          = 3
	PMLParserRULE_statementBlock                   = 4
	PMLParserRULE_createPolicyStatement            = 5
	PMLParserRULE_createNonPCStatement             = 6
	PMLParserRULE_nonPCNodeType                    = 7
	PMLParserRULE_createObligationStatement        = 8
	PMLParserRULE_eventPattern                     = 9
	PMLParserRULE_subjectPattern                   = 10
	PMLParserRULE_subjectPatternExpression         = 11
	PMLParserRULE_operationPattern                 = 12
	PMLParserRULE_onPattern                        = 13
	PMLParserRULE_onPatternBlock                   = 14
	PMLParserRULE_argNames                         = 15
	PMLParserRULE_response                         = 16
	PMLParserRULE_responseBlock                    = 17
	PMLParserRULE_createProhibitionStatement       = 18
	PMLParserRULE_setNodePropertiesStatement       = 19
	PMLParserRULE_assignStatement                  = 20
	PMLParserRULE_deassignStatement                = 21
	PMLParserRULE_associateStatement               = 22
	PMLParserRULE_dissociateStatement              = 23
	PMLParserRULE_setResourceAccessRightsStatement = 24
	PMLParserRULE_deleteStatement                  = 25
	PMLParserRULE_deleteType                       = 26
	PMLParserRULE_variableDeclarationStatement     = 27
	PMLParserRULE_varSpec                          = 28
	PMLParserRULE_variableAssignmentStatement      = 29
	PMLParserRULE_adminOpDefinitionStatement       = 30
	PMLParserRULE_queryOpDefinitionStatement       = 31
	PMLParserRULE_resourceOpDefinitionStatement    = 32
	PMLParserRULE_routineDefinitionStatement       = 33
	PMLParserRULE_functionDefinitionStatement      = 34
	PMLParserRULE_adminOpSignature                 = 35
	PMLParserRULE_queryOpSignature                 = 36
	PMLParserRULE_resourceOpSignature              = 37
	PMLParserRULE_routineSignature                 = 38
	PMLParserRULE_functionSignature                = 39
	PMLParserRULE_annotations                      = 40
	PMLParserRULE_eventCtxArgs                     = 41
	PMLParserRULE_eventCtxArg                      = 42
	PMLParserRULE_reqCap                           = 43
	PMLParserRULE_operationFormalParamList         = 44
	PMLParserRULE_operationFormalParam             = 45
	PMLParserRULE_formalParamList                  = 46
	PMLParserRULE_formalParam                      = 47
	PMLParserRULE_returnStatement                  = 48
	PMLParserRULE_requireStatement                 = 49
	PMLParserRULE_basicStatementBlock              = 50
	PMLParserRULE_idArr                            = 51
	PMLParserRULE_operationInvokeStatement         = 52
	PMLParserRULE_foreachStatement                 = 53
	PMLParserRULE_breakStatement                   = 54
	PMLParserRULE_continueStatement                = 55
	PMLParserRULE_ifStatement                      = 56
	PMLParserRULE_elseIfStatement                  = 57
	PMLParserRULE_elseStatement                    = 58
	PMLParserRULE_variableType                     = 59
	PMLParserRULE_mapType                          = 60
	PMLParserRULE_arrayType                        = 61
	PMLParserRULE_expression                       = 62
	PMLParserRULE_expressionList                   = 63
	PMLParserRULE_literal                          = 64
	PMLParserRULE_int64Lit                         = 65
	PMLParserRULE_stringLit                        = 66
	PMLParserRULE_boolLit                          = 67
	PMLParserRULE_arrayLit                         = 68
	PMLParserRULE_stringArrayLit                   = 69
	PMLParserRULE_mapLit                           = 70
	PMLParserRULE_element                          = 71
	PMLParserRULE_variableReference                = 72
	PMLParserRULE_index                            = 73
	PMLParserRULE_operationInvoke                  = 74
	PMLParserRULE_operationInvokeArgs              = 75
	PMLParserRULE_operationInvokeArg               = 76
	PMLParserRULE_idIndex                          = 77
)

// IPmlContext is an interface to support dynamic dispatch.
type IPmlContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	EOF() antlr.TerminalNode
	AllStatement() []IStatementContext
	Statement(i int) IStatementContext

	// IsPmlContext differentiates from other interfaces.
	IsPmlContext()
}

type PmlContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyPmlContext() *PmlContext {
	var p = new(PmlContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_pml
	return p
}

func InitEmptyPmlContext(p *PmlContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_pml
}

func (*PmlContext) IsPmlContext() {}

func NewPmlContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *PmlContext {
	var p = new(PmlContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_pml

	return p
}

func (s *PmlContext) GetParser() antlr.Parser { return s.parser }

func (s *PmlContext) EOF() antlr.TerminalNode {
	return s.GetToken(PMLParserEOF, 0)
}

func (s *PmlContext) AllStatement() []IStatementContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IStatementContext); ok {
			len++
		}
	}

	tst := make([]IStatementContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IStatementContext); ok {
			tst[i] = t.(IStatementContext)
			i++
		}
	}

	return tst
}

func (s *PmlContext) Statement(i int) IStatementContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IStatementContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IStatementContext)
}

func (s *PmlContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PmlContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *PmlContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterPml(s)
	}
}

func (s *PmlContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitPml(s)
	}
}

func (s *PmlContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitPml(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) Pml() (localctx IPmlContext) {
	localctx = NewPmlContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 0, PMLParserRULE_pml)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(159)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for ((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&2198883229954915168) != 0) || _la == PMLParserID {
		{
			p.SetState(156)
			p.Statement()
		}

		p.SetState(161)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(162)
		p.Match(PMLParserEOF)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IStatementContext is an interface to support dynamic dispatch.
type IStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	BasicStatement() IBasicStatementContext
	AdminOperationStatement() IAdminOperationStatementContext

	// IsStatementContext differentiates from other interfaces.
	IsStatementContext()
}

type StatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyStatementContext() *StatementContext {
	var p = new(StatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_statement
	return p
}

func InitEmptyStatementContext(p *StatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_statement
}

func (*StatementContext) IsStatementContext() {}

func NewStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *StatementContext {
	var p = new(StatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_statement

	return p
}

func (s *StatementContext) GetParser() antlr.Parser { return s.parser }

func (s *StatementContext) BasicStatement() IBasicStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBasicStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBasicStatementContext)
}

func (s *StatementContext) AdminOperationStatement() IAdminOperationStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IAdminOperationStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IAdminOperationStatementContext)
}

func (s *StatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *StatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *StatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterStatement(s)
	}
}

func (s *StatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitStatement(s)
	}
}

func (s *StatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) Statement() (localctx IStatementContext) {
	localctx = NewStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 2, PMLParserRULE_statement)
	p.SetState(166)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case PMLParserREQUIRE, PMLParserFUNCTION, PMLParserBREAK, PMLParserIF, PMLParserCONTINUE, PMLParserFOREACH, PMLParserRETURN, PMLParserVAR, PMLParserID:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(164)
			p.BasicStatement()
		}

	case PMLParserADMIN_OP, PMLParserRESOURCE_OP, PMLParserREQ_CAP, PMLParserEVENT_CTX, PMLParserROUTINE, PMLParserQUERY, PMLParserCREATE, PMLParserDELETE, PMLParserSET_RESOURCE_ACCESS_RIGHTS, PMLParserASSIGN, PMLParserDEASSIGN, PMLParserSET_PROPERTIES, PMLParserASSOCIATE, PMLParserDISSOCIATE:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(165)
			p.AdminOperationStatement()
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IBasicStatementContext is an interface to support dynamic dispatch.
type IBasicStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	VariableAssignmentStatement() IVariableAssignmentStatementContext
	VariableDeclarationStatement() IVariableDeclarationStatementContext
	ForeachStatement() IForeachStatementContext
	ReturnStatement() IReturnStatementContext
	BreakStatement() IBreakStatementContext
	ContinueStatement() IContinueStatementContext
	OperationInvokeStatement() IOperationInvokeStatementContext
	IfStatement() IIfStatementContext
	FunctionDefinitionStatement() IFunctionDefinitionStatementContext
	RequireStatement() IRequireStatementContext

	// IsBasicStatementContext differentiates from other interfaces.
	IsBasicStatementContext()
}

type BasicStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyBasicStatementContext() *BasicStatementContext {
	var p = new(BasicStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_basicStatement
	return p
}

func InitEmptyBasicStatementContext(p *BasicStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_basicStatement
}

func (*BasicStatementContext) IsBasicStatementContext() {}

func NewBasicStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *BasicStatementContext {
	var p = new(BasicStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_basicStatement

	return p
}

func (s *BasicStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *BasicStatementContext) VariableAssignmentStatement() IVariableAssignmentStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IVariableAssignmentStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IVariableAssignmentStatementContext)
}

func (s *BasicStatementContext) VariableDeclarationStatement() IVariableDeclarationStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IVariableDeclarationStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IVariableDeclarationStatementContext)
}

func (s *BasicStatementContext) ForeachStatement() IForeachStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IForeachStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IForeachStatementContext)
}

func (s *BasicStatementContext) ReturnStatement() IReturnStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IReturnStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IReturnStatementContext)
}

func (s *BasicStatementContext) BreakStatement() IBreakStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBreakStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBreakStatementContext)
}

func (s *BasicStatementContext) ContinueStatement() IContinueStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IContinueStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IContinueStatementContext)
}

func (s *BasicStatementContext) OperationInvokeStatement() IOperationInvokeStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IOperationInvokeStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IOperationInvokeStatementContext)
}

func (s *BasicStatementContext) IfStatement() IIfStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IIfStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IIfStatementContext)
}

func (s *BasicStatementContext) FunctionDefinitionStatement() IFunctionDefinitionStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFunctionDefinitionStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFunctionDefinitionStatementContext)
}

func (s *BasicStatementContext) RequireStatement() IRequireStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IRequireStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IRequireStatementContext)
}

func (s *BasicStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BasicStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *BasicStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterBasicStatement(s)
	}
}

func (s *BasicStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitBasicStatement(s)
	}
}

func (s *BasicStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitBasicStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) BasicStatement() (localctx IBasicStatementContext) {
	localctx = NewBasicStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 4, PMLParserRULE_basicStatement)
	p.EnterOuterAlt(localctx, 1)
	p.SetState(178)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 2, p.GetParserRuleContext()) {
	case 1:
		{
			p.SetState(168)
			p.VariableAssignmentStatement()
		}

	case 2:
		{
			p.SetState(169)
			p.VariableDeclarationStatement()
		}

	case 3:
		{
			p.SetState(170)
			p.ForeachStatement()
		}

	case 4:
		{
			p.SetState(171)
			p.ReturnStatement()
		}

	case 5:
		{
			p.SetState(172)
			p.BreakStatement()
		}

	case 6:
		{
			p.SetState(173)
			p.ContinueStatement()
		}

	case 7:
		{
			p.SetState(174)
			p.OperationInvokeStatement()
		}

	case 8:
		{
			p.SetState(175)
			p.IfStatement()
		}

	case 9:
		{
			p.SetState(176)
			p.FunctionDefinitionStatement()
		}

	case 10:
		{
			p.SetState(177)
			p.RequireStatement()
		}

	case antlr.ATNInvalidAltNumber:
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IAdminOperationStatementContext is an interface to support dynamic dispatch.
type IAdminOperationStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	CreatePolicyStatement() ICreatePolicyStatementContext
	CreateNonPCStatement() ICreateNonPCStatementContext
	CreateObligationStatement() ICreateObligationStatementContext
	CreateProhibitionStatement() ICreateProhibitionStatementContext
	SetNodePropertiesStatement() ISetNodePropertiesStatementContext
	AssignStatement() IAssignStatementContext
	DeassignStatement() IDeassignStatementContext
	AssociateStatement() IAssociateStatementContext
	DissociateStatement() IDissociateStatementContext
	SetResourceAccessRightsStatement() ISetResourceAccessRightsStatementContext
	DeleteStatement() IDeleteStatementContext
	AdminOpDefinitionStatement() IAdminOpDefinitionStatementContext
	ResourceOpDefinitionStatement() IResourceOpDefinitionStatementContext
	RoutineDefinitionStatement() IRoutineDefinitionStatementContext
	QueryOpDefinitionStatement() IQueryOpDefinitionStatementContext

	// IsAdminOperationStatementContext differentiates from other interfaces.
	IsAdminOperationStatementContext()
}

type AdminOperationStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyAdminOperationStatementContext() *AdminOperationStatementContext {
	var p = new(AdminOperationStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_adminOperationStatement
	return p
}

func InitEmptyAdminOperationStatementContext(p *AdminOperationStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_adminOperationStatement
}

func (*AdminOperationStatementContext) IsAdminOperationStatementContext() {}

func NewAdminOperationStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *AdminOperationStatementContext {
	var p = new(AdminOperationStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_adminOperationStatement

	return p
}

func (s *AdminOperationStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *AdminOperationStatementContext) CreatePolicyStatement() ICreatePolicyStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ICreatePolicyStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ICreatePolicyStatementContext)
}

func (s *AdminOperationStatementContext) CreateNonPCStatement() ICreateNonPCStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ICreateNonPCStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ICreateNonPCStatementContext)
}

func (s *AdminOperationStatementContext) CreateObligationStatement() ICreateObligationStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ICreateObligationStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ICreateObligationStatementContext)
}

func (s *AdminOperationStatementContext) CreateProhibitionStatement() ICreateProhibitionStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ICreateProhibitionStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ICreateProhibitionStatementContext)
}

func (s *AdminOperationStatementContext) SetNodePropertiesStatement() ISetNodePropertiesStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISetNodePropertiesStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISetNodePropertiesStatementContext)
}

func (s *AdminOperationStatementContext) AssignStatement() IAssignStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IAssignStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IAssignStatementContext)
}

func (s *AdminOperationStatementContext) DeassignStatement() IDeassignStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDeassignStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDeassignStatementContext)
}

func (s *AdminOperationStatementContext) AssociateStatement() IAssociateStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IAssociateStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IAssociateStatementContext)
}

func (s *AdminOperationStatementContext) DissociateStatement() IDissociateStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDissociateStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDissociateStatementContext)
}

func (s *AdminOperationStatementContext) SetResourceAccessRightsStatement() ISetResourceAccessRightsStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISetResourceAccessRightsStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISetResourceAccessRightsStatementContext)
}

func (s *AdminOperationStatementContext) DeleteStatement() IDeleteStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDeleteStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDeleteStatementContext)
}

func (s *AdminOperationStatementContext) AdminOpDefinitionStatement() IAdminOpDefinitionStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IAdminOpDefinitionStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IAdminOpDefinitionStatementContext)
}

func (s *AdminOperationStatementContext) ResourceOpDefinitionStatement() IResourceOpDefinitionStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IResourceOpDefinitionStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IResourceOpDefinitionStatementContext)
}

func (s *AdminOperationStatementContext) RoutineDefinitionStatement() IRoutineDefinitionStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IRoutineDefinitionStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IRoutineDefinitionStatementContext)
}

func (s *AdminOperationStatementContext) QueryOpDefinitionStatement() IQueryOpDefinitionStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IQueryOpDefinitionStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IQueryOpDefinitionStatementContext)
}

func (s *AdminOperationStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AdminOperationStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *AdminOperationStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterAdminOperationStatement(s)
	}
}

func (s *AdminOperationStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitAdminOperationStatement(s)
	}
}

func (s *AdminOperationStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitAdminOperationStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) AdminOperationStatement() (localctx IAdminOperationStatementContext) {
	localctx = NewAdminOperationStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 6, PMLParserRULE_adminOperationStatement)
	p.EnterOuterAlt(localctx, 1)
	p.SetState(195)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 3, p.GetParserRuleContext()) {
	case 1:
		{
			p.SetState(180)
			p.CreatePolicyStatement()
		}

	case 2:
		{
			p.SetState(181)
			p.CreateNonPCStatement()
		}

	case 3:
		{
			p.SetState(182)
			p.CreateObligationStatement()
		}

	case 4:
		{
			p.SetState(183)
			p.CreateProhibitionStatement()
		}

	case 5:
		{
			p.SetState(184)
			p.SetNodePropertiesStatement()
		}

	case 6:
		{
			p.SetState(185)
			p.AssignStatement()
		}

	case 7:
		{
			p.SetState(186)
			p.DeassignStatement()
		}

	case 8:
		{
			p.SetState(187)
			p.AssociateStatement()
		}

	case 9:
		{
			p.SetState(188)
			p.DissociateStatement()
		}

	case 10:
		{
			p.SetState(189)
			p.SetResourceAccessRightsStatement()
		}

	case 11:
		{
			p.SetState(190)
			p.DeleteStatement()
		}

	case 12:
		{
			p.SetState(191)
			p.AdminOpDefinitionStatement()
		}

	case 13:
		{
			p.SetState(192)
			p.ResourceOpDefinitionStatement()
		}

	case 14:
		{
			p.SetState(193)
			p.RoutineDefinitionStatement()
		}

	case 15:
		{
			p.SetState(194)
			p.QueryOpDefinitionStatement()
		}

	case antlr.ATNInvalidAltNumber:
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IStatementBlockContext is an interface to support dynamic dispatch.
type IStatementBlockContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	OPEN_CURLY() antlr.TerminalNode
	CLOSE_CURLY() antlr.TerminalNode
	AllStatement() []IStatementContext
	Statement(i int) IStatementContext

	// IsStatementBlockContext differentiates from other interfaces.
	IsStatementBlockContext()
}

type StatementBlockContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyStatementBlockContext() *StatementBlockContext {
	var p = new(StatementBlockContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_statementBlock
	return p
}

func InitEmptyStatementBlockContext(p *StatementBlockContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_statementBlock
}

func (*StatementBlockContext) IsStatementBlockContext() {}

func NewStatementBlockContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *StatementBlockContext {
	var p = new(StatementBlockContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_statementBlock

	return p
}

func (s *StatementBlockContext) GetParser() antlr.Parser { return s.parser }

func (s *StatementBlockContext) OPEN_CURLY() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_CURLY, 0)
}

func (s *StatementBlockContext) CLOSE_CURLY() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_CURLY, 0)
}

func (s *StatementBlockContext) AllStatement() []IStatementContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IStatementContext); ok {
			len++
		}
	}

	tst := make([]IStatementContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IStatementContext); ok {
			tst[i] = t.(IStatementContext)
			i++
		}
	}

	return tst
}

func (s *StatementBlockContext) Statement(i int) IStatementContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IStatementContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IStatementContext)
}

func (s *StatementBlockContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *StatementBlockContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *StatementBlockContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterStatementBlock(s)
	}
}

func (s *StatementBlockContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitStatementBlock(s)
	}
}

func (s *StatementBlockContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitStatementBlock(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) StatementBlock() (localctx IStatementBlockContext) {
	localctx = NewStatementBlockContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 8, PMLParserRULE_statementBlock)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(197)
		p.Match(PMLParserOPEN_CURLY)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(201)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for ((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&2198883229954915168) != 0) || _la == PMLParserID {
		{
			p.SetState(198)
			p.Statement()
		}

		p.SetState(203)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(204)
		p.Match(PMLParserCLOSE_CURLY)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ICreatePolicyStatementContext is an interface to support dynamic dispatch.
type ICreatePolicyStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetName returns the name rule contexts.
	GetName() IExpressionContext

	// SetName sets the name rule contexts.
	SetName(IExpressionContext)

	// Getter signatures
	CREATE() antlr.TerminalNode
	PC() antlr.TerminalNode
	Expression() IExpressionContext

	// IsCreatePolicyStatementContext differentiates from other interfaces.
	IsCreatePolicyStatementContext()
}

type CreatePolicyStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
	name   IExpressionContext
}

func NewEmptyCreatePolicyStatementContext() *CreatePolicyStatementContext {
	var p = new(CreatePolicyStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_createPolicyStatement
	return p
}

func InitEmptyCreatePolicyStatementContext(p *CreatePolicyStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_createPolicyStatement
}

func (*CreatePolicyStatementContext) IsCreatePolicyStatementContext() {}

func NewCreatePolicyStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *CreatePolicyStatementContext {
	var p = new(CreatePolicyStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_createPolicyStatement

	return p
}

func (s *CreatePolicyStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *CreatePolicyStatementContext) GetName() IExpressionContext { return s.name }

func (s *CreatePolicyStatementContext) SetName(v IExpressionContext) { s.name = v }

func (s *CreatePolicyStatementContext) CREATE() antlr.TerminalNode {
	return s.GetToken(PMLParserCREATE, 0)
}

func (s *CreatePolicyStatementContext) PC() antlr.TerminalNode {
	return s.GetToken(PMLParserPC, 0)
}

func (s *CreatePolicyStatementContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *CreatePolicyStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *CreatePolicyStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *CreatePolicyStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterCreatePolicyStatement(s)
	}
}

func (s *CreatePolicyStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitCreatePolicyStatement(s)
	}
}

func (s *CreatePolicyStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitCreatePolicyStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) CreatePolicyStatement() (localctx ICreatePolicyStatementContext) {
	localctx = NewCreatePolicyStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 10, PMLParserRULE_createPolicyStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(206)
		p.Match(PMLParserCREATE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(207)
		p.Match(PMLParserPC)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(208)

		var _x = p.expression(0)

		localctx.(*CreatePolicyStatementContext).name = _x
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ICreateNonPCStatementContext is an interface to support dynamic dispatch.
type ICreateNonPCStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetName returns the name rule contexts.
	GetName() IExpressionContext

	// GetIn returns the in rule contexts.
	GetIn() IExpressionContext

	// SetName sets the name rule contexts.
	SetName(IExpressionContext)

	// SetIn sets the in rule contexts.
	SetIn(IExpressionContext)

	// Getter signatures
	CREATE() antlr.TerminalNode
	NonPCNodeType() INonPCNodeTypeContext
	IN() antlr.TerminalNode
	AllExpression() []IExpressionContext
	Expression(i int) IExpressionContext

	// IsCreateNonPCStatementContext differentiates from other interfaces.
	IsCreateNonPCStatementContext()
}

type CreateNonPCStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
	name   IExpressionContext
	in     IExpressionContext
}

func NewEmptyCreateNonPCStatementContext() *CreateNonPCStatementContext {
	var p = new(CreateNonPCStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_createNonPCStatement
	return p
}

func InitEmptyCreateNonPCStatementContext(p *CreateNonPCStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_createNonPCStatement
}

func (*CreateNonPCStatementContext) IsCreateNonPCStatementContext() {}

func NewCreateNonPCStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *CreateNonPCStatementContext {
	var p = new(CreateNonPCStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_createNonPCStatement

	return p
}

func (s *CreateNonPCStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *CreateNonPCStatementContext) GetName() IExpressionContext { return s.name }

func (s *CreateNonPCStatementContext) GetIn() IExpressionContext { return s.in }

func (s *CreateNonPCStatementContext) SetName(v IExpressionContext) { s.name = v }

func (s *CreateNonPCStatementContext) SetIn(v IExpressionContext) { s.in = v }

func (s *CreateNonPCStatementContext) CREATE() antlr.TerminalNode {
	return s.GetToken(PMLParserCREATE, 0)
}

func (s *CreateNonPCStatementContext) NonPCNodeType() INonPCNodeTypeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(INonPCNodeTypeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(INonPCNodeTypeContext)
}

func (s *CreateNonPCStatementContext) IN() antlr.TerminalNode {
	return s.GetToken(PMLParserIN, 0)
}

func (s *CreateNonPCStatementContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *CreateNonPCStatementContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *CreateNonPCStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *CreateNonPCStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *CreateNonPCStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterCreateNonPCStatement(s)
	}
}

func (s *CreateNonPCStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitCreateNonPCStatement(s)
	}
}

func (s *CreateNonPCStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitCreateNonPCStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) CreateNonPCStatement() (localctx ICreateNonPCStatementContext) {
	localctx = NewCreateNonPCStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 12, PMLParserRULE_createNonPCStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(210)
		p.Match(PMLParserCREATE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(211)
		p.NonPCNodeType()
	}
	{
		p.SetState(212)

		var _x = p.expression(0)

		localctx.(*CreateNonPCStatementContext).name = _x
	}
	{
		p.SetState(213)
		p.Match(PMLParserIN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(214)

		var _x = p.expression(0)

		localctx.(*CreateNonPCStatementContext).in = _x
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// INonPCNodeTypeContext is an interface to support dynamic dispatch.
type INonPCNodeTypeContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	OA() antlr.TerminalNode
	UA() antlr.TerminalNode
	O() antlr.TerminalNode
	U() antlr.TerminalNode

	// IsNonPCNodeTypeContext differentiates from other interfaces.
	IsNonPCNodeTypeContext()
}

type NonPCNodeTypeContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyNonPCNodeTypeContext() *NonPCNodeTypeContext {
	var p = new(NonPCNodeTypeContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_nonPCNodeType
	return p
}

func InitEmptyNonPCNodeTypeContext(p *NonPCNodeTypeContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_nonPCNodeType
}

func (*NonPCNodeTypeContext) IsNonPCNodeTypeContext() {}

func NewNonPCNodeTypeContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *NonPCNodeTypeContext {
	var p = new(NonPCNodeTypeContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_nonPCNodeType

	return p
}

func (s *NonPCNodeTypeContext) GetParser() antlr.Parser { return s.parser }

func (s *NonPCNodeTypeContext) OA() antlr.TerminalNode {
	return s.GetToken(PMLParserOA, 0)
}

func (s *NonPCNodeTypeContext) UA() antlr.TerminalNode {
	return s.GetToken(PMLParserUA, 0)
}

func (s *NonPCNodeTypeContext) O() antlr.TerminalNode {
	return s.GetToken(PMLParserO, 0)
}

func (s *NonPCNodeTypeContext) U() antlr.TerminalNode {
	return s.GetToken(PMLParserU, 0)
}

func (s *NonPCNodeTypeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NonPCNodeTypeContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *NonPCNodeTypeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterNonPCNodeType(s)
	}
}

func (s *NonPCNodeTypeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitNonPCNodeType(s)
	}
}

func (s *NonPCNodeTypeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitNonPCNodeType(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) NonPCNodeType() (localctx INonPCNodeTypeContext) {
	localctx = NewNonPCNodeTypeContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 14, PMLParserRULE_nonPCNodeType)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(216)
		_la = p.GetTokenStream().LA(1)

		if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&527765581332480) != 0) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ICreateObligationStatementContext is an interface to support dynamic dispatch.
type ICreateObligationStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetName returns the name rule contexts.
	GetName() IExpressionContext

	// SetName sets the name rule contexts.
	SetName(IExpressionContext)

	// Getter signatures
	CREATE() antlr.TerminalNode
	OBLIGATION() antlr.TerminalNode
	EventPattern() IEventPatternContext
	Response() IResponseContext
	Expression() IExpressionContext

	// IsCreateObligationStatementContext differentiates from other interfaces.
	IsCreateObligationStatementContext()
}

type CreateObligationStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
	name   IExpressionContext
}

func NewEmptyCreateObligationStatementContext() *CreateObligationStatementContext {
	var p = new(CreateObligationStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_createObligationStatement
	return p
}

func InitEmptyCreateObligationStatementContext(p *CreateObligationStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_createObligationStatement
}

func (*CreateObligationStatementContext) IsCreateObligationStatementContext() {}

func NewCreateObligationStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *CreateObligationStatementContext {
	var p = new(CreateObligationStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_createObligationStatement

	return p
}

func (s *CreateObligationStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *CreateObligationStatementContext) GetName() IExpressionContext { return s.name }

func (s *CreateObligationStatementContext) SetName(v IExpressionContext) { s.name = v }

func (s *CreateObligationStatementContext) CREATE() antlr.TerminalNode {
	return s.GetToken(PMLParserCREATE, 0)
}

func (s *CreateObligationStatementContext) OBLIGATION() antlr.TerminalNode {
	return s.GetToken(PMLParserOBLIGATION, 0)
}

func (s *CreateObligationStatementContext) EventPattern() IEventPatternContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IEventPatternContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IEventPatternContext)
}

func (s *CreateObligationStatementContext) Response() IResponseContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IResponseContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IResponseContext)
}

func (s *CreateObligationStatementContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *CreateObligationStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *CreateObligationStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *CreateObligationStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterCreateObligationStatement(s)
	}
}

func (s *CreateObligationStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitCreateObligationStatement(s)
	}
}

func (s *CreateObligationStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitCreateObligationStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) CreateObligationStatement() (localctx ICreateObligationStatementContext) {
	localctx = NewCreateObligationStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 16, PMLParserRULE_createObligationStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(218)
		p.Match(PMLParserCREATE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(219)
		p.Match(PMLParserOBLIGATION)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(220)

		var _x = p.expression(0)

		localctx.(*CreateObligationStatementContext).name = _x
	}
	{
		p.SetState(221)
		p.EventPattern()
	}
	{
		p.SetState(222)
		p.Response()
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IEventPatternContext is an interface to support dynamic dispatch.
type IEventPatternContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	WHEN() antlr.TerminalNode
	SubjectPattern() ISubjectPatternContext
	PERFORMS() antlr.TerminalNode
	OperationPattern() IOperationPatternContext

	// IsEventPatternContext differentiates from other interfaces.
	IsEventPatternContext()
}

type EventPatternContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyEventPatternContext() *EventPatternContext {
	var p = new(EventPatternContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_eventPattern
	return p
}

func InitEmptyEventPatternContext(p *EventPatternContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_eventPattern
}

func (*EventPatternContext) IsEventPatternContext() {}

func NewEventPatternContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *EventPatternContext {
	var p = new(EventPatternContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_eventPattern

	return p
}

func (s *EventPatternContext) GetParser() antlr.Parser { return s.parser }

func (s *EventPatternContext) WHEN() antlr.TerminalNode {
	return s.GetToken(PMLParserWHEN, 0)
}

func (s *EventPatternContext) SubjectPattern() ISubjectPatternContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISubjectPatternContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISubjectPatternContext)
}

func (s *EventPatternContext) PERFORMS() antlr.TerminalNode {
	return s.GetToken(PMLParserPERFORMS, 0)
}

func (s *EventPatternContext) OperationPattern() IOperationPatternContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IOperationPatternContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IOperationPatternContext)
}

func (s *EventPatternContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *EventPatternContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *EventPatternContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterEventPattern(s)
	}
}

func (s *EventPatternContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitEventPattern(s)
	}
}

func (s *EventPatternContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitEventPattern(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) EventPattern() (localctx IEventPatternContext) {
	localctx = NewEventPatternContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 18, PMLParserRULE_eventPattern)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(224)
		p.Match(PMLParserWHEN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(225)
		p.SubjectPattern()
	}
	{
		p.SetState(226)
		p.Match(PMLParserPERFORMS)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(227)
		p.OperationPattern()
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ISubjectPatternContext is an interface to support dynamic dispatch.
type ISubjectPatternContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsSubjectPatternContext differentiates from other interfaces.
	IsSubjectPatternContext()
}

type SubjectPatternContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptySubjectPatternContext() *SubjectPatternContext {
	var p = new(SubjectPatternContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_subjectPattern
	return p
}

func InitEmptySubjectPatternContext(p *SubjectPatternContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_subjectPattern
}

func (*SubjectPatternContext) IsSubjectPatternContext() {}

func NewSubjectPatternContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SubjectPatternContext {
	var p = new(SubjectPatternContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_subjectPattern

	return p
}

func (s *SubjectPatternContext) GetParser() antlr.Parser { return s.parser }

func (s *SubjectPatternContext) CopyAll(ctx *SubjectPatternContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *SubjectPatternContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SubjectPatternContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type AnyUserPatternContext struct {
	SubjectPatternContext
}

func NewAnyUserPatternContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *AnyUserPatternContext {
	var p = new(AnyUserPatternContext)

	InitEmptySubjectPatternContext(&p.SubjectPatternContext)
	p.parser = parser
	p.CopyAll(ctx.(*SubjectPatternContext))

	return p
}

func (s *AnyUserPatternContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AnyUserPatternContext) ANY() antlr.TerminalNode {
	return s.GetToken(PMLParserANY, 0)
}

func (s *AnyUserPatternContext) USER() antlr.TerminalNode {
	return s.GetToken(PMLParserUSER, 0)
}

func (s *AnyUserPatternContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterAnyUserPattern(s)
	}
}

func (s *AnyUserPatternContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitAnyUserPattern(s)
	}
}

func (s *AnyUserPatternContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitAnyUserPattern(s)

	default:
		return t.VisitChildren(s)
	}
}

type UserPatternContext struct {
	SubjectPatternContext
}

func NewUserPatternContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *UserPatternContext {
	var p = new(UserPatternContext)

	InitEmptySubjectPatternContext(&p.SubjectPatternContext)
	p.parser = parser
	p.CopyAll(ctx.(*SubjectPatternContext))

	return p
}

func (s *UserPatternContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *UserPatternContext) SubjectPatternExpression() ISubjectPatternExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISubjectPatternExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISubjectPatternExpressionContext)
}

func (s *UserPatternContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterUserPattern(s)
	}
}

func (s *UserPatternContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitUserPattern(s)
	}
}

func (s *UserPatternContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitUserPattern(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) SubjectPattern() (localctx ISubjectPatternContext) {
	localctx = NewSubjectPatternContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 20, PMLParserRULE_subjectPattern)
	p.SetState(232)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case PMLParserANY:
		localctx = NewAnyUserPatternContext(p, localctx)
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(229)
			p.Match(PMLParserANY)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(230)
			p.Match(PMLParserUSER)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case PMLParserPROCESS, PMLParserUSER, PMLParserOPEN_PAREN, PMLParserEXCLAMATION:
		localctx = NewUserPatternContext(p, localctx)
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(231)
			p.subjectPatternExpression(0)
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ISubjectPatternExpressionContext is an interface to support dynamic dispatch.
type ISubjectPatternExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsSubjectPatternExpressionContext differentiates from other interfaces.
	IsSubjectPatternExpressionContext()
}

type SubjectPatternExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptySubjectPatternExpressionContext() *SubjectPatternExpressionContext {
	var p = new(SubjectPatternExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_subjectPatternExpression
	return p
}

func InitEmptySubjectPatternExpressionContext(p *SubjectPatternExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_subjectPatternExpression
}

func (*SubjectPatternExpressionContext) IsSubjectPatternExpressionContext() {}

func NewSubjectPatternExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SubjectPatternExpressionContext {
	var p = new(SubjectPatternExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_subjectPatternExpression

	return p
}

func (s *SubjectPatternExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *SubjectPatternExpressionContext) CopyAll(ctx *SubjectPatternExpressionContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *SubjectPatternExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SubjectPatternExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type InSubjectContext struct {
	SubjectPatternExpressionContext
}

func NewInSubjectContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *InSubjectContext {
	var p = new(InSubjectContext)

	InitEmptySubjectPatternExpressionContext(&p.SubjectPatternExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*SubjectPatternExpressionContext))

	return p
}

func (s *InSubjectContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *InSubjectContext) USER() antlr.TerminalNode {
	return s.GetToken(PMLParserUSER, 0)
}

func (s *InSubjectContext) IN() antlr.TerminalNode {
	return s.GetToken(PMLParserIN, 0)
}

func (s *InSubjectContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *InSubjectContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterInSubject(s)
	}
}

func (s *InSubjectContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitInSubject(s)
	}
}

func (s *InSubjectContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitInSubject(s)

	default:
		return t.VisitChildren(s)
	}
}

type ParenSubjectPatternExpressionContext struct {
	SubjectPatternExpressionContext
}

func NewParenSubjectPatternExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ParenSubjectPatternExpressionContext {
	var p = new(ParenSubjectPatternExpressionContext)

	InitEmptySubjectPatternExpressionContext(&p.SubjectPatternExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*SubjectPatternExpressionContext))

	return p
}

func (s *ParenSubjectPatternExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ParenSubjectPatternExpressionContext) OPEN_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_PAREN, 0)
}

func (s *ParenSubjectPatternExpressionContext) SubjectPatternExpression() ISubjectPatternExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISubjectPatternExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISubjectPatternExpressionContext)
}

func (s *ParenSubjectPatternExpressionContext) CLOSE_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_PAREN, 0)
}

func (s *ParenSubjectPatternExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterParenSubjectPatternExpression(s)
	}
}

func (s *ParenSubjectPatternExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitParenSubjectPatternExpression(s)
	}
}

func (s *ParenSubjectPatternExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitParenSubjectPatternExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type NegateSubjectPatternExpressionContext struct {
	SubjectPatternExpressionContext
}

func NewNegateSubjectPatternExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NegateSubjectPatternExpressionContext {
	var p = new(NegateSubjectPatternExpressionContext)

	InitEmptySubjectPatternExpressionContext(&p.SubjectPatternExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*SubjectPatternExpressionContext))

	return p
}

func (s *NegateSubjectPatternExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NegateSubjectPatternExpressionContext) EXCLAMATION() antlr.TerminalNode {
	return s.GetToken(PMLParserEXCLAMATION, 0)
}

func (s *NegateSubjectPatternExpressionContext) SubjectPatternExpression() ISubjectPatternExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISubjectPatternExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISubjectPatternExpressionContext)
}

func (s *NegateSubjectPatternExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterNegateSubjectPatternExpression(s)
	}
}

func (s *NegateSubjectPatternExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitNegateSubjectPatternExpression(s)
	}
}

func (s *NegateSubjectPatternExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitNegateSubjectPatternExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type UsernameSubjectContext struct {
	SubjectPatternExpressionContext
}

func NewUsernameSubjectContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *UsernameSubjectContext {
	var p = new(UsernameSubjectContext)

	InitEmptySubjectPatternExpressionContext(&p.SubjectPatternExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*SubjectPatternExpressionContext))

	return p
}

func (s *UsernameSubjectContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *UsernameSubjectContext) USER() antlr.TerminalNode {
	return s.GetToken(PMLParserUSER, 0)
}

func (s *UsernameSubjectContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *UsernameSubjectContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterUsernameSubject(s)
	}
}

func (s *UsernameSubjectContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitUsernameSubject(s)
	}
}

func (s *UsernameSubjectContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitUsernameSubject(s)

	default:
		return t.VisitChildren(s)
	}
}

type LogicalSubjectPatternExpressionContext struct {
	SubjectPatternExpressionContext
	left  ISubjectPatternExpressionContext
	right ISubjectPatternExpressionContext
}

func NewLogicalSubjectPatternExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LogicalSubjectPatternExpressionContext {
	var p = new(LogicalSubjectPatternExpressionContext)

	InitEmptySubjectPatternExpressionContext(&p.SubjectPatternExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*SubjectPatternExpressionContext))

	return p
}

func (s *LogicalSubjectPatternExpressionContext) GetLeft() ISubjectPatternExpressionContext {
	return s.left
}

func (s *LogicalSubjectPatternExpressionContext) GetRight() ISubjectPatternExpressionContext {
	return s.right
}

func (s *LogicalSubjectPatternExpressionContext) SetLeft(v ISubjectPatternExpressionContext) {
	s.left = v
}

func (s *LogicalSubjectPatternExpressionContext) SetRight(v ISubjectPatternExpressionContext) {
	s.right = v
}

func (s *LogicalSubjectPatternExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LogicalSubjectPatternExpressionContext) AllSubjectPatternExpression() []ISubjectPatternExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(ISubjectPatternExpressionContext); ok {
			len++
		}
	}

	tst := make([]ISubjectPatternExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(ISubjectPatternExpressionContext); ok {
			tst[i] = t.(ISubjectPatternExpressionContext)
			i++
		}
	}

	return tst
}

func (s *LogicalSubjectPatternExpressionContext) SubjectPatternExpression(i int) ISubjectPatternExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISubjectPatternExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISubjectPatternExpressionContext)
}

func (s *LogicalSubjectPatternExpressionContext) LOGICAL_AND() antlr.TerminalNode {
	return s.GetToken(PMLParserLOGICAL_AND, 0)
}

func (s *LogicalSubjectPatternExpressionContext) LOGICAL_OR() antlr.TerminalNode {
	return s.GetToken(PMLParserLOGICAL_OR, 0)
}

func (s *LogicalSubjectPatternExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterLogicalSubjectPatternExpression(s)
	}
}

func (s *LogicalSubjectPatternExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitLogicalSubjectPatternExpression(s)
	}
}

func (s *LogicalSubjectPatternExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitLogicalSubjectPatternExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type ProcessSubjectContext struct {
	SubjectPatternExpressionContext
}

func NewProcessSubjectContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ProcessSubjectContext {
	var p = new(ProcessSubjectContext)

	InitEmptySubjectPatternExpressionContext(&p.SubjectPatternExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*SubjectPatternExpressionContext))

	return p
}

func (s *ProcessSubjectContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ProcessSubjectContext) PROCESS() antlr.TerminalNode {
	return s.GetToken(PMLParserPROCESS, 0)
}

func (s *ProcessSubjectContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ProcessSubjectContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterProcessSubject(s)
	}
}

func (s *ProcessSubjectContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitProcessSubject(s)
	}
}

func (s *ProcessSubjectContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitProcessSubject(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) SubjectPatternExpression() (localctx ISubjectPatternExpressionContext) {
	return p.subjectPatternExpression(0)
}

func (p *PMLParser) subjectPatternExpression(_p int) (localctx ISubjectPatternExpressionContext) {
	var _parentctx antlr.ParserRuleContext = p.GetParserRuleContext()

	_parentState := p.GetState()
	localctx = NewSubjectPatternExpressionContext(p, p.GetParserRuleContext(), _parentState)
	var _prevctx ISubjectPatternExpressionContext = localctx
	var _ antlr.ParserRuleContext = _prevctx // TODO: To prevent unused variable warning.
	_startState := 22
	p.EnterRecursionRule(localctx, 22, PMLParserRULE_subjectPatternExpression, _p)
	var _la int

	var _alt int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(248)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 6, p.GetParserRuleContext()) {
	case 1:
		localctx = NewNegateSubjectPatternExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx

		{
			p.SetState(235)
			p.Match(PMLParserEXCLAMATION)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(236)
			p.subjectPatternExpression(6)
		}

	case 2:
		localctx = NewParenSubjectPatternExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(237)
			p.Match(PMLParserOPEN_PAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(238)
			p.subjectPatternExpression(0)
		}
		{
			p.SetState(239)
			p.Match(PMLParserCLOSE_PAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 3:
		localctx = NewUsernameSubjectContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(241)
			p.Match(PMLParserUSER)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(242)
			p.expression(0)
		}

	case 4:
		localctx = NewProcessSubjectContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(243)
			p.Match(PMLParserPROCESS)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(244)
			p.expression(0)
		}

	case 5:
		localctx = NewInSubjectContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(245)
			p.Match(PMLParserUSER)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(246)
			p.Match(PMLParserIN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(247)
			p.expression(0)
		}

	case antlr.ATNInvalidAltNumber:
		goto errorExit
	}
	p.GetParserRuleContext().SetStop(p.GetTokenStream().LT(-1))
	p.SetState(255)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 7, p.GetParserRuleContext())
	if p.HasError() {
		goto errorExit
	}
	for _alt != 2 && _alt != antlr.ATNInvalidAltNumber {
		if _alt == 1 {
			if p.GetParseListeners() != nil {
				p.TriggerExitRuleEvent()
			}
			_prevctx = localctx
			localctx = NewLogicalSubjectPatternExpressionContext(p, NewSubjectPatternExpressionContext(p, _parentctx, _parentState))
			localctx.(*LogicalSubjectPatternExpressionContext).left = _prevctx

			p.PushNewRecursionContext(localctx, _startState, PMLParserRULE_subjectPatternExpression)
			p.SetState(250)

			if !(p.Precpred(p.GetParserRuleContext(), 4)) {
				p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 4)", ""))
				goto errorExit
			}
			{
				p.SetState(251)
				_la = p.GetTokenStream().LA(1)

				if !(_la == PMLParserLOGICAL_OR || _la == PMLParserLOGICAL_AND) {
					p.GetErrorHandler().RecoverInline(p)
				} else {
					p.GetErrorHandler().ReportMatch(p)
					p.Consume()
				}
			}
			{
				p.SetState(252)

				var _x = p.subjectPatternExpression(5)

				localctx.(*LogicalSubjectPatternExpressionContext).right = _x
			}

		}
		p.SetState(257)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 7, p.GetParserRuleContext())
		if p.HasError() {
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.UnrollRecursionContexts(_parentctx)
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IOperationPatternContext is an interface to support dynamic dispatch.
type IOperationPatternContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsOperationPatternContext differentiates from other interfaces.
	IsOperationPatternContext()
}

type OperationPatternContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyOperationPatternContext() *OperationPatternContext {
	var p = new(OperationPatternContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_operationPattern
	return p
}

func InitEmptyOperationPatternContext(p *OperationPatternContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_operationPattern
}

func (*OperationPatternContext) IsOperationPatternContext() {}

func NewOperationPatternContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *OperationPatternContext {
	var p = new(OperationPatternContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_operationPattern

	return p
}

func (s *OperationPatternContext) GetParser() antlr.Parser { return s.parser }

func (s *OperationPatternContext) CopyAll(ctx *OperationPatternContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *OperationPatternContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *OperationPatternContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type AnyOperationContext struct {
	OperationPatternContext
}

func NewAnyOperationContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *AnyOperationContext {
	var p = new(AnyOperationContext)

	InitEmptyOperationPatternContext(&p.OperationPatternContext)
	p.parser = parser
	p.CopyAll(ctx.(*OperationPatternContext))

	return p
}

func (s *AnyOperationContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AnyOperationContext) ANY() antlr.TerminalNode {
	return s.GetToken(PMLParserANY, 0)
}

func (s *AnyOperationContext) OPERATION() antlr.TerminalNode {
	return s.GetToken(PMLParserOPERATION, 0)
}

func (s *AnyOperationContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterAnyOperation(s)
	}
}

func (s *AnyOperationContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitAnyOperation(s)
	}
}

func (s *AnyOperationContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitAnyOperation(s)

	default:
		return t.VisitChildren(s)
	}
}

type OperationPatternFuncContext struct {
	OperationPatternContext
	opName IStringLitContext
}

func NewOperationPatternFuncContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *OperationPatternFuncContext {
	var p = new(OperationPatternFuncContext)

	InitEmptyOperationPatternContext(&p.OperationPatternContext)
	p.parser = parser
	p.CopyAll(ctx.(*OperationPatternContext))

	return p
}

func (s *OperationPatternFuncContext) GetOpName() IStringLitContext { return s.opName }

func (s *OperationPatternFuncContext) SetOpName(v IStringLitContext) { s.opName = v }

func (s *OperationPatternFuncContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *OperationPatternFuncContext) StringLit() IStringLitContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IStringLitContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IStringLitContext)
}

func (s *OperationPatternFuncContext) OnPattern() IOnPatternContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IOnPatternContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IOnPatternContext)
}

func (s *OperationPatternFuncContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterOperationPatternFunc(s)
	}
}

func (s *OperationPatternFuncContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitOperationPatternFunc(s)
	}
}

func (s *OperationPatternFuncContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitOperationPatternFunc(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) OperationPattern() (localctx IOperationPatternContext) {
	localctx = NewOperationPatternContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 24, PMLParserRULE_operationPattern)
	var _la int

	p.SetState(264)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case PMLParserANY:
		localctx = NewAnyOperationContext(p, localctx)
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(258)
			p.Match(PMLParserANY)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(259)
			p.Match(PMLParserOPERATION)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case PMLParserDOUBLE_QUOTE_STRING:
		localctx = NewOperationPatternFuncContext(p, localctx)
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(260)

			var _x = p.StringLit()

			localctx.(*OperationPatternFuncContext).opName = _x
		}
		p.SetState(262)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == PMLParserON {
			{
				p.SetState(261)
				p.OnPattern()
			}

		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IOnPatternContext is an interface to support dynamic dispatch.
type IOnPatternContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	ON() antlr.TerminalNode
	OPEN_PAREN() antlr.TerminalNode
	CLOSE_PAREN() antlr.TerminalNode
	ArgNames() IArgNamesContext
	OnPatternBlock() IOnPatternBlockContext

	// IsOnPatternContext differentiates from other interfaces.
	IsOnPatternContext()
}

type OnPatternContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyOnPatternContext() *OnPatternContext {
	var p = new(OnPatternContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_onPattern
	return p
}

func InitEmptyOnPatternContext(p *OnPatternContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_onPattern
}

func (*OnPatternContext) IsOnPatternContext() {}

func NewOnPatternContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *OnPatternContext {
	var p = new(OnPatternContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_onPattern

	return p
}

func (s *OnPatternContext) GetParser() antlr.Parser { return s.parser }

func (s *OnPatternContext) ON() antlr.TerminalNode {
	return s.GetToken(PMLParserON, 0)
}

func (s *OnPatternContext) OPEN_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_PAREN, 0)
}

func (s *OnPatternContext) CLOSE_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_PAREN, 0)
}

func (s *OnPatternContext) ArgNames() IArgNamesContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IArgNamesContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IArgNamesContext)
}

func (s *OnPatternContext) OnPatternBlock() IOnPatternBlockContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IOnPatternBlockContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IOnPatternBlockContext)
}

func (s *OnPatternContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *OnPatternContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *OnPatternContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterOnPattern(s)
	}
}

func (s *OnPatternContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitOnPattern(s)
	}
}

func (s *OnPatternContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitOnPattern(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) OnPattern() (localctx IOnPatternContext) {
	localctx = NewOnPatternContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 26, PMLParserRULE_onPattern)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(266)
		p.Match(PMLParserON)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(267)
		p.Match(PMLParserOPEN_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(269)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserID {
		{
			p.SetState(268)
			p.ArgNames()
		}

	}
	{
		p.SetState(271)
		p.Match(PMLParserCLOSE_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(273)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserOPEN_CURLY {
		{
			p.SetState(272)
			p.OnPatternBlock()
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IOnPatternBlockContext is an interface to support dynamic dispatch.
type IOnPatternBlockContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	OPEN_CURLY() antlr.TerminalNode
	CLOSE_CURLY() antlr.TerminalNode
	AllBasicStatement() []IBasicStatementContext
	BasicStatement(i int) IBasicStatementContext

	// IsOnPatternBlockContext differentiates from other interfaces.
	IsOnPatternBlockContext()
}

type OnPatternBlockContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyOnPatternBlockContext() *OnPatternBlockContext {
	var p = new(OnPatternBlockContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_onPatternBlock
	return p
}

func InitEmptyOnPatternBlockContext(p *OnPatternBlockContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_onPatternBlock
}

func (*OnPatternBlockContext) IsOnPatternBlockContext() {}

func NewOnPatternBlockContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *OnPatternBlockContext {
	var p = new(OnPatternBlockContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_onPatternBlock

	return p
}

func (s *OnPatternBlockContext) GetParser() antlr.Parser { return s.parser }

func (s *OnPatternBlockContext) OPEN_CURLY() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_CURLY, 0)
}

func (s *OnPatternBlockContext) CLOSE_CURLY() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_CURLY, 0)
}

func (s *OnPatternBlockContext) AllBasicStatement() []IBasicStatementContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IBasicStatementContext); ok {
			len++
		}
	}

	tst := make([]IBasicStatementContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IBasicStatementContext); ok {
			tst[i] = t.(IBasicStatementContext)
			i++
		}
	}

	return tst
}

func (s *OnPatternBlockContext) BasicStatement(i int) IBasicStatementContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBasicStatementContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBasicStatementContext)
}

func (s *OnPatternBlockContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *OnPatternBlockContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *OnPatternBlockContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterOnPatternBlock(s)
	}
}

func (s *OnPatternBlockContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitOnPatternBlock(s)
	}
}

func (s *OnPatternBlockContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitOnPatternBlock(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) OnPatternBlock() (localctx IOnPatternBlockContext) {
	localctx = NewOnPatternBlockContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 28, PMLParserRULE_onPatternBlock)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(275)
		p.Match(PMLParserOPEN_CURLY)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(279)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for (int64((_la-11)) & ^0x3f) == 0 && ((int64(1)<<(_la-11))&289304049256235013) != 0 {
		{
			p.SetState(276)
			p.BasicStatement()
		}

		p.SetState(281)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(282)
		p.Match(PMLParserCLOSE_CURLY)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IArgNamesContext is an interface to support dynamic dispatch.
type IArgNamesContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AllID() []antlr.TerminalNode
	ID(i int) antlr.TerminalNode
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsArgNamesContext differentiates from other interfaces.
	IsArgNamesContext()
}

type ArgNamesContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyArgNamesContext() *ArgNamesContext {
	var p = new(ArgNamesContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_argNames
	return p
}

func InitEmptyArgNamesContext(p *ArgNamesContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_argNames
}

func (*ArgNamesContext) IsArgNamesContext() {}

func NewArgNamesContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ArgNamesContext {
	var p = new(ArgNamesContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_argNames

	return p
}

func (s *ArgNamesContext) GetParser() antlr.Parser { return s.parser }

func (s *ArgNamesContext) AllID() []antlr.TerminalNode {
	return s.GetTokens(PMLParserID)
}

func (s *ArgNamesContext) ID(i int) antlr.TerminalNode {
	return s.GetToken(PMLParserID, i)
}

func (s *ArgNamesContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(PMLParserCOMMA)
}

func (s *ArgNamesContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(PMLParserCOMMA, i)
}

func (s *ArgNamesContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ArgNamesContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ArgNamesContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterArgNames(s)
	}
}

func (s *ArgNamesContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitArgNames(s)
	}
}

func (s *ArgNamesContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitArgNames(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) ArgNames() (localctx IArgNamesContext) {
	localctx = NewArgNamesContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 30, PMLParserRULE_argNames)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(284)
		p.Match(PMLParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(289)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == PMLParserCOMMA {
		{
			p.SetState(285)
			p.Match(PMLParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(286)
			p.Match(PMLParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

		p.SetState(291)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IResponseContext is an interface to support dynamic dispatch.
type IResponseContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	DO() antlr.TerminalNode
	OPEN_PAREN() antlr.TerminalNode
	ID() antlr.TerminalNode
	CLOSE_PAREN() antlr.TerminalNode
	ResponseBlock() IResponseBlockContext

	// IsResponseContext differentiates from other interfaces.
	IsResponseContext()
}

type ResponseContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyResponseContext() *ResponseContext {
	var p = new(ResponseContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_response
	return p
}

func InitEmptyResponseContext(p *ResponseContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_response
}

func (*ResponseContext) IsResponseContext() {}

func NewResponseContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ResponseContext {
	var p = new(ResponseContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_response

	return p
}

func (s *ResponseContext) GetParser() antlr.Parser { return s.parser }

func (s *ResponseContext) DO() antlr.TerminalNode {
	return s.GetToken(PMLParserDO, 0)
}

func (s *ResponseContext) OPEN_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_PAREN, 0)
}

func (s *ResponseContext) ID() antlr.TerminalNode {
	return s.GetToken(PMLParserID, 0)
}

func (s *ResponseContext) CLOSE_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_PAREN, 0)
}

func (s *ResponseContext) ResponseBlock() IResponseBlockContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IResponseBlockContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IResponseBlockContext)
}

func (s *ResponseContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ResponseContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ResponseContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterResponse(s)
	}
}

func (s *ResponseContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitResponse(s)
	}
}

func (s *ResponseContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitResponse(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) Response() (localctx IResponseContext) {
	localctx = NewResponseContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 32, PMLParserRULE_response)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(292)
		p.Match(PMLParserDO)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(293)
		p.Match(PMLParserOPEN_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(294)
		p.Match(PMLParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(295)
		p.Match(PMLParserCLOSE_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(296)
		p.ResponseBlock()
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IResponseBlockContext is an interface to support dynamic dispatch.
type IResponseBlockContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	OPEN_CURLY() antlr.TerminalNode
	CLOSE_CURLY() antlr.TerminalNode
	AllStatement() []IStatementContext
	Statement(i int) IStatementContext

	// IsResponseBlockContext differentiates from other interfaces.
	IsResponseBlockContext()
}

type ResponseBlockContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyResponseBlockContext() *ResponseBlockContext {
	var p = new(ResponseBlockContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_responseBlock
	return p
}

func InitEmptyResponseBlockContext(p *ResponseBlockContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_responseBlock
}

func (*ResponseBlockContext) IsResponseBlockContext() {}

func NewResponseBlockContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ResponseBlockContext {
	var p = new(ResponseBlockContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_responseBlock

	return p
}

func (s *ResponseBlockContext) GetParser() antlr.Parser { return s.parser }

func (s *ResponseBlockContext) OPEN_CURLY() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_CURLY, 0)
}

func (s *ResponseBlockContext) CLOSE_CURLY() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_CURLY, 0)
}

func (s *ResponseBlockContext) AllStatement() []IStatementContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IStatementContext); ok {
			len++
		}
	}

	tst := make([]IStatementContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IStatementContext); ok {
			tst[i] = t.(IStatementContext)
			i++
		}
	}

	return tst
}

func (s *ResponseBlockContext) Statement(i int) IStatementContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IStatementContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IStatementContext)
}

func (s *ResponseBlockContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ResponseBlockContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ResponseBlockContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterResponseBlock(s)
	}
}

func (s *ResponseBlockContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitResponseBlock(s)
	}
}

func (s *ResponseBlockContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitResponseBlock(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) ResponseBlock() (localctx IResponseBlockContext) {
	localctx = NewResponseBlockContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 34, PMLParserRULE_responseBlock)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(298)
		p.Match(PMLParserOPEN_CURLY)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(302)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for ((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&2198883229954915168) != 0) || _la == PMLParserID {
		{
			p.SetState(299)
			p.Statement()
		}

		p.SetState(304)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(305)
		p.Match(PMLParserCLOSE_CURLY)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ICreateProhibitionStatementContext is an interface to support dynamic dispatch.
type ICreateProhibitionStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetType_ returns the type_ token.
	GetType_() antlr.Token

	// GetEntity returns the entity token.
	GetEntity() antlr.Token

	// SetType_ sets the type_ token.
	SetType_(antlr.Token)

	// SetEntity sets the entity token.
	SetEntity(antlr.Token)

	// GetName returns the name rule contexts.
	GetName() IExpressionContext

	// GetNode returns the node rule contexts.
	GetNode() IExpressionContext

	// GetProcess returns the process rule contexts.
	GetProcess() IExpressionContext

	// GetArset returns the arset rule contexts.
	GetArset() IExpressionContext

	// GetInclusionSet returns the inclusionSet rule contexts.
	GetInclusionSet() IExpressionContext

	// GetExclusionSet returns the exclusionSet rule contexts.
	GetExclusionSet() IExpressionContext

	// SetName sets the name rule contexts.
	SetName(IExpressionContext)

	// SetNode sets the node rule contexts.
	SetNode(IExpressionContext)

	// SetProcess sets the process rule contexts.
	SetProcess(IExpressionContext)

	// SetArset sets the arset rule contexts.
	SetArset(IExpressionContext)

	// SetInclusionSet sets the inclusionSet rule contexts.
	SetInclusionSet(IExpressionContext)

	// SetExclusionSet sets the exclusionSet rule contexts.
	SetExclusionSet(IExpressionContext)

	// Getter signatures
	CREATE() antlr.TerminalNode
	PROHIBITION() antlr.TerminalNode
	DENY() antlr.TerminalNode
	ARSET() antlr.TerminalNode
	AllExpression() []IExpressionContext
	Expression(i int) IExpressionContext
	CONJ() antlr.TerminalNode
	DISJ() antlr.TerminalNode
	NODE() antlr.TerminalNode
	AllPROCESS() []antlr.TerminalNode
	PROCESS(i int) antlr.TerminalNode
	INCLUDE() antlr.TerminalNode
	EXCLUDE() antlr.TerminalNode

	// IsCreateProhibitionStatementContext differentiates from other interfaces.
	IsCreateProhibitionStatementContext()
}

type CreateProhibitionStatementContext struct {
	antlr.BaseParserRuleContext
	parser       antlr.Parser
	type_        antlr.Token
	entity       antlr.Token
	name         IExpressionContext
	node         IExpressionContext
	process      IExpressionContext
	arset        IExpressionContext
	inclusionSet IExpressionContext
	exclusionSet IExpressionContext
}

func NewEmptyCreateProhibitionStatementContext() *CreateProhibitionStatementContext {
	var p = new(CreateProhibitionStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_createProhibitionStatement
	return p
}

func InitEmptyCreateProhibitionStatementContext(p *CreateProhibitionStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_createProhibitionStatement
}

func (*CreateProhibitionStatementContext) IsCreateProhibitionStatementContext() {}

func NewCreateProhibitionStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *CreateProhibitionStatementContext {
	var p = new(CreateProhibitionStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_createProhibitionStatement

	return p
}

func (s *CreateProhibitionStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *CreateProhibitionStatementContext) GetType_() antlr.Token { return s.type_ }

func (s *CreateProhibitionStatementContext) GetEntity() antlr.Token { return s.entity }

func (s *CreateProhibitionStatementContext) SetType_(v antlr.Token) { s.type_ = v }

func (s *CreateProhibitionStatementContext) SetEntity(v antlr.Token) { s.entity = v }

func (s *CreateProhibitionStatementContext) GetName() IExpressionContext { return s.name }

func (s *CreateProhibitionStatementContext) GetNode() IExpressionContext { return s.node }

func (s *CreateProhibitionStatementContext) GetProcess() IExpressionContext { return s.process }

func (s *CreateProhibitionStatementContext) GetArset() IExpressionContext { return s.arset }

func (s *CreateProhibitionStatementContext) GetInclusionSet() IExpressionContext {
	return s.inclusionSet
}

func (s *CreateProhibitionStatementContext) GetExclusionSet() IExpressionContext {
	return s.exclusionSet
}

func (s *CreateProhibitionStatementContext) SetName(v IExpressionContext) { s.name = v }

func (s *CreateProhibitionStatementContext) SetNode(v IExpressionContext) { s.node = v }

func (s *CreateProhibitionStatementContext) SetProcess(v IExpressionContext) { s.process = v }

func (s *CreateProhibitionStatementContext) SetArset(v IExpressionContext) { s.arset = v }

func (s *CreateProhibitionStatementContext) SetInclusionSet(v IExpressionContext) { s.inclusionSet = v }

func (s *CreateProhibitionStatementContext) SetExclusionSet(v IExpressionContext) { s.exclusionSet = v }

func (s *CreateProhibitionStatementContext) CREATE() antlr.TerminalNode {
	return s.GetToken(PMLParserCREATE, 0)
}

func (s *CreateProhibitionStatementContext) PROHIBITION() antlr.TerminalNode {
	return s.GetToken(PMLParserPROHIBITION, 0)
}

func (s *CreateProhibitionStatementContext) DENY() antlr.TerminalNode {
	return s.GetToken(PMLParserDENY, 0)
}

func (s *CreateProhibitionStatementContext) ARSET() antlr.TerminalNode {
	return s.GetToken(PMLParserARSET, 0)
}

func (s *CreateProhibitionStatementContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *CreateProhibitionStatementContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *CreateProhibitionStatementContext) CONJ() antlr.TerminalNode {
	return s.GetToken(PMLParserCONJ, 0)
}

func (s *CreateProhibitionStatementContext) DISJ() antlr.TerminalNode {
	return s.GetToken(PMLParserDISJ, 0)
}

func (s *CreateProhibitionStatementContext) NODE() antlr.TerminalNode {
	return s.GetToken(PMLParserNODE, 0)
}

func (s *CreateProhibitionStatementContext) AllPROCESS() []antlr.TerminalNode {
	return s.GetTokens(PMLParserPROCESS)
}

func (s *CreateProhibitionStatementContext) PROCESS(i int) antlr.TerminalNode {
	return s.GetToken(PMLParserPROCESS, i)
}

func (s *CreateProhibitionStatementContext) INCLUDE() antlr.TerminalNode {
	return s.GetToken(PMLParserINCLUDE, 0)
}

func (s *CreateProhibitionStatementContext) EXCLUDE() antlr.TerminalNode {
	return s.GetToken(PMLParserEXCLUDE, 0)
}

func (s *CreateProhibitionStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *CreateProhibitionStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *CreateProhibitionStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterCreateProhibitionStatement(s)
	}
}

func (s *CreateProhibitionStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitCreateProhibitionStatement(s)
	}
}

func (s *CreateProhibitionStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitCreateProhibitionStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) CreateProhibitionStatement() (localctx ICreateProhibitionStatementContext) {
	localctx = NewCreateProhibitionStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 36, PMLParserRULE_createProhibitionStatement)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(307)
		p.Match(PMLParserCREATE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(308)

		var _lt = p.GetTokenStream().LT(1)

		localctx.(*CreateProhibitionStatementContext).type_ = _lt

		_la = p.GetTokenStream().LA(1)

		if !(_la == PMLParserDISJ || _la == PMLParserCONJ) {
			var _ri = p.GetErrorHandler().RecoverInline(p)

			localctx.(*CreateProhibitionStatementContext).type_ = _ri
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}
	{
		p.SetState(309)

		var _lt = p.GetTokenStream().LT(1)

		localctx.(*CreateProhibitionStatementContext).entity = _lt

		_la = p.GetTokenStream().LA(1)

		if !(_la == PMLParserNODE || _la == PMLParserPROCESS) {
			var _ri = p.GetErrorHandler().RecoverInline(p)

			localctx.(*CreateProhibitionStatementContext).entity = _ri
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}
	{
		p.SetState(310)
		p.Match(PMLParserPROHIBITION)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(311)

		var _x = p.expression(0)

		localctx.(*CreateProhibitionStatementContext).name = _x
	}
	{
		p.SetState(312)
		p.Match(PMLParserDENY)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(313)

		var _x = p.expression(0)

		localctx.(*CreateProhibitionStatementContext).node = _x
	}
	p.SetState(316)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserPROCESS {
		{
			p.SetState(314)
			p.Match(PMLParserPROCESS)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(315)

			var _x = p.expression(0)

			localctx.(*CreateProhibitionStatementContext).process = _x
		}

	}
	{
		p.SetState(318)
		p.Match(PMLParserARSET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(319)

		var _x = p.expression(0)

		localctx.(*CreateProhibitionStatementContext).arset = _x
	}
	p.SetState(322)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserINCLUDE {
		{
			p.SetState(320)
			p.Match(PMLParserINCLUDE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(321)

			var _x = p.expression(0)

			localctx.(*CreateProhibitionStatementContext).inclusionSet = _x
		}

	}
	p.SetState(326)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserEXCLUDE {
		{
			p.SetState(324)
			p.Match(PMLParserEXCLUDE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(325)

			var _x = p.expression(0)

			localctx.(*CreateProhibitionStatementContext).exclusionSet = _x
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ISetNodePropertiesStatementContext is an interface to support dynamic dispatch.
type ISetNodePropertiesStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetName returns the name rule contexts.
	GetName() IExpressionContext

	// GetProperties returns the properties rule contexts.
	GetProperties() IExpressionContext

	// SetName sets the name rule contexts.
	SetName(IExpressionContext)

	// SetProperties sets the properties rule contexts.
	SetProperties(IExpressionContext)

	// Getter signatures
	SET_PROPERTIES() antlr.TerminalNode
	OF() antlr.TerminalNode
	TO() antlr.TerminalNode
	AllExpression() []IExpressionContext
	Expression(i int) IExpressionContext

	// IsSetNodePropertiesStatementContext differentiates from other interfaces.
	IsSetNodePropertiesStatementContext()
}

type SetNodePropertiesStatementContext struct {
	antlr.BaseParserRuleContext
	parser     antlr.Parser
	name       IExpressionContext
	properties IExpressionContext
}

func NewEmptySetNodePropertiesStatementContext() *SetNodePropertiesStatementContext {
	var p = new(SetNodePropertiesStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_setNodePropertiesStatement
	return p
}

func InitEmptySetNodePropertiesStatementContext(p *SetNodePropertiesStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_setNodePropertiesStatement
}

func (*SetNodePropertiesStatementContext) IsSetNodePropertiesStatementContext() {}

func NewSetNodePropertiesStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SetNodePropertiesStatementContext {
	var p = new(SetNodePropertiesStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_setNodePropertiesStatement

	return p
}

func (s *SetNodePropertiesStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *SetNodePropertiesStatementContext) GetName() IExpressionContext { return s.name }

func (s *SetNodePropertiesStatementContext) GetProperties() IExpressionContext { return s.properties }

func (s *SetNodePropertiesStatementContext) SetName(v IExpressionContext) { s.name = v }

func (s *SetNodePropertiesStatementContext) SetProperties(v IExpressionContext) { s.properties = v }

func (s *SetNodePropertiesStatementContext) SET_PROPERTIES() antlr.TerminalNode {
	return s.GetToken(PMLParserSET_PROPERTIES, 0)
}

func (s *SetNodePropertiesStatementContext) OF() antlr.TerminalNode {
	return s.GetToken(PMLParserOF, 0)
}

func (s *SetNodePropertiesStatementContext) TO() antlr.TerminalNode {
	return s.GetToken(PMLParserTO, 0)
}

func (s *SetNodePropertiesStatementContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *SetNodePropertiesStatementContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *SetNodePropertiesStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SetNodePropertiesStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *SetNodePropertiesStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterSetNodePropertiesStatement(s)
	}
}

func (s *SetNodePropertiesStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitSetNodePropertiesStatement(s)
	}
}

func (s *SetNodePropertiesStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitSetNodePropertiesStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) SetNodePropertiesStatement() (localctx ISetNodePropertiesStatementContext) {
	localctx = NewSetNodePropertiesStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 38, PMLParserRULE_setNodePropertiesStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(328)
		p.Match(PMLParserSET_PROPERTIES)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(329)
		p.Match(PMLParserOF)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(330)

		var _x = p.expression(0)

		localctx.(*SetNodePropertiesStatementContext).name = _x
	}
	{
		p.SetState(331)
		p.Match(PMLParserTO)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(332)

		var _x = p.expression(0)

		localctx.(*SetNodePropertiesStatementContext).properties = _x
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IAssignStatementContext is an interface to support dynamic dispatch.
type IAssignStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetAscendantNode returns the ascendantNode rule contexts.
	GetAscendantNode() IExpressionContext

	// GetDescendantNodes returns the descendantNodes rule contexts.
	GetDescendantNodes() IExpressionContext

	// SetAscendantNode sets the ascendantNode rule contexts.
	SetAscendantNode(IExpressionContext)

	// SetDescendantNodes sets the descendantNodes rule contexts.
	SetDescendantNodes(IExpressionContext)

	// Getter signatures
	ASSIGN() antlr.TerminalNode
	TO() antlr.TerminalNode
	AllExpression() []IExpressionContext
	Expression(i int) IExpressionContext

	// IsAssignStatementContext differentiates from other interfaces.
	IsAssignStatementContext()
}

type AssignStatementContext struct {
	antlr.BaseParserRuleContext
	parser          antlr.Parser
	ascendantNode   IExpressionContext
	descendantNodes IExpressionContext
}

func NewEmptyAssignStatementContext() *AssignStatementContext {
	var p = new(AssignStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_assignStatement
	return p
}

func InitEmptyAssignStatementContext(p *AssignStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_assignStatement
}

func (*AssignStatementContext) IsAssignStatementContext() {}

func NewAssignStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *AssignStatementContext {
	var p = new(AssignStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_assignStatement

	return p
}

func (s *AssignStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *AssignStatementContext) GetAscendantNode() IExpressionContext { return s.ascendantNode }

func (s *AssignStatementContext) GetDescendantNodes() IExpressionContext { return s.descendantNodes }

func (s *AssignStatementContext) SetAscendantNode(v IExpressionContext) { s.ascendantNode = v }

func (s *AssignStatementContext) SetDescendantNodes(v IExpressionContext) { s.descendantNodes = v }

func (s *AssignStatementContext) ASSIGN() antlr.TerminalNode {
	return s.GetToken(PMLParserASSIGN, 0)
}

func (s *AssignStatementContext) TO() antlr.TerminalNode {
	return s.GetToken(PMLParserTO, 0)
}

func (s *AssignStatementContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *AssignStatementContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *AssignStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AssignStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *AssignStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterAssignStatement(s)
	}
}

func (s *AssignStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitAssignStatement(s)
	}
}

func (s *AssignStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitAssignStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) AssignStatement() (localctx IAssignStatementContext) {
	localctx = NewAssignStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 40, PMLParserRULE_assignStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(334)
		p.Match(PMLParserASSIGN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(335)

		var _x = p.expression(0)

		localctx.(*AssignStatementContext).ascendantNode = _x
	}
	{
		p.SetState(336)
		p.Match(PMLParserTO)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(337)

		var _x = p.expression(0)

		localctx.(*AssignStatementContext).descendantNodes = _x
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IDeassignStatementContext is an interface to support dynamic dispatch.
type IDeassignStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetAscendantNode returns the ascendantNode rule contexts.
	GetAscendantNode() IExpressionContext

	// GetDescendantNodes returns the descendantNodes rule contexts.
	GetDescendantNodes() IExpressionContext

	// SetAscendantNode sets the ascendantNode rule contexts.
	SetAscendantNode(IExpressionContext)

	// SetDescendantNodes sets the descendantNodes rule contexts.
	SetDescendantNodes(IExpressionContext)

	// Getter signatures
	DEASSIGN() antlr.TerminalNode
	FROM() antlr.TerminalNode
	AllExpression() []IExpressionContext
	Expression(i int) IExpressionContext

	// IsDeassignStatementContext differentiates from other interfaces.
	IsDeassignStatementContext()
}

type DeassignStatementContext struct {
	antlr.BaseParserRuleContext
	parser          antlr.Parser
	ascendantNode   IExpressionContext
	descendantNodes IExpressionContext
}

func NewEmptyDeassignStatementContext() *DeassignStatementContext {
	var p = new(DeassignStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_deassignStatement
	return p
}

func InitEmptyDeassignStatementContext(p *DeassignStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_deassignStatement
}

func (*DeassignStatementContext) IsDeassignStatementContext() {}

func NewDeassignStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *DeassignStatementContext {
	var p = new(DeassignStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_deassignStatement

	return p
}

func (s *DeassignStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *DeassignStatementContext) GetAscendantNode() IExpressionContext { return s.ascendantNode }

func (s *DeassignStatementContext) GetDescendantNodes() IExpressionContext { return s.descendantNodes }

func (s *DeassignStatementContext) SetAscendantNode(v IExpressionContext) { s.ascendantNode = v }

func (s *DeassignStatementContext) SetDescendantNodes(v IExpressionContext) { s.descendantNodes = v }

func (s *DeassignStatementContext) DEASSIGN() antlr.TerminalNode {
	return s.GetToken(PMLParserDEASSIGN, 0)
}

func (s *DeassignStatementContext) FROM() antlr.TerminalNode {
	return s.GetToken(PMLParserFROM, 0)
}

func (s *DeassignStatementContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *DeassignStatementContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *DeassignStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DeassignStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *DeassignStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterDeassignStatement(s)
	}
}

func (s *DeassignStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitDeassignStatement(s)
	}
}

func (s *DeassignStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitDeassignStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) DeassignStatement() (localctx IDeassignStatementContext) {
	localctx = NewDeassignStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 42, PMLParserRULE_deassignStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(339)
		p.Match(PMLParserDEASSIGN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(340)

		var _x = p.expression(0)

		localctx.(*DeassignStatementContext).ascendantNode = _x
	}
	{
		p.SetState(341)
		p.Match(PMLParserFROM)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(342)

		var _x = p.expression(0)

		localctx.(*DeassignStatementContext).descendantNodes = _x
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IAssociateStatementContext is an interface to support dynamic dispatch.
type IAssociateStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetUa returns the ua rule contexts.
	GetUa() IExpressionContext

	// GetTarget returns the target rule contexts.
	GetTarget() IExpressionContext

	// GetAccessRights returns the accessRights rule contexts.
	GetAccessRights() IExpressionContext

	// SetUa sets the ua rule contexts.
	SetUa(IExpressionContext)

	// SetTarget sets the target rule contexts.
	SetTarget(IExpressionContext)

	// SetAccessRights sets the accessRights rule contexts.
	SetAccessRights(IExpressionContext)

	// Getter signatures
	ASSOCIATE() antlr.TerminalNode
	TO() antlr.TerminalNode
	WITH() antlr.TerminalNode
	AllExpression() []IExpressionContext
	Expression(i int) IExpressionContext

	// IsAssociateStatementContext differentiates from other interfaces.
	IsAssociateStatementContext()
}

type AssociateStatementContext struct {
	antlr.BaseParserRuleContext
	parser       antlr.Parser
	ua           IExpressionContext
	target       IExpressionContext
	accessRights IExpressionContext
}

func NewEmptyAssociateStatementContext() *AssociateStatementContext {
	var p = new(AssociateStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_associateStatement
	return p
}

func InitEmptyAssociateStatementContext(p *AssociateStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_associateStatement
}

func (*AssociateStatementContext) IsAssociateStatementContext() {}

func NewAssociateStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *AssociateStatementContext {
	var p = new(AssociateStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_associateStatement

	return p
}

func (s *AssociateStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *AssociateStatementContext) GetUa() IExpressionContext { return s.ua }

func (s *AssociateStatementContext) GetTarget() IExpressionContext { return s.target }

func (s *AssociateStatementContext) GetAccessRights() IExpressionContext { return s.accessRights }

func (s *AssociateStatementContext) SetUa(v IExpressionContext) { s.ua = v }

func (s *AssociateStatementContext) SetTarget(v IExpressionContext) { s.target = v }

func (s *AssociateStatementContext) SetAccessRights(v IExpressionContext) { s.accessRights = v }

func (s *AssociateStatementContext) ASSOCIATE() antlr.TerminalNode {
	return s.GetToken(PMLParserASSOCIATE, 0)
}

func (s *AssociateStatementContext) TO() antlr.TerminalNode {
	return s.GetToken(PMLParserTO, 0)
}

func (s *AssociateStatementContext) WITH() antlr.TerminalNode {
	return s.GetToken(PMLParserWITH, 0)
}

func (s *AssociateStatementContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *AssociateStatementContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *AssociateStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AssociateStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *AssociateStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterAssociateStatement(s)
	}
}

func (s *AssociateStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitAssociateStatement(s)
	}
}

func (s *AssociateStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitAssociateStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) AssociateStatement() (localctx IAssociateStatementContext) {
	localctx = NewAssociateStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 44, PMLParserRULE_associateStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(344)
		p.Match(PMLParserASSOCIATE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(345)

		var _x = p.expression(0)

		localctx.(*AssociateStatementContext).ua = _x
	}
	{
		p.SetState(346)
		p.Match(PMLParserTO)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(347)

		var _x = p.expression(0)

		localctx.(*AssociateStatementContext).target = _x
	}
	{
		p.SetState(348)
		p.Match(PMLParserWITH)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(349)

		var _x = p.expression(0)

		localctx.(*AssociateStatementContext).accessRights = _x
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IDissociateStatementContext is an interface to support dynamic dispatch.
type IDissociateStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetUa returns the ua rule contexts.
	GetUa() IExpressionContext

	// GetTarget returns the target rule contexts.
	GetTarget() IExpressionContext

	// SetUa sets the ua rule contexts.
	SetUa(IExpressionContext)

	// SetTarget sets the target rule contexts.
	SetTarget(IExpressionContext)

	// Getter signatures
	DISSOCIATE() antlr.TerminalNode
	FROM() antlr.TerminalNode
	AllExpression() []IExpressionContext
	Expression(i int) IExpressionContext

	// IsDissociateStatementContext differentiates from other interfaces.
	IsDissociateStatementContext()
}

type DissociateStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
	ua     IExpressionContext
	target IExpressionContext
}

func NewEmptyDissociateStatementContext() *DissociateStatementContext {
	var p = new(DissociateStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_dissociateStatement
	return p
}

func InitEmptyDissociateStatementContext(p *DissociateStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_dissociateStatement
}

func (*DissociateStatementContext) IsDissociateStatementContext() {}

func NewDissociateStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *DissociateStatementContext {
	var p = new(DissociateStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_dissociateStatement

	return p
}

func (s *DissociateStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *DissociateStatementContext) GetUa() IExpressionContext { return s.ua }

func (s *DissociateStatementContext) GetTarget() IExpressionContext { return s.target }

func (s *DissociateStatementContext) SetUa(v IExpressionContext) { s.ua = v }

func (s *DissociateStatementContext) SetTarget(v IExpressionContext) { s.target = v }

func (s *DissociateStatementContext) DISSOCIATE() antlr.TerminalNode {
	return s.GetToken(PMLParserDISSOCIATE, 0)
}

func (s *DissociateStatementContext) FROM() antlr.TerminalNode {
	return s.GetToken(PMLParserFROM, 0)
}

func (s *DissociateStatementContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *DissociateStatementContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *DissociateStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DissociateStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *DissociateStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterDissociateStatement(s)
	}
}

func (s *DissociateStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitDissociateStatement(s)
	}
}

func (s *DissociateStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitDissociateStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) DissociateStatement() (localctx IDissociateStatementContext) {
	localctx = NewDissociateStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 46, PMLParserRULE_dissociateStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(351)
		p.Match(PMLParserDISSOCIATE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(352)

		var _x = p.expression(0)

		localctx.(*DissociateStatementContext).ua = _x
	}
	{
		p.SetState(353)
		p.Match(PMLParserFROM)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(354)

		var _x = p.expression(0)

		localctx.(*DissociateStatementContext).target = _x
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ISetResourceAccessRightsStatementContext is an interface to support dynamic dispatch.
type ISetResourceAccessRightsStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetAccessRightsArr returns the accessRightsArr rule contexts.
	GetAccessRightsArr() IExpressionContext

	// SetAccessRightsArr sets the accessRightsArr rule contexts.
	SetAccessRightsArr(IExpressionContext)

	// Getter signatures
	SET_RESOURCE_ACCESS_RIGHTS() antlr.TerminalNode
	Expression() IExpressionContext

	// IsSetResourceAccessRightsStatementContext differentiates from other interfaces.
	IsSetResourceAccessRightsStatementContext()
}

type SetResourceAccessRightsStatementContext struct {
	antlr.BaseParserRuleContext
	parser          antlr.Parser
	accessRightsArr IExpressionContext
}

func NewEmptySetResourceAccessRightsStatementContext() *SetResourceAccessRightsStatementContext {
	var p = new(SetResourceAccessRightsStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_setResourceAccessRightsStatement
	return p
}

func InitEmptySetResourceAccessRightsStatementContext(p *SetResourceAccessRightsStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_setResourceAccessRightsStatement
}

func (*SetResourceAccessRightsStatementContext) IsSetResourceAccessRightsStatementContext() {}

func NewSetResourceAccessRightsStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SetResourceAccessRightsStatementContext {
	var p = new(SetResourceAccessRightsStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_setResourceAccessRightsStatement

	return p
}

func (s *SetResourceAccessRightsStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *SetResourceAccessRightsStatementContext) GetAccessRightsArr() IExpressionContext {
	return s.accessRightsArr
}

func (s *SetResourceAccessRightsStatementContext) SetAccessRightsArr(v IExpressionContext) {
	s.accessRightsArr = v
}

func (s *SetResourceAccessRightsStatementContext) SET_RESOURCE_ACCESS_RIGHTS() antlr.TerminalNode {
	return s.GetToken(PMLParserSET_RESOURCE_ACCESS_RIGHTS, 0)
}

func (s *SetResourceAccessRightsStatementContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *SetResourceAccessRightsStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SetResourceAccessRightsStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *SetResourceAccessRightsStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterSetResourceAccessRightsStatement(s)
	}
}

func (s *SetResourceAccessRightsStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitSetResourceAccessRightsStatement(s)
	}
}

func (s *SetResourceAccessRightsStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitSetResourceAccessRightsStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) SetResourceAccessRightsStatement() (localctx ISetResourceAccessRightsStatementContext) {
	localctx = NewSetResourceAccessRightsStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 48, PMLParserRULE_setResourceAccessRightsStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(356)
		p.Match(PMLParserSET_RESOURCE_ACCESS_RIGHTS)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(357)

		var _x = p.expression(0)

		localctx.(*SetResourceAccessRightsStatementContext).accessRightsArr = _x
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IDeleteStatementContext is an interface to support dynamic dispatch.
type IDeleteStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	DELETE() antlr.TerminalNode
	DeleteType() IDeleteTypeContext
	Expression() IExpressionContext
	IF_EXISTS() antlr.TerminalNode

	// IsDeleteStatementContext differentiates from other interfaces.
	IsDeleteStatementContext()
}

type DeleteStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyDeleteStatementContext() *DeleteStatementContext {
	var p = new(DeleteStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_deleteStatement
	return p
}

func InitEmptyDeleteStatementContext(p *DeleteStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_deleteStatement
}

func (*DeleteStatementContext) IsDeleteStatementContext() {}

func NewDeleteStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *DeleteStatementContext {
	var p = new(DeleteStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_deleteStatement

	return p
}

func (s *DeleteStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *DeleteStatementContext) DELETE() antlr.TerminalNode {
	return s.GetToken(PMLParserDELETE, 0)
}

func (s *DeleteStatementContext) DeleteType() IDeleteTypeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDeleteTypeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDeleteTypeContext)
}

func (s *DeleteStatementContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *DeleteStatementContext) IF_EXISTS() antlr.TerminalNode {
	return s.GetToken(PMLParserIF_EXISTS, 0)
}

func (s *DeleteStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DeleteStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *DeleteStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterDeleteStatement(s)
	}
}

func (s *DeleteStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitDeleteStatement(s)
	}
}

func (s *DeleteStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitDeleteStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) DeleteStatement() (localctx IDeleteStatementContext) {
	localctx = NewDeleteStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 50, PMLParserRULE_deleteStatement)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(359)
		p.Match(PMLParserDELETE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(361)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserIF_EXISTS {
		{
			p.SetState(360)
			p.Match(PMLParserIF_EXISTS)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	}
	{
		p.SetState(363)
		p.DeleteType()
	}
	{
		p.SetState(364)
		p.expression(0)
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IDeleteTypeContext is an interface to support dynamic dispatch.
type IDeleteTypeContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsDeleteTypeContext differentiates from other interfaces.
	IsDeleteTypeContext()
}

type DeleteTypeContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyDeleteTypeContext() *DeleteTypeContext {
	var p = new(DeleteTypeContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_deleteType
	return p
}

func InitEmptyDeleteTypeContext(p *DeleteTypeContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_deleteType
}

func (*DeleteTypeContext) IsDeleteTypeContext() {}

func NewDeleteTypeContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *DeleteTypeContext {
	var p = new(DeleteTypeContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_deleteType

	return p
}

func (s *DeleteTypeContext) GetParser() antlr.Parser { return s.parser }

func (s *DeleteTypeContext) CopyAll(ctx *DeleteTypeContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *DeleteTypeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DeleteTypeContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type DeleteNodeContext struct {
	DeleteTypeContext
}

func NewDeleteNodeContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *DeleteNodeContext {
	var p = new(DeleteNodeContext)

	InitEmptyDeleteTypeContext(&p.DeleteTypeContext)
	p.parser = parser
	p.CopyAll(ctx.(*DeleteTypeContext))

	return p
}

func (s *DeleteNodeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DeleteNodeContext) NODE() antlr.TerminalNode {
	return s.GetToken(PMLParserNODE, 0)
}

func (s *DeleteNodeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterDeleteNode(s)
	}
}

func (s *DeleteNodeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitDeleteNode(s)
	}
}

func (s *DeleteNodeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitDeleteNode(s)

	default:
		return t.VisitChildren(s)
	}
}

type DeleteOperationContext struct {
	DeleteTypeContext
}

func NewDeleteOperationContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *DeleteOperationContext {
	var p = new(DeleteOperationContext)

	InitEmptyDeleteTypeContext(&p.DeleteTypeContext)
	p.parser = parser
	p.CopyAll(ctx.(*DeleteTypeContext))

	return p
}

func (s *DeleteOperationContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DeleteOperationContext) OPERATION() antlr.TerminalNode {
	return s.GetToken(PMLParserOPERATION, 0)
}

func (s *DeleteOperationContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterDeleteOperation(s)
	}
}

func (s *DeleteOperationContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitDeleteOperation(s)
	}
}

func (s *DeleteOperationContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitDeleteOperation(s)

	default:
		return t.VisitChildren(s)
	}
}

type DeleteProhibitionContext struct {
	DeleteTypeContext
}

func NewDeleteProhibitionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *DeleteProhibitionContext {
	var p = new(DeleteProhibitionContext)

	InitEmptyDeleteTypeContext(&p.DeleteTypeContext)
	p.parser = parser
	p.CopyAll(ctx.(*DeleteTypeContext))

	return p
}

func (s *DeleteProhibitionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DeleteProhibitionContext) PROHIBITION() antlr.TerminalNode {
	return s.GetToken(PMLParserPROHIBITION, 0)
}

func (s *DeleteProhibitionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterDeleteProhibition(s)
	}
}

func (s *DeleteProhibitionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitDeleteProhibition(s)
	}
}

func (s *DeleteProhibitionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitDeleteProhibition(s)

	default:
		return t.VisitChildren(s)
	}
}

type DeleteObligationContext struct {
	DeleteTypeContext
}

func NewDeleteObligationContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *DeleteObligationContext {
	var p = new(DeleteObligationContext)

	InitEmptyDeleteTypeContext(&p.DeleteTypeContext)
	p.parser = parser
	p.CopyAll(ctx.(*DeleteTypeContext))

	return p
}

func (s *DeleteObligationContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DeleteObligationContext) OBLIGATION() antlr.TerminalNode {
	return s.GetToken(PMLParserOBLIGATION, 0)
}

func (s *DeleteObligationContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterDeleteObligation(s)
	}
}

func (s *DeleteObligationContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitDeleteObligation(s)
	}
}

func (s *DeleteObligationContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitDeleteObligation(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) DeleteType() (localctx IDeleteTypeContext) {
	localctx = NewDeleteTypeContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 52, PMLParserRULE_deleteType)
	p.SetState(370)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case PMLParserNODE:
		localctx = NewDeleteNodeContext(p, localctx)
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(366)
			p.Match(PMLParserNODE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case PMLParserOBLIGATION:
		localctx = NewDeleteObligationContext(p, localctx)
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(367)
			p.Match(PMLParserOBLIGATION)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case PMLParserPROHIBITION:
		localctx = NewDeleteProhibitionContext(p, localctx)
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(368)
			p.Match(PMLParserPROHIBITION)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case PMLParserOPERATION:
		localctx = NewDeleteOperationContext(p, localctx)
		p.EnterOuterAlt(localctx, 4)
		{
			p.SetState(369)
			p.Match(PMLParserOPERATION)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IVariableDeclarationStatementContext is an interface to support dynamic dispatch.
type IVariableDeclarationStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsVariableDeclarationStatementContext differentiates from other interfaces.
	IsVariableDeclarationStatementContext()
}

type VariableDeclarationStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyVariableDeclarationStatementContext() *VariableDeclarationStatementContext {
	var p = new(VariableDeclarationStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_variableDeclarationStatement
	return p
}

func InitEmptyVariableDeclarationStatementContext(p *VariableDeclarationStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_variableDeclarationStatement
}

func (*VariableDeclarationStatementContext) IsVariableDeclarationStatementContext() {}

func NewVariableDeclarationStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *VariableDeclarationStatementContext {
	var p = new(VariableDeclarationStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_variableDeclarationStatement

	return p
}

func (s *VariableDeclarationStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *VariableDeclarationStatementContext) CopyAll(ctx *VariableDeclarationStatementContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *VariableDeclarationStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *VariableDeclarationStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type VarDeclarationContext struct {
	VariableDeclarationStatementContext
}

func NewVarDeclarationContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *VarDeclarationContext {
	var p = new(VarDeclarationContext)

	InitEmptyVariableDeclarationStatementContext(&p.VariableDeclarationStatementContext)
	p.parser = parser
	p.CopyAll(ctx.(*VariableDeclarationStatementContext))

	return p
}

func (s *VarDeclarationContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *VarDeclarationContext) VAR() antlr.TerminalNode {
	return s.GetToken(PMLParserVAR, 0)
}

func (s *VarDeclarationContext) AllVarSpec() []IVarSpecContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IVarSpecContext); ok {
			len++
		}
	}

	tst := make([]IVarSpecContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IVarSpecContext); ok {
			tst[i] = t.(IVarSpecContext)
			i++
		}
	}

	return tst
}

func (s *VarDeclarationContext) VarSpec(i int) IVarSpecContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IVarSpecContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IVarSpecContext)
}

func (s *VarDeclarationContext) OPEN_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_PAREN, 0)
}

func (s *VarDeclarationContext) CLOSE_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_PAREN, 0)
}

func (s *VarDeclarationContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterVarDeclaration(s)
	}
}

func (s *VarDeclarationContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitVarDeclaration(s)
	}
}

func (s *VarDeclarationContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitVarDeclaration(s)

	default:
		return t.VisitChildren(s)
	}
}

type ShortDeclarationContext struct {
	VariableDeclarationStatementContext
}

func NewShortDeclarationContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ShortDeclarationContext {
	var p = new(ShortDeclarationContext)

	InitEmptyVariableDeclarationStatementContext(&p.VariableDeclarationStatementContext)
	p.parser = parser
	p.CopyAll(ctx.(*VariableDeclarationStatementContext))

	return p
}

func (s *ShortDeclarationContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ShortDeclarationContext) ID() antlr.TerminalNode {
	return s.GetToken(PMLParserID, 0)
}

func (s *ShortDeclarationContext) DECLARE_ASSIGN() antlr.TerminalNode {
	return s.GetToken(PMLParserDECLARE_ASSIGN, 0)
}

func (s *ShortDeclarationContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ShortDeclarationContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterShortDeclaration(s)
	}
}

func (s *ShortDeclarationContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitShortDeclaration(s)
	}
}

func (s *ShortDeclarationContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitShortDeclaration(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) VariableDeclarationStatement() (localctx IVariableDeclarationStatementContext) {
	localctx = NewVariableDeclarationStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 54, PMLParserRULE_variableDeclarationStatement)
	var _la int

	p.SetState(387)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case PMLParserVAR:
		localctx = NewVarDeclarationContext(p, localctx)
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(372)
			p.Match(PMLParserVAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		p.SetState(382)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}

		switch p.GetTokenStream().LA(1) {
		case PMLParserID:
			{
				p.SetState(373)
				p.VarSpec()
			}

		case PMLParserOPEN_PAREN:
			{
				p.SetState(374)
				p.Match(PMLParserOPEN_PAREN)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			p.SetState(378)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}
			_la = p.GetTokenStream().LA(1)

			for _la == PMLParserID {
				{
					p.SetState(375)
					p.VarSpec()
				}

				p.SetState(380)
				p.GetErrorHandler().Sync(p)
				if p.HasError() {
					goto errorExit
				}
				_la = p.GetTokenStream().LA(1)
			}
			{
				p.SetState(381)
				p.Match(PMLParserCLOSE_PAREN)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}

		default:
			p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
			goto errorExit
		}

	case PMLParserID:
		localctx = NewShortDeclarationContext(p, localctx)
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(384)
			p.Match(PMLParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(385)
			p.Match(PMLParserDECLARE_ASSIGN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(386)
			p.expression(0)
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IVarSpecContext is an interface to support dynamic dispatch.
type IVarSpecContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	ID() antlr.TerminalNode
	ASSIGN_EQUALS() antlr.TerminalNode
	Expression() IExpressionContext

	// IsVarSpecContext differentiates from other interfaces.
	IsVarSpecContext()
}

type VarSpecContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyVarSpecContext() *VarSpecContext {
	var p = new(VarSpecContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_varSpec
	return p
}

func InitEmptyVarSpecContext(p *VarSpecContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_varSpec
}

func (*VarSpecContext) IsVarSpecContext() {}

func NewVarSpecContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *VarSpecContext {
	var p = new(VarSpecContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_varSpec

	return p
}

func (s *VarSpecContext) GetParser() antlr.Parser { return s.parser }

func (s *VarSpecContext) ID() antlr.TerminalNode {
	return s.GetToken(PMLParserID, 0)
}

func (s *VarSpecContext) ASSIGN_EQUALS() antlr.TerminalNode {
	return s.GetToken(PMLParserASSIGN_EQUALS, 0)
}

func (s *VarSpecContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *VarSpecContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *VarSpecContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *VarSpecContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterVarSpec(s)
	}
}

func (s *VarSpecContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitVarSpec(s)
	}
}

func (s *VarSpecContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitVarSpec(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) VarSpec() (localctx IVarSpecContext) {
	localctx = NewVarSpecContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 56, PMLParserRULE_varSpec)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(389)
		p.Match(PMLParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(390)
		p.Match(PMLParserASSIGN_EQUALS)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(391)
		p.expression(0)
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IVariableAssignmentStatementContext is an interface to support dynamic dispatch.
type IVariableAssignmentStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	ID() antlr.TerminalNode
	ASSIGN_EQUALS() antlr.TerminalNode
	Expression() IExpressionContext
	PLUS() antlr.TerminalNode

	// IsVariableAssignmentStatementContext differentiates from other interfaces.
	IsVariableAssignmentStatementContext()
}

type VariableAssignmentStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyVariableAssignmentStatementContext() *VariableAssignmentStatementContext {
	var p = new(VariableAssignmentStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_variableAssignmentStatement
	return p
}

func InitEmptyVariableAssignmentStatementContext(p *VariableAssignmentStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_variableAssignmentStatement
}

func (*VariableAssignmentStatementContext) IsVariableAssignmentStatementContext() {}

func NewVariableAssignmentStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *VariableAssignmentStatementContext {
	var p = new(VariableAssignmentStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_variableAssignmentStatement

	return p
}

func (s *VariableAssignmentStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *VariableAssignmentStatementContext) ID() antlr.TerminalNode {
	return s.GetToken(PMLParserID, 0)
}

func (s *VariableAssignmentStatementContext) ASSIGN_EQUALS() antlr.TerminalNode {
	return s.GetToken(PMLParserASSIGN_EQUALS, 0)
}

func (s *VariableAssignmentStatementContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *VariableAssignmentStatementContext) PLUS() antlr.TerminalNode {
	return s.GetToken(PMLParserPLUS, 0)
}

func (s *VariableAssignmentStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *VariableAssignmentStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *VariableAssignmentStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterVariableAssignmentStatement(s)
	}
}

func (s *VariableAssignmentStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitVariableAssignmentStatement(s)
	}
}

func (s *VariableAssignmentStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitVariableAssignmentStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) VariableAssignmentStatement() (localctx IVariableAssignmentStatementContext) {
	localctx = NewVariableAssignmentStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 58, PMLParserRULE_variableAssignmentStatement)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(393)
		p.Match(PMLParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(395)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserPLUS {
		{
			p.SetState(394)
			p.Match(PMLParserPLUS)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	}
	{
		p.SetState(397)
		p.Match(PMLParserASSIGN_EQUALS)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(398)
		p.expression(0)
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IAdminOpDefinitionStatementContext is an interface to support dynamic dispatch.
type IAdminOpDefinitionStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AdminOpSignature() IAdminOpSignatureContext
	StatementBlock() IStatementBlockContext

	// IsAdminOpDefinitionStatementContext differentiates from other interfaces.
	IsAdminOpDefinitionStatementContext()
}

type AdminOpDefinitionStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyAdminOpDefinitionStatementContext() *AdminOpDefinitionStatementContext {
	var p = new(AdminOpDefinitionStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_adminOpDefinitionStatement
	return p
}

func InitEmptyAdminOpDefinitionStatementContext(p *AdminOpDefinitionStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_adminOpDefinitionStatement
}

func (*AdminOpDefinitionStatementContext) IsAdminOpDefinitionStatementContext() {}

func NewAdminOpDefinitionStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *AdminOpDefinitionStatementContext {
	var p = new(AdminOpDefinitionStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_adminOpDefinitionStatement

	return p
}

func (s *AdminOpDefinitionStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *AdminOpDefinitionStatementContext) AdminOpSignature() IAdminOpSignatureContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IAdminOpSignatureContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IAdminOpSignatureContext)
}

func (s *AdminOpDefinitionStatementContext) StatementBlock() IStatementBlockContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IStatementBlockContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IStatementBlockContext)
}

func (s *AdminOpDefinitionStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AdminOpDefinitionStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *AdminOpDefinitionStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterAdminOpDefinitionStatement(s)
	}
}

func (s *AdminOpDefinitionStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitAdminOpDefinitionStatement(s)
	}
}

func (s *AdminOpDefinitionStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitAdminOpDefinitionStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) AdminOpDefinitionStatement() (localctx IAdminOpDefinitionStatementContext) {
	localctx = NewAdminOpDefinitionStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 60, PMLParserRULE_adminOpDefinitionStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(400)
		p.AdminOpSignature()
	}
	{
		p.SetState(401)
		p.StatementBlock()
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IQueryOpDefinitionStatementContext is an interface to support dynamic dispatch.
type IQueryOpDefinitionStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	QueryOpSignature() IQueryOpSignatureContext
	BasicStatementBlock() IBasicStatementBlockContext

	// IsQueryOpDefinitionStatementContext differentiates from other interfaces.
	IsQueryOpDefinitionStatementContext()
}

type QueryOpDefinitionStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyQueryOpDefinitionStatementContext() *QueryOpDefinitionStatementContext {
	var p = new(QueryOpDefinitionStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_queryOpDefinitionStatement
	return p
}

func InitEmptyQueryOpDefinitionStatementContext(p *QueryOpDefinitionStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_queryOpDefinitionStatement
}

func (*QueryOpDefinitionStatementContext) IsQueryOpDefinitionStatementContext() {}

func NewQueryOpDefinitionStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *QueryOpDefinitionStatementContext {
	var p = new(QueryOpDefinitionStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_queryOpDefinitionStatement

	return p
}

func (s *QueryOpDefinitionStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *QueryOpDefinitionStatementContext) QueryOpSignature() IQueryOpSignatureContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IQueryOpSignatureContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IQueryOpSignatureContext)
}

func (s *QueryOpDefinitionStatementContext) BasicStatementBlock() IBasicStatementBlockContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBasicStatementBlockContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBasicStatementBlockContext)
}

func (s *QueryOpDefinitionStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *QueryOpDefinitionStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *QueryOpDefinitionStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterQueryOpDefinitionStatement(s)
	}
}

func (s *QueryOpDefinitionStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitQueryOpDefinitionStatement(s)
	}
}

func (s *QueryOpDefinitionStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitQueryOpDefinitionStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) QueryOpDefinitionStatement() (localctx IQueryOpDefinitionStatementContext) {
	localctx = NewQueryOpDefinitionStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 62, PMLParserRULE_queryOpDefinitionStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(403)
		p.QueryOpSignature()
	}
	{
		p.SetState(404)
		p.BasicStatementBlock()
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IResourceOpDefinitionStatementContext is an interface to support dynamic dispatch.
type IResourceOpDefinitionStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	ResourceOpSignature() IResourceOpSignatureContext
	BasicStatementBlock() IBasicStatementBlockContext

	// IsResourceOpDefinitionStatementContext differentiates from other interfaces.
	IsResourceOpDefinitionStatementContext()
}

type ResourceOpDefinitionStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyResourceOpDefinitionStatementContext() *ResourceOpDefinitionStatementContext {
	var p = new(ResourceOpDefinitionStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_resourceOpDefinitionStatement
	return p
}

func InitEmptyResourceOpDefinitionStatementContext(p *ResourceOpDefinitionStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_resourceOpDefinitionStatement
}

func (*ResourceOpDefinitionStatementContext) IsResourceOpDefinitionStatementContext() {}

func NewResourceOpDefinitionStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ResourceOpDefinitionStatementContext {
	var p = new(ResourceOpDefinitionStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_resourceOpDefinitionStatement

	return p
}

func (s *ResourceOpDefinitionStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *ResourceOpDefinitionStatementContext) ResourceOpSignature() IResourceOpSignatureContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IResourceOpSignatureContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IResourceOpSignatureContext)
}

func (s *ResourceOpDefinitionStatementContext) BasicStatementBlock() IBasicStatementBlockContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBasicStatementBlockContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBasicStatementBlockContext)
}

func (s *ResourceOpDefinitionStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ResourceOpDefinitionStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ResourceOpDefinitionStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterResourceOpDefinitionStatement(s)
	}
}

func (s *ResourceOpDefinitionStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitResourceOpDefinitionStatement(s)
	}
}

func (s *ResourceOpDefinitionStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitResourceOpDefinitionStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) ResourceOpDefinitionStatement() (localctx IResourceOpDefinitionStatementContext) {
	localctx = NewResourceOpDefinitionStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 64, PMLParserRULE_resourceOpDefinitionStatement)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(406)
		p.ResourceOpSignature()
	}
	p.SetState(408)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserOPEN_CURLY {
		{
			p.SetState(407)
			p.BasicStatementBlock()
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IRoutineDefinitionStatementContext is an interface to support dynamic dispatch.
type IRoutineDefinitionStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	RoutineSignature() IRoutineSignatureContext
	StatementBlock() IStatementBlockContext

	// IsRoutineDefinitionStatementContext differentiates from other interfaces.
	IsRoutineDefinitionStatementContext()
}

type RoutineDefinitionStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyRoutineDefinitionStatementContext() *RoutineDefinitionStatementContext {
	var p = new(RoutineDefinitionStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_routineDefinitionStatement
	return p
}

func InitEmptyRoutineDefinitionStatementContext(p *RoutineDefinitionStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_routineDefinitionStatement
}

func (*RoutineDefinitionStatementContext) IsRoutineDefinitionStatementContext() {}

func NewRoutineDefinitionStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *RoutineDefinitionStatementContext {
	var p = new(RoutineDefinitionStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_routineDefinitionStatement

	return p
}

func (s *RoutineDefinitionStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *RoutineDefinitionStatementContext) RoutineSignature() IRoutineSignatureContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IRoutineSignatureContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IRoutineSignatureContext)
}

func (s *RoutineDefinitionStatementContext) StatementBlock() IStatementBlockContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IStatementBlockContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IStatementBlockContext)
}

func (s *RoutineDefinitionStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *RoutineDefinitionStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *RoutineDefinitionStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterRoutineDefinitionStatement(s)
	}
}

func (s *RoutineDefinitionStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitRoutineDefinitionStatement(s)
	}
}

func (s *RoutineDefinitionStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitRoutineDefinitionStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) RoutineDefinitionStatement() (localctx IRoutineDefinitionStatementContext) {
	localctx = NewRoutineDefinitionStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 66, PMLParserRULE_routineDefinitionStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(410)
		p.RoutineSignature()
	}
	{
		p.SetState(411)
		p.StatementBlock()
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IFunctionDefinitionStatementContext is an interface to support dynamic dispatch.
type IFunctionDefinitionStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	FunctionSignature() IFunctionSignatureContext
	BasicStatementBlock() IBasicStatementBlockContext

	// IsFunctionDefinitionStatementContext differentiates from other interfaces.
	IsFunctionDefinitionStatementContext()
}

type FunctionDefinitionStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyFunctionDefinitionStatementContext() *FunctionDefinitionStatementContext {
	var p = new(FunctionDefinitionStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_functionDefinitionStatement
	return p
}

func InitEmptyFunctionDefinitionStatementContext(p *FunctionDefinitionStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_functionDefinitionStatement
}

func (*FunctionDefinitionStatementContext) IsFunctionDefinitionStatementContext() {}

func NewFunctionDefinitionStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FunctionDefinitionStatementContext {
	var p = new(FunctionDefinitionStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_functionDefinitionStatement

	return p
}

func (s *FunctionDefinitionStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *FunctionDefinitionStatementContext) FunctionSignature() IFunctionSignatureContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFunctionSignatureContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFunctionSignatureContext)
}

func (s *FunctionDefinitionStatementContext) BasicStatementBlock() IBasicStatementBlockContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBasicStatementBlockContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBasicStatementBlockContext)
}

func (s *FunctionDefinitionStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FunctionDefinitionStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FunctionDefinitionStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterFunctionDefinitionStatement(s)
	}
}

func (s *FunctionDefinitionStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitFunctionDefinitionStatement(s)
	}
}

func (s *FunctionDefinitionStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitFunctionDefinitionStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) FunctionDefinitionStatement() (localctx IFunctionDefinitionStatementContext) {
	localctx = NewFunctionDefinitionStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 68, PMLParserRULE_functionDefinitionStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(413)
		p.FunctionSignature()
	}
	{
		p.SetState(414)
		p.BasicStatementBlock()
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IAdminOpSignatureContext is an interface to support dynamic dispatch.
type IAdminOpSignatureContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetReturnType returns the returnType rule contexts.
	GetReturnType() IVariableTypeContext

	// SetReturnType sets the returnType rule contexts.
	SetReturnType(IVariableTypeContext)

	// Getter signatures
	ADMIN_OP() antlr.TerminalNode
	ID() antlr.TerminalNode
	OPEN_PAREN() antlr.TerminalNode
	OperationFormalParamList() IOperationFormalParamListContext
	CLOSE_PAREN() antlr.TerminalNode
	AllAnnotations() []IAnnotationsContext
	Annotations(i int) IAnnotationsContext
	VariableType() IVariableTypeContext

	// IsAdminOpSignatureContext differentiates from other interfaces.
	IsAdminOpSignatureContext()
}

type AdminOpSignatureContext struct {
	antlr.BaseParserRuleContext
	parser     antlr.Parser
	returnType IVariableTypeContext
}

func NewEmptyAdminOpSignatureContext() *AdminOpSignatureContext {
	var p = new(AdminOpSignatureContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_adminOpSignature
	return p
}

func InitEmptyAdminOpSignatureContext(p *AdminOpSignatureContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_adminOpSignature
}

func (*AdminOpSignatureContext) IsAdminOpSignatureContext() {}

func NewAdminOpSignatureContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *AdminOpSignatureContext {
	var p = new(AdminOpSignatureContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_adminOpSignature

	return p
}

func (s *AdminOpSignatureContext) GetParser() antlr.Parser { return s.parser }

func (s *AdminOpSignatureContext) GetReturnType() IVariableTypeContext { return s.returnType }

func (s *AdminOpSignatureContext) SetReturnType(v IVariableTypeContext) { s.returnType = v }

func (s *AdminOpSignatureContext) ADMIN_OP() antlr.TerminalNode {
	return s.GetToken(PMLParserADMIN_OP, 0)
}

func (s *AdminOpSignatureContext) ID() antlr.TerminalNode {
	return s.GetToken(PMLParserID, 0)
}

func (s *AdminOpSignatureContext) OPEN_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_PAREN, 0)
}

func (s *AdminOpSignatureContext) OperationFormalParamList() IOperationFormalParamListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IOperationFormalParamListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IOperationFormalParamListContext)
}

func (s *AdminOpSignatureContext) CLOSE_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_PAREN, 0)
}

func (s *AdminOpSignatureContext) AllAnnotations() []IAnnotationsContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IAnnotationsContext); ok {
			len++
		}
	}

	tst := make([]IAnnotationsContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IAnnotationsContext); ok {
			tst[i] = t.(IAnnotationsContext)
			i++
		}
	}

	return tst
}

func (s *AdminOpSignatureContext) Annotations(i int) IAnnotationsContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IAnnotationsContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IAnnotationsContext)
}

func (s *AdminOpSignatureContext) VariableType() IVariableTypeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IVariableTypeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IVariableTypeContext)
}

func (s *AdminOpSignatureContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AdminOpSignatureContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *AdminOpSignatureContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterAdminOpSignature(s)
	}
}

func (s *AdminOpSignatureContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitAdminOpSignature(s)
	}
}

func (s *AdminOpSignatureContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitAdminOpSignature(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) AdminOpSignature() (localctx IAdminOpSignatureContext) {
	localctx = NewAdminOpSignatureContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 70, PMLParserRULE_adminOpSignature)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(419)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == PMLParserREQ_CAP || _la == PMLParserEVENT_CTX {
		{
			p.SetState(416)
			p.Annotations()
		}

		p.SetState(421)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(422)
		p.Match(PMLParserADMIN_OP)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(423)
		p.Match(PMLParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(424)
		p.Match(PMLParserOPEN_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(425)
		p.OperationFormalParamList()
	}
	{
		p.SetState(426)
		p.Match(PMLParserCLOSE_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(428)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if (int64((_la-26)) & ^0x3f) == 0 && ((int64(1)<<(_la-26))&282127878848513) != 0 {
		{
			p.SetState(427)

			var _x = p.VariableType()

			localctx.(*AdminOpSignatureContext).returnType = _x
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IQueryOpSignatureContext is an interface to support dynamic dispatch.
type IQueryOpSignatureContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetReturnType returns the returnType rule contexts.
	GetReturnType() IVariableTypeContext

	// SetReturnType sets the returnType rule contexts.
	SetReturnType(IVariableTypeContext)

	// Getter signatures
	QUERY() antlr.TerminalNode
	ID() antlr.TerminalNode
	OPEN_PAREN() antlr.TerminalNode
	OperationFormalParamList() IOperationFormalParamListContext
	CLOSE_PAREN() antlr.TerminalNode
	AllAnnotations() []IAnnotationsContext
	Annotations(i int) IAnnotationsContext
	VariableType() IVariableTypeContext

	// IsQueryOpSignatureContext differentiates from other interfaces.
	IsQueryOpSignatureContext()
}

type QueryOpSignatureContext struct {
	antlr.BaseParserRuleContext
	parser     antlr.Parser
	returnType IVariableTypeContext
}

func NewEmptyQueryOpSignatureContext() *QueryOpSignatureContext {
	var p = new(QueryOpSignatureContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_queryOpSignature
	return p
}

func InitEmptyQueryOpSignatureContext(p *QueryOpSignatureContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_queryOpSignature
}

func (*QueryOpSignatureContext) IsQueryOpSignatureContext() {}

func NewQueryOpSignatureContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *QueryOpSignatureContext {
	var p = new(QueryOpSignatureContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_queryOpSignature

	return p
}

func (s *QueryOpSignatureContext) GetParser() antlr.Parser { return s.parser }

func (s *QueryOpSignatureContext) GetReturnType() IVariableTypeContext { return s.returnType }

func (s *QueryOpSignatureContext) SetReturnType(v IVariableTypeContext) { s.returnType = v }

func (s *QueryOpSignatureContext) QUERY() antlr.TerminalNode {
	return s.GetToken(PMLParserQUERY, 0)
}

func (s *QueryOpSignatureContext) ID() antlr.TerminalNode {
	return s.GetToken(PMLParserID, 0)
}

func (s *QueryOpSignatureContext) OPEN_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_PAREN, 0)
}

func (s *QueryOpSignatureContext) OperationFormalParamList() IOperationFormalParamListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IOperationFormalParamListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IOperationFormalParamListContext)
}

func (s *QueryOpSignatureContext) CLOSE_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_PAREN, 0)
}

func (s *QueryOpSignatureContext) AllAnnotations() []IAnnotationsContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IAnnotationsContext); ok {
			len++
		}
	}

	tst := make([]IAnnotationsContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IAnnotationsContext); ok {
			tst[i] = t.(IAnnotationsContext)
			i++
		}
	}

	return tst
}

func (s *QueryOpSignatureContext) Annotations(i int) IAnnotationsContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IAnnotationsContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IAnnotationsContext)
}

func (s *QueryOpSignatureContext) VariableType() IVariableTypeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IVariableTypeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IVariableTypeContext)
}

func (s *QueryOpSignatureContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *QueryOpSignatureContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *QueryOpSignatureContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterQueryOpSignature(s)
	}
}

func (s *QueryOpSignatureContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitQueryOpSignature(s)
	}
}

func (s *QueryOpSignatureContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitQueryOpSignature(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) QueryOpSignature() (localctx IQueryOpSignatureContext) {
	localctx = NewQueryOpSignatureContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 72, PMLParserRULE_queryOpSignature)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(433)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == PMLParserREQ_CAP || _la == PMLParserEVENT_CTX {
		{
			p.SetState(430)
			p.Annotations()
		}

		p.SetState(435)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(436)
		p.Match(PMLParserQUERY)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(437)
		p.Match(PMLParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(438)
		p.Match(PMLParserOPEN_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(439)
		p.OperationFormalParamList()
	}
	{
		p.SetState(440)
		p.Match(PMLParserCLOSE_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(442)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if (int64((_la-26)) & ^0x3f) == 0 && ((int64(1)<<(_la-26))&282127878848513) != 0 {
		{
			p.SetState(441)

			var _x = p.VariableType()

			localctx.(*QueryOpSignatureContext).returnType = _x
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IResourceOpSignatureContext is an interface to support dynamic dispatch.
type IResourceOpSignatureContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetReturnType returns the returnType rule contexts.
	GetReturnType() IVariableTypeContext

	// SetReturnType sets the returnType rule contexts.
	SetReturnType(IVariableTypeContext)

	// Getter signatures
	RESOURCE_OP() antlr.TerminalNode
	ID() antlr.TerminalNode
	OPEN_PAREN() antlr.TerminalNode
	OperationFormalParamList() IOperationFormalParamListContext
	CLOSE_PAREN() antlr.TerminalNode
	AllAnnotations() []IAnnotationsContext
	Annotations(i int) IAnnotationsContext
	VariableType() IVariableTypeContext

	// IsResourceOpSignatureContext differentiates from other interfaces.
	IsResourceOpSignatureContext()
}

type ResourceOpSignatureContext struct {
	antlr.BaseParserRuleContext
	parser     antlr.Parser
	returnType IVariableTypeContext
}

func NewEmptyResourceOpSignatureContext() *ResourceOpSignatureContext {
	var p = new(ResourceOpSignatureContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_resourceOpSignature
	return p
}

func InitEmptyResourceOpSignatureContext(p *ResourceOpSignatureContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_resourceOpSignature
}

func (*ResourceOpSignatureContext) IsResourceOpSignatureContext() {}

func NewResourceOpSignatureContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ResourceOpSignatureContext {
	var p = new(ResourceOpSignatureContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_resourceOpSignature

	return p
}

func (s *ResourceOpSignatureContext) GetParser() antlr.Parser { return s.parser }

func (s *ResourceOpSignatureContext) GetReturnType() IVariableTypeContext { return s.returnType }

func (s *ResourceOpSignatureContext) SetReturnType(v IVariableTypeContext) { s.returnType = v }

func (s *ResourceOpSignatureContext) RESOURCE_OP() antlr.TerminalNode {
	return s.GetToken(PMLParserRESOURCE_OP, 0)
}

func (s *ResourceOpSignatureContext) ID() antlr.TerminalNode {
	return s.GetToken(PMLParserID, 0)
}

func (s *ResourceOpSignatureContext) OPEN_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_PAREN, 0)
}

func (s *ResourceOpSignatureContext) OperationFormalParamList() IOperationFormalParamListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IOperationFormalParamListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IOperationFormalParamListContext)
}

func (s *ResourceOpSignatureContext) CLOSE_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_PAREN, 0)
}

func (s *ResourceOpSignatureContext) AllAnnotations() []IAnnotationsContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IAnnotationsContext); ok {
			len++
		}
	}

	tst := make([]IAnnotationsContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IAnnotationsContext); ok {
			tst[i] = t.(IAnnotationsContext)
			i++
		}
	}

	return tst
}

func (s *ResourceOpSignatureContext) Annotations(i int) IAnnotationsContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IAnnotationsContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IAnnotationsContext)
}

func (s *ResourceOpSignatureContext) VariableType() IVariableTypeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IVariableTypeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IVariableTypeContext)
}

func (s *ResourceOpSignatureContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ResourceOpSignatureContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ResourceOpSignatureContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterResourceOpSignature(s)
	}
}

func (s *ResourceOpSignatureContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitResourceOpSignature(s)
	}
}

func (s *ResourceOpSignatureContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitResourceOpSignature(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) ResourceOpSignature() (localctx IResourceOpSignatureContext) {
	localctx = NewResourceOpSignatureContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 74, PMLParserRULE_resourceOpSignature)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(447)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == PMLParserREQ_CAP || _la == PMLParserEVENT_CTX {
		{
			p.SetState(444)
			p.Annotations()
		}

		p.SetState(449)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(450)
		p.Match(PMLParserRESOURCE_OP)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(451)
		p.Match(PMLParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(452)
		p.Match(PMLParserOPEN_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(453)
		p.OperationFormalParamList()
	}
	{
		p.SetState(454)
		p.Match(PMLParserCLOSE_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(456)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if (int64((_la-26)) & ^0x3f) == 0 && ((int64(1)<<(_la-26))&282127878848513) != 0 {
		{
			p.SetState(455)

			var _x = p.VariableType()

			localctx.(*ResourceOpSignatureContext).returnType = _x
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IRoutineSignatureContext is an interface to support dynamic dispatch.
type IRoutineSignatureContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetReturnType returns the returnType rule contexts.
	GetReturnType() IVariableTypeContext

	// SetReturnType sets the returnType rule contexts.
	SetReturnType(IVariableTypeContext)

	// Getter signatures
	ROUTINE() antlr.TerminalNode
	ID() antlr.TerminalNode
	OPEN_PAREN() antlr.TerminalNode
	FormalParamList() IFormalParamListContext
	CLOSE_PAREN() antlr.TerminalNode
	VariableType() IVariableTypeContext

	// IsRoutineSignatureContext differentiates from other interfaces.
	IsRoutineSignatureContext()
}

type RoutineSignatureContext struct {
	antlr.BaseParserRuleContext
	parser     antlr.Parser
	returnType IVariableTypeContext
}

func NewEmptyRoutineSignatureContext() *RoutineSignatureContext {
	var p = new(RoutineSignatureContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_routineSignature
	return p
}

func InitEmptyRoutineSignatureContext(p *RoutineSignatureContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_routineSignature
}

func (*RoutineSignatureContext) IsRoutineSignatureContext() {}

func NewRoutineSignatureContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *RoutineSignatureContext {
	var p = new(RoutineSignatureContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_routineSignature

	return p
}

func (s *RoutineSignatureContext) GetParser() antlr.Parser { return s.parser }

func (s *RoutineSignatureContext) GetReturnType() IVariableTypeContext { return s.returnType }

func (s *RoutineSignatureContext) SetReturnType(v IVariableTypeContext) { s.returnType = v }

func (s *RoutineSignatureContext) ROUTINE() antlr.TerminalNode {
	return s.GetToken(PMLParserROUTINE, 0)
}

func (s *RoutineSignatureContext) ID() antlr.TerminalNode {
	return s.GetToken(PMLParserID, 0)
}

func (s *RoutineSignatureContext) OPEN_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_PAREN, 0)
}

func (s *RoutineSignatureContext) FormalParamList() IFormalParamListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFormalParamListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFormalParamListContext)
}

func (s *RoutineSignatureContext) CLOSE_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_PAREN, 0)
}

func (s *RoutineSignatureContext) VariableType() IVariableTypeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IVariableTypeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IVariableTypeContext)
}

func (s *RoutineSignatureContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *RoutineSignatureContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *RoutineSignatureContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterRoutineSignature(s)
	}
}

func (s *RoutineSignatureContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitRoutineSignature(s)
	}
}

func (s *RoutineSignatureContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitRoutineSignature(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) RoutineSignature() (localctx IRoutineSignatureContext) {
	localctx = NewRoutineSignatureContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 76, PMLParserRULE_routineSignature)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(458)
		p.Match(PMLParserROUTINE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(459)
		p.Match(PMLParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(460)
		p.Match(PMLParserOPEN_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(461)
		p.FormalParamList()
	}
	{
		p.SetState(462)
		p.Match(PMLParserCLOSE_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(464)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if (int64((_la-26)) & ^0x3f) == 0 && ((int64(1)<<(_la-26))&282127878848513) != 0 {
		{
			p.SetState(463)

			var _x = p.VariableType()

			localctx.(*RoutineSignatureContext).returnType = _x
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IFunctionSignatureContext is an interface to support dynamic dispatch.
type IFunctionSignatureContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetReturnType returns the returnType rule contexts.
	GetReturnType() IVariableTypeContext

	// SetReturnType sets the returnType rule contexts.
	SetReturnType(IVariableTypeContext)

	// Getter signatures
	FUNCTION() antlr.TerminalNode
	ID() antlr.TerminalNode
	OPEN_PAREN() antlr.TerminalNode
	FormalParamList() IFormalParamListContext
	CLOSE_PAREN() antlr.TerminalNode
	VariableType() IVariableTypeContext

	// IsFunctionSignatureContext differentiates from other interfaces.
	IsFunctionSignatureContext()
}

type FunctionSignatureContext struct {
	antlr.BaseParserRuleContext
	parser     antlr.Parser
	returnType IVariableTypeContext
}

func NewEmptyFunctionSignatureContext() *FunctionSignatureContext {
	var p = new(FunctionSignatureContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_functionSignature
	return p
}

func InitEmptyFunctionSignatureContext(p *FunctionSignatureContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_functionSignature
}

func (*FunctionSignatureContext) IsFunctionSignatureContext() {}

func NewFunctionSignatureContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FunctionSignatureContext {
	var p = new(FunctionSignatureContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_functionSignature

	return p
}

func (s *FunctionSignatureContext) GetParser() antlr.Parser { return s.parser }

func (s *FunctionSignatureContext) GetReturnType() IVariableTypeContext { return s.returnType }

func (s *FunctionSignatureContext) SetReturnType(v IVariableTypeContext) { s.returnType = v }

func (s *FunctionSignatureContext) FUNCTION() antlr.TerminalNode {
	return s.GetToken(PMLParserFUNCTION, 0)
}

func (s *FunctionSignatureContext) ID() antlr.TerminalNode {
	return s.GetToken(PMLParserID, 0)
}

func (s *FunctionSignatureContext) OPEN_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_PAREN, 0)
}

func (s *FunctionSignatureContext) FormalParamList() IFormalParamListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFormalParamListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFormalParamListContext)
}

func (s *FunctionSignatureContext) CLOSE_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_PAREN, 0)
}

func (s *FunctionSignatureContext) VariableType() IVariableTypeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IVariableTypeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IVariableTypeContext)
}

func (s *FunctionSignatureContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FunctionSignatureContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FunctionSignatureContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterFunctionSignature(s)
	}
}

func (s *FunctionSignatureContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitFunctionSignature(s)
	}
}

func (s *FunctionSignatureContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitFunctionSignature(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) FunctionSignature() (localctx IFunctionSignatureContext) {
	localctx = NewFunctionSignatureContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 78, PMLParserRULE_functionSignature)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(466)
		p.Match(PMLParserFUNCTION)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(467)
		p.Match(PMLParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(468)
		p.Match(PMLParserOPEN_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(469)
		p.FormalParamList()
	}
	{
		p.SetState(470)
		p.Match(PMLParserCLOSE_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(472)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if (int64((_la-26)) & ^0x3f) == 0 && ((int64(1)<<(_la-26))&282127878848513) != 0 {
		{
			p.SetState(471)

			var _x = p.VariableType()

			localctx.(*FunctionSignatureContext).returnType = _x
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IAnnotationsContext is an interface to support dynamic dispatch.
type IAnnotationsContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsAnnotationsContext differentiates from other interfaces.
	IsAnnotationsContext()
}

type AnnotationsContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyAnnotationsContext() *AnnotationsContext {
	var p = new(AnnotationsContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_annotations
	return p
}

func InitEmptyAnnotationsContext(p *AnnotationsContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_annotations
}

func (*AnnotationsContext) IsAnnotationsContext() {}

func NewAnnotationsContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *AnnotationsContext {
	var p = new(AnnotationsContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_annotations

	return p
}

func (s *AnnotationsContext) GetParser() antlr.Parser { return s.parser }

func (s *AnnotationsContext) CopyAll(ctx *AnnotationsContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *AnnotationsContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AnnotationsContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type ReqCapAnnotationContext struct {
	AnnotationsContext
}

func NewReqCapAnnotationContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ReqCapAnnotationContext {
	var p = new(ReqCapAnnotationContext)

	InitEmptyAnnotationsContext(&p.AnnotationsContext)
	p.parser = parser
	p.CopyAll(ctx.(*AnnotationsContext))

	return p
}

func (s *ReqCapAnnotationContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ReqCapAnnotationContext) ReqCap() IReqCapContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IReqCapContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IReqCapContext)
}

func (s *ReqCapAnnotationContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterReqCapAnnotation(s)
	}
}

func (s *ReqCapAnnotationContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitReqCapAnnotation(s)
	}
}

func (s *ReqCapAnnotationContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitReqCapAnnotation(s)

	default:
		return t.VisitChildren(s)
	}
}

type EventCtxAnnotationContext struct {
	AnnotationsContext
}

func NewEventCtxAnnotationContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *EventCtxAnnotationContext {
	var p = new(EventCtxAnnotationContext)

	InitEmptyAnnotationsContext(&p.AnnotationsContext)
	p.parser = parser
	p.CopyAll(ctx.(*AnnotationsContext))

	return p
}

func (s *EventCtxAnnotationContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *EventCtxAnnotationContext) EventCtxArgs() IEventCtxArgsContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IEventCtxArgsContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IEventCtxArgsContext)
}

func (s *EventCtxAnnotationContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterEventCtxAnnotation(s)
	}
}

func (s *EventCtxAnnotationContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitEventCtxAnnotation(s)
	}
}

func (s *EventCtxAnnotationContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitEventCtxAnnotation(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) Annotations() (localctx IAnnotationsContext) {
	localctx = NewAnnotationsContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 80, PMLParserRULE_annotations)
	p.SetState(476)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case PMLParserEVENT_CTX:
		localctx = NewEventCtxAnnotationContext(p, localctx)
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(474)
			p.EventCtxArgs()
		}

	case PMLParserREQ_CAP:
		localctx = NewReqCapAnnotationContext(p, localctx)
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(475)
			p.ReqCap()
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IEventCtxArgsContext is an interface to support dynamic dispatch.
type IEventCtxArgsContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	EVENT_CTX() antlr.TerminalNode
	OPEN_PAREN() antlr.TerminalNode
	CLOSE_PAREN() antlr.TerminalNode
	AllEventCtxArg() []IEventCtxArgContext
	EventCtxArg(i int) IEventCtxArgContext
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsEventCtxArgsContext differentiates from other interfaces.
	IsEventCtxArgsContext()
}

type EventCtxArgsContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyEventCtxArgsContext() *EventCtxArgsContext {
	var p = new(EventCtxArgsContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_eventCtxArgs
	return p
}

func InitEmptyEventCtxArgsContext(p *EventCtxArgsContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_eventCtxArgs
}

func (*EventCtxArgsContext) IsEventCtxArgsContext() {}

func NewEventCtxArgsContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *EventCtxArgsContext {
	var p = new(EventCtxArgsContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_eventCtxArgs

	return p
}

func (s *EventCtxArgsContext) GetParser() antlr.Parser { return s.parser }

func (s *EventCtxArgsContext) EVENT_CTX() antlr.TerminalNode {
	return s.GetToken(PMLParserEVENT_CTX, 0)
}

func (s *EventCtxArgsContext) OPEN_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_PAREN, 0)
}

func (s *EventCtxArgsContext) CLOSE_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_PAREN, 0)
}

func (s *EventCtxArgsContext) AllEventCtxArg() []IEventCtxArgContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IEventCtxArgContext); ok {
			len++
		}
	}

	tst := make([]IEventCtxArgContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IEventCtxArgContext); ok {
			tst[i] = t.(IEventCtxArgContext)
			i++
		}
	}

	return tst
}

func (s *EventCtxArgsContext) EventCtxArg(i int) IEventCtxArgContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IEventCtxArgContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IEventCtxArgContext)
}

func (s *EventCtxArgsContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(PMLParserCOMMA)
}

func (s *EventCtxArgsContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(PMLParserCOMMA, i)
}

func (s *EventCtxArgsContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *EventCtxArgsContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *EventCtxArgsContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterEventCtxArgs(s)
	}
}

func (s *EventCtxArgsContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitEventCtxArgs(s)
	}
}

func (s *EventCtxArgsContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitEventCtxArgs(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) EventCtxArgs() (localctx IEventCtxArgsContext) {
	localctx = NewEventCtxArgsContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 82, PMLParserRULE_eventCtxArgs)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(478)
		p.Match(PMLParserEVENT_CTX)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(479)
		p.Match(PMLParserOPEN_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(488)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if (int64((_la-26)) & ^0x3f) == 0 && ((int64(1)<<(_la-26))&290923971870721) != 0 {
		{
			p.SetState(480)
			p.EventCtxArg()
		}
		p.SetState(485)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		for _la == PMLParserCOMMA {
			{
				p.SetState(481)
				p.Match(PMLParserCOMMA)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(482)
				p.EventCtxArg()
			}

			p.SetState(487)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}
			_la = p.GetTokenStream().LA(1)
		}

	}
	{
		p.SetState(490)
		p.Match(PMLParserCLOSE_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IEventCtxArgContext is an interface to support dynamic dispatch.
type IEventCtxArgContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	ID() antlr.TerminalNode
	VariableType() IVariableTypeContext
	OPTIONAL_PARAM() antlr.TerminalNode

	// IsEventCtxArgContext differentiates from other interfaces.
	IsEventCtxArgContext()
}

type EventCtxArgContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyEventCtxArgContext() *EventCtxArgContext {
	var p = new(EventCtxArgContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_eventCtxArg
	return p
}

func InitEmptyEventCtxArgContext(p *EventCtxArgContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_eventCtxArg
}

func (*EventCtxArgContext) IsEventCtxArgContext() {}

func NewEventCtxArgContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *EventCtxArgContext {
	var p = new(EventCtxArgContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_eventCtxArg

	return p
}

func (s *EventCtxArgContext) GetParser() antlr.Parser { return s.parser }

func (s *EventCtxArgContext) ID() antlr.TerminalNode {
	return s.GetToken(PMLParserID, 0)
}

func (s *EventCtxArgContext) VariableType() IVariableTypeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IVariableTypeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IVariableTypeContext)
}

func (s *EventCtxArgContext) OPTIONAL_PARAM() antlr.TerminalNode {
	return s.GetToken(PMLParserOPTIONAL_PARAM, 0)
}

func (s *EventCtxArgContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *EventCtxArgContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *EventCtxArgContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterEventCtxArg(s)
	}
}

func (s *EventCtxArgContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitEventCtxArg(s)
	}
}

func (s *EventCtxArgContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitEventCtxArg(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) EventCtxArg() (localctx IEventCtxArgContext) {
	localctx = NewEventCtxArgContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 84, PMLParserRULE_eventCtxArg)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(493)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if (int64((_la-26)) & ^0x3f) == 0 && ((int64(1)<<(_la-26))&282127878848513) != 0 {
		{
			p.SetState(492)
			p.VariableType()
		}

	}
	{
		p.SetState(495)
		p.Match(PMLParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(497)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserOPTIONAL_PARAM {
		{
			p.SetState(496)
			p.Match(PMLParserOPTIONAL_PARAM)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IReqCapContext is an interface to support dynamic dispatch.
type IReqCapContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	REQ_CAP() antlr.TerminalNode
	OPEN_PAREN() antlr.TerminalNode
	BasicStatementBlock() IBasicStatementBlockContext
	CLOSE_PAREN() antlr.TerminalNode

	// IsReqCapContext differentiates from other interfaces.
	IsReqCapContext()
}

type ReqCapContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyReqCapContext() *ReqCapContext {
	var p = new(ReqCapContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_reqCap
	return p
}

func InitEmptyReqCapContext(p *ReqCapContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_reqCap
}

func (*ReqCapContext) IsReqCapContext() {}

func NewReqCapContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ReqCapContext {
	var p = new(ReqCapContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_reqCap

	return p
}

func (s *ReqCapContext) GetParser() antlr.Parser { return s.parser }

func (s *ReqCapContext) REQ_CAP() antlr.TerminalNode {
	return s.GetToken(PMLParserREQ_CAP, 0)
}

func (s *ReqCapContext) OPEN_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_PAREN, 0)
}

func (s *ReqCapContext) BasicStatementBlock() IBasicStatementBlockContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBasicStatementBlockContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBasicStatementBlockContext)
}

func (s *ReqCapContext) CLOSE_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_PAREN, 0)
}

func (s *ReqCapContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ReqCapContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ReqCapContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterReqCap(s)
	}
}

func (s *ReqCapContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitReqCap(s)
	}
}

func (s *ReqCapContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitReqCap(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) ReqCap() (localctx IReqCapContext) {
	localctx = NewReqCapContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 86, PMLParserRULE_reqCap)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(499)
		p.Match(PMLParserREQ_CAP)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(500)
		p.Match(PMLParserOPEN_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(501)
		p.BasicStatementBlock()
	}
	{
		p.SetState(502)
		p.Match(PMLParserCLOSE_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IOperationFormalParamListContext is an interface to support dynamic dispatch.
type IOperationFormalParamListContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AllOperationFormalParam() []IOperationFormalParamContext
	OperationFormalParam(i int) IOperationFormalParamContext
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsOperationFormalParamListContext differentiates from other interfaces.
	IsOperationFormalParamListContext()
}

type OperationFormalParamListContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyOperationFormalParamListContext() *OperationFormalParamListContext {
	var p = new(OperationFormalParamListContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_operationFormalParamList
	return p
}

func InitEmptyOperationFormalParamListContext(p *OperationFormalParamListContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_operationFormalParamList
}

func (*OperationFormalParamListContext) IsOperationFormalParamListContext() {}

func NewOperationFormalParamListContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *OperationFormalParamListContext {
	var p = new(OperationFormalParamListContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_operationFormalParamList

	return p
}

func (s *OperationFormalParamListContext) GetParser() antlr.Parser { return s.parser }

func (s *OperationFormalParamListContext) AllOperationFormalParam() []IOperationFormalParamContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IOperationFormalParamContext); ok {
			len++
		}
	}

	tst := make([]IOperationFormalParamContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IOperationFormalParamContext); ok {
			tst[i] = t.(IOperationFormalParamContext)
			i++
		}
	}

	return tst
}

func (s *OperationFormalParamListContext) OperationFormalParam(i int) IOperationFormalParamContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IOperationFormalParamContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IOperationFormalParamContext)
}

func (s *OperationFormalParamListContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(PMLParserCOMMA)
}

func (s *OperationFormalParamListContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(PMLParserCOMMA, i)
}

func (s *OperationFormalParamListContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *OperationFormalParamListContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *OperationFormalParamListContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterOperationFormalParamList(s)
	}
}

func (s *OperationFormalParamListContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitOperationFormalParamList(s)
	}
}

func (s *OperationFormalParamListContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitOperationFormalParamList(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) OperationFormalParamList() (localctx IOperationFormalParamListContext) {
	localctx = NewOperationFormalParamListContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 88, PMLParserRULE_operationFormalParamList)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(512)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if ((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&6922032627335561344) != 0) || _la == PMLParserINT64_TYPE || _la == PMLParserOPEN_BRACKET {
		{
			p.SetState(504)
			p.OperationFormalParam()
		}
		p.SetState(509)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		for _la == PMLParserCOMMA {
			{
				p.SetState(505)
				p.Match(PMLParserCOMMA)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(506)
				p.OperationFormalParam()
			}

			p.SetState(511)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}
			_la = p.GetTokenStream().LA(1)
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IOperationFormalParamContext is an interface to support dynamic dispatch.
type IOperationFormalParamContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	VariableType() IVariableTypeContext
	ID() antlr.TerminalNode
	NODE_ARG() antlr.TerminalNode
	OPTIONAL_PARAM() antlr.TerminalNode

	// IsOperationFormalParamContext differentiates from other interfaces.
	IsOperationFormalParamContext()
}

type OperationFormalParamContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyOperationFormalParamContext() *OperationFormalParamContext {
	var p = new(OperationFormalParamContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_operationFormalParam
	return p
}

func InitEmptyOperationFormalParamContext(p *OperationFormalParamContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_operationFormalParam
}

func (*OperationFormalParamContext) IsOperationFormalParamContext() {}

func NewOperationFormalParamContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *OperationFormalParamContext {
	var p = new(OperationFormalParamContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_operationFormalParam

	return p
}

func (s *OperationFormalParamContext) GetParser() antlr.Parser { return s.parser }

func (s *OperationFormalParamContext) VariableType() IVariableTypeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IVariableTypeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IVariableTypeContext)
}

func (s *OperationFormalParamContext) ID() antlr.TerminalNode {
	return s.GetToken(PMLParserID, 0)
}

func (s *OperationFormalParamContext) NODE_ARG() antlr.TerminalNode {
	return s.GetToken(PMLParserNODE_ARG, 0)
}

func (s *OperationFormalParamContext) OPTIONAL_PARAM() antlr.TerminalNode {
	return s.GetToken(PMLParserOPTIONAL_PARAM, 0)
}

func (s *OperationFormalParamContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *OperationFormalParamContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *OperationFormalParamContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterOperationFormalParam(s)
	}
}

func (s *OperationFormalParamContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitOperationFormalParam(s)
	}
}

func (s *OperationFormalParamContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitOperationFormalParam(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) OperationFormalParam() (localctx IOperationFormalParamContext) {
	localctx = NewOperationFormalParamContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 90, PMLParserRULE_operationFormalParam)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(515)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserNODE_ARG {
		{
			p.SetState(514)
			p.Match(PMLParserNODE_ARG)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	}
	{
		p.SetState(517)
		p.VariableType()
	}
	{
		p.SetState(518)
		p.Match(PMLParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(520)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserOPTIONAL_PARAM {
		{
			p.SetState(519)
			p.Match(PMLParserOPTIONAL_PARAM)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IFormalParamListContext is an interface to support dynamic dispatch.
type IFormalParamListContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AllFormalParam() []IFormalParamContext
	FormalParam(i int) IFormalParamContext
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsFormalParamListContext differentiates from other interfaces.
	IsFormalParamListContext()
}

type FormalParamListContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyFormalParamListContext() *FormalParamListContext {
	var p = new(FormalParamListContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_formalParamList
	return p
}

func InitEmptyFormalParamListContext(p *FormalParamListContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_formalParamList
}

func (*FormalParamListContext) IsFormalParamListContext() {}

func NewFormalParamListContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FormalParamListContext {
	var p = new(FormalParamListContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_formalParamList

	return p
}

func (s *FormalParamListContext) GetParser() antlr.Parser { return s.parser }

func (s *FormalParamListContext) AllFormalParam() []IFormalParamContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IFormalParamContext); ok {
			len++
		}
	}

	tst := make([]IFormalParamContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IFormalParamContext); ok {
			tst[i] = t.(IFormalParamContext)
			i++
		}
	}

	return tst
}

func (s *FormalParamListContext) FormalParam(i int) IFormalParamContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFormalParamContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFormalParamContext)
}

func (s *FormalParamListContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(PMLParserCOMMA)
}

func (s *FormalParamListContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(PMLParserCOMMA, i)
}

func (s *FormalParamListContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FormalParamListContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FormalParamListContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterFormalParamList(s)
	}
}

func (s *FormalParamListContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitFormalParamList(s)
	}
}

func (s *FormalParamListContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitFormalParamList(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) FormalParamList() (localctx IFormalParamListContext) {
	localctx = NewFormalParamListContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 92, PMLParserRULE_formalParamList)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(530)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if (int64((_la-26)) & ^0x3f) == 0 && ((int64(1)<<(_la-26))&282127878848513) != 0 {
		{
			p.SetState(522)
			p.FormalParam()
		}
		p.SetState(527)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		for _la == PMLParserCOMMA {
			{
				p.SetState(523)
				p.Match(PMLParserCOMMA)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(524)
				p.FormalParam()
			}

			p.SetState(529)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}
			_la = p.GetTokenStream().LA(1)
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IFormalParamContext is an interface to support dynamic dispatch.
type IFormalParamContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	VariableType() IVariableTypeContext
	ID() antlr.TerminalNode
	OPTIONAL_PARAM() antlr.TerminalNode

	// IsFormalParamContext differentiates from other interfaces.
	IsFormalParamContext()
}

type FormalParamContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyFormalParamContext() *FormalParamContext {
	var p = new(FormalParamContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_formalParam
	return p
}

func InitEmptyFormalParamContext(p *FormalParamContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_formalParam
}

func (*FormalParamContext) IsFormalParamContext() {}

func NewFormalParamContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FormalParamContext {
	var p = new(FormalParamContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_formalParam

	return p
}

func (s *FormalParamContext) GetParser() antlr.Parser { return s.parser }

func (s *FormalParamContext) VariableType() IVariableTypeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IVariableTypeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IVariableTypeContext)
}

func (s *FormalParamContext) ID() antlr.TerminalNode {
	return s.GetToken(PMLParserID, 0)
}

func (s *FormalParamContext) OPTIONAL_PARAM() antlr.TerminalNode {
	return s.GetToken(PMLParserOPTIONAL_PARAM, 0)
}

func (s *FormalParamContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FormalParamContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FormalParamContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterFormalParam(s)
	}
}

func (s *FormalParamContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitFormalParam(s)
	}
}

func (s *FormalParamContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitFormalParam(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) FormalParam() (localctx IFormalParamContext) {
	localctx = NewFormalParamContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 94, PMLParserRULE_formalParam)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(532)
		p.VariableType()
	}
	{
		p.SetState(533)
		p.Match(PMLParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(535)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserOPTIONAL_PARAM {
		{
			p.SetState(534)
			p.Match(PMLParserOPTIONAL_PARAM)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IReturnStatementContext is an interface to support dynamic dispatch.
type IReturnStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	RETURN() antlr.TerminalNode
	Expression() IExpressionContext

	// IsReturnStatementContext differentiates from other interfaces.
	IsReturnStatementContext()
}

type ReturnStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyReturnStatementContext() *ReturnStatementContext {
	var p = new(ReturnStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_returnStatement
	return p
}

func InitEmptyReturnStatementContext(p *ReturnStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_returnStatement
}

func (*ReturnStatementContext) IsReturnStatementContext() {}

func NewReturnStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ReturnStatementContext {
	var p = new(ReturnStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_returnStatement

	return p
}

func (s *ReturnStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *ReturnStatementContext) RETURN() antlr.TerminalNode {
	return s.GetToken(PMLParserRETURN, 0)
}

func (s *ReturnStatementContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ReturnStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ReturnStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ReturnStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterReturnStatement(s)
	}
}

func (s *ReturnStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitReturnStatement(s)
	}
}

func (s *ReturnStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitReturnStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) ReturnStatement() (localctx IReturnStatementContext) {
	localctx = NewReturnStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 96, PMLParserRULE_returnStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(537)
		p.Match(PMLParserRETURN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(539)
	p.GetErrorHandler().Sync(p)

	if p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 45, p.GetParserRuleContext()) == 1 {
		{
			p.SetState(538)
			p.expression(0)
		}

	} else if p.HasError() { // JIM
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IRequireStatementContext is an interface to support dynamic dispatch.
type IRequireStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetAr returns the ar rule contexts.
	GetAr() IExpressionContext

	// GetTarget returns the target rule contexts.
	GetTarget() IExpressionContext

	// SetAr sets the ar rule contexts.
	SetAr(IExpressionContext)

	// SetTarget sets the target rule contexts.
	SetTarget(IExpressionContext)

	// Getter signatures
	REQUIRE() antlr.TerminalNode
	ON() antlr.TerminalNode
	AllExpression() []IExpressionContext
	Expression(i int) IExpressionContext

	// IsRequireStatementContext differentiates from other interfaces.
	IsRequireStatementContext()
}

type RequireStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
	ar     IExpressionContext
	target IExpressionContext
}

func NewEmptyRequireStatementContext() *RequireStatementContext {
	var p = new(RequireStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_requireStatement
	return p
}

func InitEmptyRequireStatementContext(p *RequireStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_requireStatement
}

func (*RequireStatementContext) IsRequireStatementContext() {}

func NewRequireStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *RequireStatementContext {
	var p = new(RequireStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_requireStatement

	return p
}

func (s *RequireStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *RequireStatementContext) GetAr() IExpressionContext { return s.ar }

func (s *RequireStatementContext) GetTarget() IExpressionContext { return s.target }

func (s *RequireStatementContext) SetAr(v IExpressionContext) { s.ar = v }

func (s *RequireStatementContext) SetTarget(v IExpressionContext) { s.target = v }

func (s *RequireStatementContext) REQUIRE() antlr.TerminalNode {
	return s.GetToken(PMLParserREQUIRE, 0)
}

func (s *RequireStatementContext) ON() antlr.TerminalNode {
	return s.GetToken(PMLParserON, 0)
}

func (s *RequireStatementContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *RequireStatementContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *RequireStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *RequireStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *RequireStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterRequireStatement(s)
	}
}

func (s *RequireStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitRequireStatement(s)
	}
}

func (s *RequireStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitRequireStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) RequireStatement() (localctx IRequireStatementContext) {
	localctx = NewRequireStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 98, PMLParserRULE_requireStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(541)
		p.Match(PMLParserREQUIRE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(542)

		var _x = p.expression(0)

		localctx.(*RequireStatementContext).ar = _x
	}
	{
		p.SetState(543)
		p.Match(PMLParserON)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(544)

		var _x = p.expression(0)

		localctx.(*RequireStatementContext).target = _x
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IBasicStatementBlockContext is an interface to support dynamic dispatch.
type IBasicStatementBlockContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	OPEN_CURLY() antlr.TerminalNode
	CLOSE_CURLY() antlr.TerminalNode
	AllBasicStatement() []IBasicStatementContext
	BasicStatement(i int) IBasicStatementContext

	// IsBasicStatementBlockContext differentiates from other interfaces.
	IsBasicStatementBlockContext()
}

type BasicStatementBlockContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyBasicStatementBlockContext() *BasicStatementBlockContext {
	var p = new(BasicStatementBlockContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_basicStatementBlock
	return p
}

func InitEmptyBasicStatementBlockContext(p *BasicStatementBlockContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_basicStatementBlock
}

func (*BasicStatementBlockContext) IsBasicStatementBlockContext() {}

func NewBasicStatementBlockContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *BasicStatementBlockContext {
	var p = new(BasicStatementBlockContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_basicStatementBlock

	return p
}

func (s *BasicStatementBlockContext) GetParser() antlr.Parser { return s.parser }

func (s *BasicStatementBlockContext) OPEN_CURLY() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_CURLY, 0)
}

func (s *BasicStatementBlockContext) CLOSE_CURLY() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_CURLY, 0)
}

func (s *BasicStatementBlockContext) AllBasicStatement() []IBasicStatementContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IBasicStatementContext); ok {
			len++
		}
	}

	tst := make([]IBasicStatementContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IBasicStatementContext); ok {
			tst[i] = t.(IBasicStatementContext)
			i++
		}
	}

	return tst
}

func (s *BasicStatementBlockContext) BasicStatement(i int) IBasicStatementContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBasicStatementContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBasicStatementContext)
}

func (s *BasicStatementBlockContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BasicStatementBlockContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *BasicStatementBlockContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterBasicStatementBlock(s)
	}
}

func (s *BasicStatementBlockContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitBasicStatementBlock(s)
	}
}

func (s *BasicStatementBlockContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitBasicStatementBlock(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) BasicStatementBlock() (localctx IBasicStatementBlockContext) {
	localctx = NewBasicStatementBlockContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 100, PMLParserRULE_basicStatementBlock)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(546)
		p.Match(PMLParserOPEN_CURLY)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(550)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for (int64((_la-11)) & ^0x3f) == 0 && ((int64(1)<<(_la-11))&289304049256235013) != 0 {
		{
			p.SetState(547)
			p.BasicStatement()
		}

		p.SetState(552)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(553)
		p.Match(PMLParserCLOSE_CURLY)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IIdArrContext is an interface to support dynamic dispatch.
type IIdArrContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	OPEN_BRACKET() antlr.TerminalNode
	CLOSE_BRACKET() antlr.TerminalNode
	AllID() []antlr.TerminalNode
	ID(i int) antlr.TerminalNode
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsIdArrContext differentiates from other interfaces.
	IsIdArrContext()
}

type IdArrContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyIdArrContext() *IdArrContext {
	var p = new(IdArrContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_idArr
	return p
}

func InitEmptyIdArrContext(p *IdArrContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_idArr
}

func (*IdArrContext) IsIdArrContext() {}

func NewIdArrContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *IdArrContext {
	var p = new(IdArrContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_idArr

	return p
}

func (s *IdArrContext) GetParser() antlr.Parser { return s.parser }

func (s *IdArrContext) OPEN_BRACKET() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_BRACKET, 0)
}

func (s *IdArrContext) CLOSE_BRACKET() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_BRACKET, 0)
}

func (s *IdArrContext) AllID() []antlr.TerminalNode {
	return s.GetTokens(PMLParserID)
}

func (s *IdArrContext) ID(i int) antlr.TerminalNode {
	return s.GetToken(PMLParserID, i)
}

func (s *IdArrContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(PMLParserCOMMA)
}

func (s *IdArrContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(PMLParserCOMMA, i)
}

func (s *IdArrContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *IdArrContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *IdArrContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterIdArr(s)
	}
}

func (s *IdArrContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitIdArr(s)
	}
}

func (s *IdArrContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitIdArr(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) IdArr() (localctx IIdArrContext) {
	localctx = NewIdArrContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 102, PMLParserRULE_idArr)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(555)
		p.Match(PMLParserOPEN_BRACKET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(564)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserID {
		{
			p.SetState(556)
			p.Match(PMLParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		p.SetState(561)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		for _la == PMLParserCOMMA {
			{
				p.SetState(557)
				p.Match(PMLParserCOMMA)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(558)
				p.Match(PMLParserID)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}

			p.SetState(563)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}
			_la = p.GetTokenStream().LA(1)
		}

	}
	{
		p.SetState(566)
		p.Match(PMLParserCLOSE_BRACKET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IOperationInvokeStatementContext is an interface to support dynamic dispatch.
type IOperationInvokeStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	OperationInvoke() IOperationInvokeContext

	// IsOperationInvokeStatementContext differentiates from other interfaces.
	IsOperationInvokeStatementContext()
}

type OperationInvokeStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyOperationInvokeStatementContext() *OperationInvokeStatementContext {
	var p = new(OperationInvokeStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_operationInvokeStatement
	return p
}

func InitEmptyOperationInvokeStatementContext(p *OperationInvokeStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_operationInvokeStatement
}

func (*OperationInvokeStatementContext) IsOperationInvokeStatementContext() {}

func NewOperationInvokeStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *OperationInvokeStatementContext {
	var p = new(OperationInvokeStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_operationInvokeStatement

	return p
}

func (s *OperationInvokeStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *OperationInvokeStatementContext) OperationInvoke() IOperationInvokeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IOperationInvokeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IOperationInvokeContext)
}

func (s *OperationInvokeStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *OperationInvokeStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *OperationInvokeStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterOperationInvokeStatement(s)
	}
}

func (s *OperationInvokeStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitOperationInvokeStatement(s)
	}
}

func (s *OperationInvokeStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitOperationInvokeStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) OperationInvokeStatement() (localctx IOperationInvokeStatementContext) {
	localctx = NewOperationInvokeStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 104, PMLParserRULE_operationInvokeStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(568)
		p.OperationInvoke()
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IForeachStatementContext is an interface to support dynamic dispatch.
type IForeachStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetKey returns the key token.
	GetKey() antlr.Token

	// GetValue returns the value token.
	GetValue() antlr.Token

	// SetKey sets the key token.
	SetKey(antlr.Token)

	// SetValue sets the value token.
	SetValue(antlr.Token)

	// Getter signatures
	FOREACH() antlr.TerminalNode
	IN() antlr.TerminalNode
	Expression() IExpressionContext
	StatementBlock() IStatementBlockContext
	AllID() []antlr.TerminalNode
	ID(i int) antlr.TerminalNode
	COMMA() antlr.TerminalNode

	// IsForeachStatementContext differentiates from other interfaces.
	IsForeachStatementContext()
}

type ForeachStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
	key    antlr.Token
	value  antlr.Token
}

func NewEmptyForeachStatementContext() *ForeachStatementContext {
	var p = new(ForeachStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_foreachStatement
	return p
}

func InitEmptyForeachStatementContext(p *ForeachStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_foreachStatement
}

func (*ForeachStatementContext) IsForeachStatementContext() {}

func NewForeachStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ForeachStatementContext {
	var p = new(ForeachStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_foreachStatement

	return p
}

func (s *ForeachStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *ForeachStatementContext) GetKey() antlr.Token { return s.key }

func (s *ForeachStatementContext) GetValue() antlr.Token { return s.value }

func (s *ForeachStatementContext) SetKey(v antlr.Token) { s.key = v }

func (s *ForeachStatementContext) SetValue(v antlr.Token) { s.value = v }

func (s *ForeachStatementContext) FOREACH() antlr.TerminalNode {
	return s.GetToken(PMLParserFOREACH, 0)
}

func (s *ForeachStatementContext) IN() antlr.TerminalNode {
	return s.GetToken(PMLParserIN, 0)
}

func (s *ForeachStatementContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ForeachStatementContext) StatementBlock() IStatementBlockContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IStatementBlockContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IStatementBlockContext)
}

func (s *ForeachStatementContext) AllID() []antlr.TerminalNode {
	return s.GetTokens(PMLParserID)
}

func (s *ForeachStatementContext) ID(i int) antlr.TerminalNode {
	return s.GetToken(PMLParserID, i)
}

func (s *ForeachStatementContext) COMMA() antlr.TerminalNode {
	return s.GetToken(PMLParserCOMMA, 0)
}

func (s *ForeachStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ForeachStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ForeachStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterForeachStatement(s)
	}
}

func (s *ForeachStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitForeachStatement(s)
	}
}

func (s *ForeachStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitForeachStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) ForeachStatement() (localctx IForeachStatementContext) {
	localctx = NewForeachStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 106, PMLParserRULE_foreachStatement)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(570)
		p.Match(PMLParserFOREACH)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(571)

		var _m = p.Match(PMLParserID)

		localctx.(*ForeachStatementContext).key = _m
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(574)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserCOMMA {
		{
			p.SetState(572)
			p.Match(PMLParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(573)

			var _m = p.Match(PMLParserID)

			localctx.(*ForeachStatementContext).value = _m
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	}
	{
		p.SetState(576)
		p.Match(PMLParserIN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(577)
		p.expression(0)
	}
	{
		p.SetState(578)
		p.StatementBlock()
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IBreakStatementContext is an interface to support dynamic dispatch.
type IBreakStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	BREAK() antlr.TerminalNode

	// IsBreakStatementContext differentiates from other interfaces.
	IsBreakStatementContext()
}

type BreakStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyBreakStatementContext() *BreakStatementContext {
	var p = new(BreakStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_breakStatement
	return p
}

func InitEmptyBreakStatementContext(p *BreakStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_breakStatement
}

func (*BreakStatementContext) IsBreakStatementContext() {}

func NewBreakStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *BreakStatementContext {
	var p = new(BreakStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_breakStatement

	return p
}

func (s *BreakStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *BreakStatementContext) BREAK() antlr.TerminalNode {
	return s.GetToken(PMLParserBREAK, 0)
}

func (s *BreakStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BreakStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *BreakStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterBreakStatement(s)
	}
}

func (s *BreakStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitBreakStatement(s)
	}
}

func (s *BreakStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitBreakStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) BreakStatement() (localctx IBreakStatementContext) {
	localctx = NewBreakStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 108, PMLParserRULE_breakStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(580)
		p.Match(PMLParserBREAK)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IContinueStatementContext is an interface to support dynamic dispatch.
type IContinueStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	CONTINUE() antlr.TerminalNode

	// IsContinueStatementContext differentiates from other interfaces.
	IsContinueStatementContext()
}

type ContinueStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyContinueStatementContext() *ContinueStatementContext {
	var p = new(ContinueStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_continueStatement
	return p
}

func InitEmptyContinueStatementContext(p *ContinueStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_continueStatement
}

func (*ContinueStatementContext) IsContinueStatementContext() {}

func NewContinueStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ContinueStatementContext {
	var p = new(ContinueStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_continueStatement

	return p
}

func (s *ContinueStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *ContinueStatementContext) CONTINUE() antlr.TerminalNode {
	return s.GetToken(PMLParserCONTINUE, 0)
}

func (s *ContinueStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ContinueStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ContinueStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterContinueStatement(s)
	}
}

func (s *ContinueStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitContinueStatement(s)
	}
}

func (s *ContinueStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitContinueStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) ContinueStatement() (localctx IContinueStatementContext) {
	localctx = NewContinueStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 110, PMLParserRULE_continueStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(582)
		p.Match(PMLParserCONTINUE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IIfStatementContext is an interface to support dynamic dispatch.
type IIfStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetCondition returns the condition rule contexts.
	GetCondition() IExpressionContext

	// SetCondition sets the condition rule contexts.
	SetCondition(IExpressionContext)

	// Getter signatures
	IF() antlr.TerminalNode
	StatementBlock() IStatementBlockContext
	Expression() IExpressionContext
	AllElseIfStatement() []IElseIfStatementContext
	ElseIfStatement(i int) IElseIfStatementContext
	ElseStatement() IElseStatementContext

	// IsIfStatementContext differentiates from other interfaces.
	IsIfStatementContext()
}

type IfStatementContext struct {
	antlr.BaseParserRuleContext
	parser    antlr.Parser
	condition IExpressionContext
}

func NewEmptyIfStatementContext() *IfStatementContext {
	var p = new(IfStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_ifStatement
	return p
}

func InitEmptyIfStatementContext(p *IfStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_ifStatement
}

func (*IfStatementContext) IsIfStatementContext() {}

func NewIfStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *IfStatementContext {
	var p = new(IfStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_ifStatement

	return p
}

func (s *IfStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *IfStatementContext) GetCondition() IExpressionContext { return s.condition }

func (s *IfStatementContext) SetCondition(v IExpressionContext) { s.condition = v }

func (s *IfStatementContext) IF() antlr.TerminalNode {
	return s.GetToken(PMLParserIF, 0)
}

func (s *IfStatementContext) StatementBlock() IStatementBlockContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IStatementBlockContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IStatementBlockContext)
}

func (s *IfStatementContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *IfStatementContext) AllElseIfStatement() []IElseIfStatementContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IElseIfStatementContext); ok {
			len++
		}
	}

	tst := make([]IElseIfStatementContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IElseIfStatementContext); ok {
			tst[i] = t.(IElseIfStatementContext)
			i++
		}
	}

	return tst
}

func (s *IfStatementContext) ElseIfStatement(i int) IElseIfStatementContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IElseIfStatementContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IElseIfStatementContext)
}

func (s *IfStatementContext) ElseStatement() IElseStatementContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IElseStatementContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IElseStatementContext)
}

func (s *IfStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *IfStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *IfStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterIfStatement(s)
	}
}

func (s *IfStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitIfStatement(s)
	}
}

func (s *IfStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitIfStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) IfStatement() (localctx IIfStatementContext) {
	localctx = NewIfStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 112, PMLParserRULE_ifStatement)
	var _la int

	var _alt int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(584)
		p.Match(PMLParserIF)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(585)

		var _x = p.expression(0)

		localctx.(*IfStatementContext).condition = _x
	}
	{
		p.SetState(586)
		p.StatementBlock()
	}
	p.SetState(590)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 50, p.GetParserRuleContext())
	if p.HasError() {
		goto errorExit
	}
	for _alt != 2 && _alt != antlr.ATNInvalidAltNumber {
		if _alt == 1 {
			{
				p.SetState(587)
				p.ElseIfStatement()
			}

		}
		p.SetState(592)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 50, p.GetParserRuleContext())
		if p.HasError() {
			goto errorExit
		}
	}
	p.SetState(594)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserELSE {
		{
			p.SetState(593)
			p.ElseStatement()
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IElseIfStatementContext is an interface to support dynamic dispatch.
type IElseIfStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetCondition returns the condition rule contexts.
	GetCondition() IExpressionContext

	// SetCondition sets the condition rule contexts.
	SetCondition(IExpressionContext)

	// Getter signatures
	ELSE() antlr.TerminalNode
	IF() antlr.TerminalNode
	StatementBlock() IStatementBlockContext
	Expression() IExpressionContext

	// IsElseIfStatementContext differentiates from other interfaces.
	IsElseIfStatementContext()
}

type ElseIfStatementContext struct {
	antlr.BaseParserRuleContext
	parser    antlr.Parser
	condition IExpressionContext
}

func NewEmptyElseIfStatementContext() *ElseIfStatementContext {
	var p = new(ElseIfStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_elseIfStatement
	return p
}

func InitEmptyElseIfStatementContext(p *ElseIfStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_elseIfStatement
}

func (*ElseIfStatementContext) IsElseIfStatementContext() {}

func NewElseIfStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ElseIfStatementContext {
	var p = new(ElseIfStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_elseIfStatement

	return p
}

func (s *ElseIfStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *ElseIfStatementContext) GetCondition() IExpressionContext { return s.condition }

func (s *ElseIfStatementContext) SetCondition(v IExpressionContext) { s.condition = v }

func (s *ElseIfStatementContext) ELSE() antlr.TerminalNode {
	return s.GetToken(PMLParserELSE, 0)
}

func (s *ElseIfStatementContext) IF() antlr.TerminalNode {
	return s.GetToken(PMLParserIF, 0)
}

func (s *ElseIfStatementContext) StatementBlock() IStatementBlockContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IStatementBlockContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IStatementBlockContext)
}

func (s *ElseIfStatementContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ElseIfStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ElseIfStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ElseIfStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterElseIfStatement(s)
	}
}

func (s *ElseIfStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitElseIfStatement(s)
	}
}

func (s *ElseIfStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitElseIfStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) ElseIfStatement() (localctx IElseIfStatementContext) {
	localctx = NewElseIfStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 114, PMLParserRULE_elseIfStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(596)
		p.Match(PMLParserELSE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(597)
		p.Match(PMLParserIF)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(598)

		var _x = p.expression(0)

		localctx.(*ElseIfStatementContext).condition = _x
	}
	{
		p.SetState(599)
		p.StatementBlock()
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IElseStatementContext is an interface to support dynamic dispatch.
type IElseStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	ELSE() antlr.TerminalNode
	StatementBlock() IStatementBlockContext

	// IsElseStatementContext differentiates from other interfaces.
	IsElseStatementContext()
}

type ElseStatementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyElseStatementContext() *ElseStatementContext {
	var p = new(ElseStatementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_elseStatement
	return p
}

func InitEmptyElseStatementContext(p *ElseStatementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_elseStatement
}

func (*ElseStatementContext) IsElseStatementContext() {}

func NewElseStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ElseStatementContext {
	var p = new(ElseStatementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_elseStatement

	return p
}

func (s *ElseStatementContext) GetParser() antlr.Parser { return s.parser }

func (s *ElseStatementContext) ELSE() antlr.TerminalNode {
	return s.GetToken(PMLParserELSE, 0)
}

func (s *ElseStatementContext) StatementBlock() IStatementBlockContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IStatementBlockContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IStatementBlockContext)
}

func (s *ElseStatementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ElseStatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ElseStatementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterElseStatement(s)
	}
}

func (s *ElseStatementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitElseStatement(s)
	}
}

func (s *ElseStatementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitElseStatement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) ElseStatement() (localctx IElseStatementContext) {
	localctx = NewElseStatementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 116, PMLParserRULE_elseStatement)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(601)
		p.Match(PMLParserELSE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(602)
		p.StatementBlock()
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IVariableTypeContext is an interface to support dynamic dispatch.
type IVariableTypeContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsVariableTypeContext differentiates from other interfaces.
	IsVariableTypeContext()
}

type VariableTypeContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyVariableTypeContext() *VariableTypeContext {
	var p = new(VariableTypeContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_variableType
	return p
}

func InitEmptyVariableTypeContext(p *VariableTypeContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_variableType
}

func (*VariableTypeContext) IsVariableTypeContext() {}

func NewVariableTypeContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *VariableTypeContext {
	var p = new(VariableTypeContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_variableType

	return p
}

func (s *VariableTypeContext) GetParser() antlr.Parser { return s.parser }

func (s *VariableTypeContext) CopyAll(ctx *VariableTypeContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *VariableTypeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *VariableTypeContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type MapVarTypeContext struct {
	VariableTypeContext
}

func NewMapVarTypeContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *MapVarTypeContext {
	var p = new(MapVarTypeContext)

	InitEmptyVariableTypeContext(&p.VariableTypeContext)
	p.parser = parser
	p.CopyAll(ctx.(*VariableTypeContext))

	return p
}

func (s *MapVarTypeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *MapVarTypeContext) MapType() IMapTypeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IMapTypeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IMapTypeContext)
}

func (s *MapVarTypeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterMapVarType(s)
	}
}

func (s *MapVarTypeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitMapVarType(s)
	}
}

func (s *MapVarTypeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitMapVarType(s)

	default:
		return t.VisitChildren(s)
	}
}

type StringTypeContext struct {
	VariableTypeContext
}

func NewStringTypeContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *StringTypeContext {
	var p = new(StringTypeContext)

	InitEmptyVariableTypeContext(&p.VariableTypeContext)
	p.parser = parser
	p.CopyAll(ctx.(*VariableTypeContext))

	return p
}

func (s *StringTypeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *StringTypeContext) STRING_TYPE() antlr.TerminalNode {
	return s.GetToken(PMLParserSTRING_TYPE, 0)
}

func (s *StringTypeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterStringType(s)
	}
}

func (s *StringTypeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitStringType(s)
	}
}

func (s *StringTypeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitStringType(s)

	default:
		return t.VisitChildren(s)
	}
}

type Int64TypeContext struct {
	VariableTypeContext
}

func NewInt64TypeContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *Int64TypeContext {
	var p = new(Int64TypeContext)

	InitEmptyVariableTypeContext(&p.VariableTypeContext)
	p.parser = parser
	p.CopyAll(ctx.(*VariableTypeContext))

	return p
}

func (s *Int64TypeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *Int64TypeContext) INT64_TYPE() antlr.TerminalNode {
	return s.GetToken(PMLParserINT64_TYPE, 0)
}

func (s *Int64TypeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterInt64Type(s)
	}
}

func (s *Int64TypeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitInt64Type(s)
	}
}

func (s *Int64TypeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitInt64Type(s)

	default:
		return t.VisitChildren(s)
	}
}

type ArrayVarTypeContext struct {
	VariableTypeContext
}

func NewArrayVarTypeContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ArrayVarTypeContext {
	var p = new(ArrayVarTypeContext)

	InitEmptyVariableTypeContext(&p.VariableTypeContext)
	p.parser = parser
	p.CopyAll(ctx.(*VariableTypeContext))

	return p
}

func (s *ArrayVarTypeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ArrayVarTypeContext) ArrayType() IArrayTypeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IArrayTypeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IArrayTypeContext)
}

func (s *ArrayVarTypeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterArrayVarType(s)
	}
}

func (s *ArrayVarTypeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitArrayVarType(s)
	}
}

func (s *ArrayVarTypeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitArrayVarType(s)

	default:
		return t.VisitChildren(s)
	}
}

type BooleanTypeContext struct {
	VariableTypeContext
}

func NewBooleanTypeContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *BooleanTypeContext {
	var p = new(BooleanTypeContext)

	InitEmptyVariableTypeContext(&p.VariableTypeContext)
	p.parser = parser
	p.CopyAll(ctx.(*VariableTypeContext))

	return p
}

func (s *BooleanTypeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BooleanTypeContext) BOOL_TYPE() antlr.TerminalNode {
	return s.GetToken(PMLParserBOOL_TYPE, 0)
}

func (s *BooleanTypeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterBooleanType(s)
	}
}

func (s *BooleanTypeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitBooleanType(s)
	}
}

func (s *BooleanTypeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitBooleanType(s)

	default:
		return t.VisitChildren(s)
	}
}

type AnyTypeContext struct {
	VariableTypeContext
}

func NewAnyTypeContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *AnyTypeContext {
	var p = new(AnyTypeContext)

	InitEmptyVariableTypeContext(&p.VariableTypeContext)
	p.parser = parser
	p.CopyAll(ctx.(*VariableTypeContext))

	return p
}

func (s *AnyTypeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AnyTypeContext) ANY() antlr.TerminalNode {
	return s.GetToken(PMLParserANY, 0)
}

func (s *AnyTypeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterAnyType(s)
	}
}

func (s *AnyTypeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitAnyType(s)
	}
}

func (s *AnyTypeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitAnyType(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) VariableType() (localctx IVariableTypeContext) {
	localctx = NewVariableTypeContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 118, PMLParserRULE_variableType)
	p.SetState(610)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case PMLParserSTRING_TYPE:
		localctx = NewStringTypeContext(p, localctx)
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(604)
			p.Match(PMLParserSTRING_TYPE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case PMLParserBOOL_TYPE:
		localctx = NewBooleanTypeContext(p, localctx)
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(605)
			p.Match(PMLParserBOOL_TYPE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case PMLParserINT64_TYPE:
		localctx = NewInt64TypeContext(p, localctx)
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(606)
			p.Match(PMLParserINT64_TYPE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case PMLParserOPEN_BRACKET:
		localctx = NewArrayVarTypeContext(p, localctx)
		p.EnterOuterAlt(localctx, 4)
		{
			p.SetState(607)
			p.ArrayType()
		}

	case PMLParserMAP:
		localctx = NewMapVarTypeContext(p, localctx)
		p.EnterOuterAlt(localctx, 5)
		{
			p.SetState(608)
			p.MapType()
		}

	case PMLParserANY:
		localctx = NewAnyTypeContext(p, localctx)
		p.EnterOuterAlt(localctx, 6)
		{
			p.SetState(609)
			p.Match(PMLParserANY)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IMapTypeContext is an interface to support dynamic dispatch.
type IMapTypeContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetKeyType returns the keyType rule contexts.
	GetKeyType() IVariableTypeContext

	// GetValueType returns the valueType rule contexts.
	GetValueType() IVariableTypeContext

	// SetKeyType sets the keyType rule contexts.
	SetKeyType(IVariableTypeContext)

	// SetValueType sets the valueType rule contexts.
	SetValueType(IVariableTypeContext)

	// Getter signatures
	MAP() antlr.TerminalNode
	OPEN_BRACKET() antlr.TerminalNode
	CLOSE_BRACKET() antlr.TerminalNode
	AllVariableType() []IVariableTypeContext
	VariableType(i int) IVariableTypeContext

	// IsMapTypeContext differentiates from other interfaces.
	IsMapTypeContext()
}

type MapTypeContext struct {
	antlr.BaseParserRuleContext
	parser    antlr.Parser
	keyType   IVariableTypeContext
	valueType IVariableTypeContext
}

func NewEmptyMapTypeContext() *MapTypeContext {
	var p = new(MapTypeContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_mapType
	return p
}

func InitEmptyMapTypeContext(p *MapTypeContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_mapType
}

func (*MapTypeContext) IsMapTypeContext() {}

func NewMapTypeContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *MapTypeContext {
	var p = new(MapTypeContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_mapType

	return p
}

func (s *MapTypeContext) GetParser() antlr.Parser { return s.parser }

func (s *MapTypeContext) GetKeyType() IVariableTypeContext { return s.keyType }

func (s *MapTypeContext) GetValueType() IVariableTypeContext { return s.valueType }

func (s *MapTypeContext) SetKeyType(v IVariableTypeContext) { s.keyType = v }

func (s *MapTypeContext) SetValueType(v IVariableTypeContext) { s.valueType = v }

func (s *MapTypeContext) MAP() antlr.TerminalNode {
	return s.GetToken(PMLParserMAP, 0)
}

func (s *MapTypeContext) OPEN_BRACKET() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_BRACKET, 0)
}

func (s *MapTypeContext) CLOSE_BRACKET() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_BRACKET, 0)
}

func (s *MapTypeContext) AllVariableType() []IVariableTypeContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IVariableTypeContext); ok {
			len++
		}
	}

	tst := make([]IVariableTypeContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IVariableTypeContext); ok {
			tst[i] = t.(IVariableTypeContext)
			i++
		}
	}

	return tst
}

func (s *MapTypeContext) VariableType(i int) IVariableTypeContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IVariableTypeContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IVariableTypeContext)
}

func (s *MapTypeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *MapTypeContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *MapTypeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterMapType(s)
	}
}

func (s *MapTypeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitMapType(s)
	}
}

func (s *MapTypeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitMapType(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) MapType() (localctx IMapTypeContext) {
	localctx = NewMapTypeContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 120, PMLParserRULE_mapType)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(612)
		p.Match(PMLParserMAP)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(613)
		p.Match(PMLParserOPEN_BRACKET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(614)

		var _x = p.VariableType()

		localctx.(*MapTypeContext).keyType = _x
	}
	{
		p.SetState(615)
		p.Match(PMLParserCLOSE_BRACKET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(616)

		var _x = p.VariableType()

		localctx.(*MapTypeContext).valueType = _x
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IArrayTypeContext is an interface to support dynamic dispatch.
type IArrayTypeContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	OPEN_BRACKET() antlr.TerminalNode
	CLOSE_BRACKET() antlr.TerminalNode
	VariableType() IVariableTypeContext

	// IsArrayTypeContext differentiates from other interfaces.
	IsArrayTypeContext()
}

type ArrayTypeContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyArrayTypeContext() *ArrayTypeContext {
	var p = new(ArrayTypeContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_arrayType
	return p
}

func InitEmptyArrayTypeContext(p *ArrayTypeContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_arrayType
}

func (*ArrayTypeContext) IsArrayTypeContext() {}

func NewArrayTypeContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ArrayTypeContext {
	var p = new(ArrayTypeContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_arrayType

	return p
}

func (s *ArrayTypeContext) GetParser() antlr.Parser { return s.parser }

func (s *ArrayTypeContext) OPEN_BRACKET() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_BRACKET, 0)
}

func (s *ArrayTypeContext) CLOSE_BRACKET() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_BRACKET, 0)
}

func (s *ArrayTypeContext) VariableType() IVariableTypeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IVariableTypeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IVariableTypeContext)
}

func (s *ArrayTypeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ArrayTypeContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ArrayTypeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterArrayType(s)
	}
}

func (s *ArrayTypeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitArrayType(s)
	}
}

func (s *ArrayTypeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitArrayType(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) ArrayType() (localctx IArrayTypeContext) {
	localctx = NewArrayTypeContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 122, PMLParserRULE_arrayType)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(618)
		p.Match(PMLParserOPEN_BRACKET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(619)
		p.Match(PMLParserCLOSE_BRACKET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(620)
		p.VariableType()
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IExpressionContext is an interface to support dynamic dispatch.
type IExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsExpressionContext differentiates from other interfaces.
	IsExpressionContext()
}

type ExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyExpressionContext() *ExpressionContext {
	var p = new(ExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_expression
	return p
}

func InitEmptyExpressionContext(p *ExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_expression
}

func (*ExpressionContext) IsExpressionContext() {}

func NewExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ExpressionContext {
	var p = new(ExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_expression

	return p
}

func (s *ExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *ExpressionContext) CopyAll(ctx *ExpressionContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *ExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type NegateExpressionContext struct {
	ExpressionContext
}

func NewNegateExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NegateExpressionContext {
	var p = new(NegateExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *NegateExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NegateExpressionContext) EXCLAMATION() antlr.TerminalNode {
	return s.GetToken(PMLParserEXCLAMATION, 0)
}

func (s *NegateExpressionContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *NegateExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterNegateExpression(s)
	}
}

func (s *NegateExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitNegateExpression(s)
	}
}

func (s *NegateExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitNegateExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type PlusExpressionContext struct {
	ExpressionContext
	left  IExpressionContext
	right IExpressionContext
}

func NewPlusExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PlusExpressionContext {
	var p = new(PlusExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *PlusExpressionContext) GetLeft() IExpressionContext { return s.left }

func (s *PlusExpressionContext) GetRight() IExpressionContext { return s.right }

func (s *PlusExpressionContext) SetLeft(v IExpressionContext) { s.left = v }

func (s *PlusExpressionContext) SetRight(v IExpressionContext) { s.right = v }

func (s *PlusExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PlusExpressionContext) PLUS() antlr.TerminalNode {
	return s.GetToken(PMLParserPLUS, 0)
}

func (s *PlusExpressionContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *PlusExpressionContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *PlusExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterPlusExpression(s)
	}
}

func (s *PlusExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitPlusExpression(s)
	}
}

func (s *PlusExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitPlusExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type LogicalAndExpressionContext struct {
	ExpressionContext
	left  IExpressionContext
	right IExpressionContext
}

func NewLogicalAndExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LogicalAndExpressionContext {
	var p = new(LogicalAndExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *LogicalAndExpressionContext) GetLeft() IExpressionContext { return s.left }

func (s *LogicalAndExpressionContext) GetRight() IExpressionContext { return s.right }

func (s *LogicalAndExpressionContext) SetLeft(v IExpressionContext) { s.left = v }

func (s *LogicalAndExpressionContext) SetRight(v IExpressionContext) { s.right = v }

func (s *LogicalAndExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LogicalAndExpressionContext) LOGICAL_AND() antlr.TerminalNode {
	return s.GetToken(PMLParserLOGICAL_AND, 0)
}

func (s *LogicalAndExpressionContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *LogicalAndExpressionContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *LogicalAndExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterLogicalAndExpression(s)
	}
}

func (s *LogicalAndExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitLogicalAndExpression(s)
	}
}

func (s *LogicalAndExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitLogicalAndExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type OperationInvokeExpressionContext struct {
	ExpressionContext
}

func NewOperationInvokeExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *OperationInvokeExpressionContext {
	var p = new(OperationInvokeExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *OperationInvokeExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *OperationInvokeExpressionContext) OperationInvoke() IOperationInvokeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IOperationInvokeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IOperationInvokeContext)
}

func (s *OperationInvokeExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterOperationInvokeExpression(s)
	}
}

func (s *OperationInvokeExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitOperationInvokeExpression(s)
	}
}

func (s *OperationInvokeExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitOperationInvokeExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type VariableReferenceExpressionContext struct {
	ExpressionContext
}

func NewVariableReferenceExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *VariableReferenceExpressionContext {
	var p = new(VariableReferenceExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *VariableReferenceExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *VariableReferenceExpressionContext) VariableReference() IVariableReferenceContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IVariableReferenceContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IVariableReferenceContext)
}

func (s *VariableReferenceExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterVariableReferenceExpression(s)
	}
}

func (s *VariableReferenceExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitVariableReferenceExpression(s)
	}
}

func (s *VariableReferenceExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitVariableReferenceExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type LiteralExpressionContext struct {
	ExpressionContext
}

func NewLiteralExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LiteralExpressionContext {
	var p = new(LiteralExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *LiteralExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LiteralExpressionContext) Literal() ILiteralContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ILiteralContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ILiteralContext)
}

func (s *LiteralExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterLiteralExpression(s)
	}
}

func (s *LiteralExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitLiteralExpression(s)
	}
}

func (s *LiteralExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitLiteralExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type LogicalOrExpressionContext struct {
	ExpressionContext
	left  IExpressionContext
	right IExpressionContext
}

func NewLogicalOrExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LogicalOrExpressionContext {
	var p = new(LogicalOrExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *LogicalOrExpressionContext) GetLeft() IExpressionContext { return s.left }

func (s *LogicalOrExpressionContext) GetRight() IExpressionContext { return s.right }

func (s *LogicalOrExpressionContext) SetLeft(v IExpressionContext) { s.left = v }

func (s *LogicalOrExpressionContext) SetRight(v IExpressionContext) { s.right = v }

func (s *LogicalOrExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LogicalOrExpressionContext) LOGICAL_OR() antlr.TerminalNode {
	return s.GetToken(PMLParserLOGICAL_OR, 0)
}

func (s *LogicalOrExpressionContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *LogicalOrExpressionContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *LogicalOrExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterLogicalOrExpression(s)
	}
}

func (s *LogicalOrExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitLogicalOrExpression(s)
	}
}

func (s *LogicalOrExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitLogicalOrExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type ParenExpressionContext struct {
	ExpressionContext
}

func NewParenExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ParenExpressionContext {
	var p = new(ParenExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *ParenExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ParenExpressionContext) OPEN_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_PAREN, 0)
}

func (s *ParenExpressionContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ParenExpressionContext) CLOSE_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_PAREN, 0)
}

func (s *ParenExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterParenExpression(s)
	}
}

func (s *ParenExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitParenExpression(s)
	}
}

func (s *ParenExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitParenExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type IndexExpressionContext struct {
	ExpressionContext
}

func NewIndexExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *IndexExpressionContext {
	var p = new(IndexExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *IndexExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *IndexExpressionContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *IndexExpressionContext) Index() IIndexContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IIndexContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IIndexContext)
}

func (s *IndexExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterIndexExpression(s)
	}
}

func (s *IndexExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitIndexExpression(s)
	}
}

func (s *IndexExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitIndexExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type EqualsExpressionContext struct {
	ExpressionContext
	left  IExpressionContext
	right IExpressionContext
}

func NewEqualsExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *EqualsExpressionContext {
	var p = new(EqualsExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *EqualsExpressionContext) GetLeft() IExpressionContext { return s.left }

func (s *EqualsExpressionContext) GetRight() IExpressionContext { return s.right }

func (s *EqualsExpressionContext) SetLeft(v IExpressionContext) { s.left = v }

func (s *EqualsExpressionContext) SetRight(v IExpressionContext) { s.right = v }

func (s *EqualsExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *EqualsExpressionContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *EqualsExpressionContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *EqualsExpressionContext) EQUALS() antlr.TerminalNode {
	return s.GetToken(PMLParserEQUALS, 0)
}

func (s *EqualsExpressionContext) NOT_EQUALS() antlr.TerminalNode {
	return s.GetToken(PMLParserNOT_EQUALS, 0)
}

func (s *EqualsExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterEqualsExpression(s)
	}
}

func (s *EqualsExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitEqualsExpression(s)
	}
}

func (s *EqualsExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitEqualsExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) Expression() (localctx IExpressionContext) {
	return p.expression(0)
}

func (p *PMLParser) expression(_p int) (localctx IExpressionContext) {
	var _parentctx antlr.ParserRuleContext = p.GetParserRuleContext()

	_parentState := p.GetState()
	localctx = NewExpressionContext(p, p.GetParserRuleContext(), _parentState)
	var _prevctx IExpressionContext = localctx
	var _ antlr.ParserRuleContext = _prevctx // TODO: To prevent unused variable warning.
	_startState := 124
	p.EnterRecursionRule(localctx, 124, PMLParserRULE_expression, _p)
	var _la int

	var _alt int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(632)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 53, p.GetParserRuleContext()) {
	case 1:
		localctx = NewOperationInvokeExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx

		{
			p.SetState(623)
			p.OperationInvoke()
		}

	case 2:
		localctx = NewVariableReferenceExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(624)
			p.VariableReference()
		}

	case 3:
		localctx = NewLiteralExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(625)
			p.Literal()
		}

	case 4:
		localctx = NewParenExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(626)
			p.Match(PMLParserOPEN_PAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(627)
			p.expression(0)
		}
		{
			p.SetState(628)
			p.Match(PMLParserCLOSE_PAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 5:
		localctx = NewNegateExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(630)
			p.Match(PMLParserEXCLAMATION)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(631)
			p.expression(5)
		}

	case antlr.ATNInvalidAltNumber:
		goto errorExit
	}
	p.GetParserRuleContext().SetStop(p.GetTokenStream().LT(-1))
	p.SetState(650)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 55, p.GetParserRuleContext())
	if p.HasError() {
		goto errorExit
	}
	for _alt != 2 && _alt != antlr.ATNInvalidAltNumber {
		if _alt == 1 {
			if p.GetParseListeners() != nil {
				p.TriggerExitRuleEvent()
			}
			_prevctx = localctx
			p.SetState(648)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}

			switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 54, p.GetParserRuleContext()) {
			case 1:
				localctx = NewPlusExpressionContext(p, NewExpressionContext(p, _parentctx, _parentState))
				localctx.(*PlusExpressionContext).left = _prevctx

				p.PushNewRecursionContext(localctx, _startState, PMLParserRULE_expression)
				p.SetState(634)

				if !(p.Precpred(p.GetParserRuleContext(), 4)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 4)", ""))
					goto errorExit
				}
				{
					p.SetState(635)
					p.Match(PMLParserPLUS)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(636)

					var _x = p.expression(5)

					localctx.(*PlusExpressionContext).right = _x
				}

			case 2:
				localctx = NewEqualsExpressionContext(p, NewExpressionContext(p, _parentctx, _parentState))
				localctx.(*EqualsExpressionContext).left = _prevctx

				p.PushNewRecursionContext(localctx, _startState, PMLParserRULE_expression)
				p.SetState(637)

				if !(p.Precpred(p.GetParserRuleContext(), 3)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 3)", ""))
					goto errorExit
				}
				{
					p.SetState(638)
					_la = p.GetTokenStream().LA(1)

					if !(_la == PMLParserEQUALS || _la == PMLParserNOT_EQUALS) {
						p.GetErrorHandler().RecoverInline(p)
					} else {
						p.GetErrorHandler().ReportMatch(p)
						p.Consume()
					}
				}
				{
					p.SetState(639)

					var _x = p.expression(4)

					localctx.(*EqualsExpressionContext).right = _x
				}

			case 3:
				localctx = NewLogicalAndExpressionContext(p, NewExpressionContext(p, _parentctx, _parentState))
				localctx.(*LogicalAndExpressionContext).left = _prevctx

				p.PushNewRecursionContext(localctx, _startState, PMLParserRULE_expression)
				p.SetState(640)

				if !(p.Precpred(p.GetParserRuleContext(), 2)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 2)", ""))
					goto errorExit
				}
				{
					p.SetState(641)
					p.Match(PMLParserLOGICAL_AND)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(642)

					var _x = p.expression(3)

					localctx.(*LogicalAndExpressionContext).right = _x
				}

			case 4:
				localctx = NewLogicalOrExpressionContext(p, NewExpressionContext(p, _parentctx, _parentState))
				localctx.(*LogicalOrExpressionContext).left = _prevctx

				p.PushNewRecursionContext(localctx, _startState, PMLParserRULE_expression)
				p.SetState(643)

				if !(p.Precpred(p.GetParserRuleContext(), 1)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 1)", ""))
					goto errorExit
				}
				{
					p.SetState(644)
					p.Match(PMLParserLOGICAL_OR)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(645)

					var _x = p.expression(2)

					localctx.(*LogicalOrExpressionContext).right = _x
				}

			case 5:
				localctx = NewIndexExpressionContext(p, NewExpressionContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, PMLParserRULE_expression)
				p.SetState(646)

				if !(p.Precpred(p.GetParserRuleContext(), 6)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 6)", ""))
					goto errorExit
				}
				{
					p.SetState(647)
					p.Index()
				}

			case antlr.ATNInvalidAltNumber:
				goto errorExit
			}

		}
		p.SetState(652)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 55, p.GetParserRuleContext())
		if p.HasError() {
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.UnrollRecursionContexts(_parentctx)
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IExpressionListContext is an interface to support dynamic dispatch.
type IExpressionListContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AllExpression() []IExpressionContext
	Expression(i int) IExpressionContext
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsExpressionListContext differentiates from other interfaces.
	IsExpressionListContext()
}

type ExpressionListContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyExpressionListContext() *ExpressionListContext {
	var p = new(ExpressionListContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_expressionList
	return p
}

func InitEmptyExpressionListContext(p *ExpressionListContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_expressionList
}

func (*ExpressionListContext) IsExpressionListContext() {}

func NewExpressionListContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ExpressionListContext {
	var p = new(ExpressionListContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_expressionList

	return p
}

func (s *ExpressionListContext) GetParser() antlr.Parser { return s.parser }

func (s *ExpressionListContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *ExpressionListContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ExpressionListContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(PMLParserCOMMA)
}

func (s *ExpressionListContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(PMLParserCOMMA, i)
}

func (s *ExpressionListContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ExpressionListContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ExpressionListContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterExpressionList(s)
	}
}

func (s *ExpressionListContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitExpressionList(s)
	}
}

func (s *ExpressionListContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitExpressionList(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) ExpressionList() (localctx IExpressionListContext) {
	localctx = NewExpressionListContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 126, PMLParserRULE_expressionList)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(653)
		p.expression(0)
	}
	p.SetState(658)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == PMLParserCOMMA {
		{
			p.SetState(654)
			p.Match(PMLParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(655)
			p.expression(0)
		}

		p.SetState(660)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ILiteralContext is an interface to support dynamic dispatch.
type ILiteralContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsLiteralContext differentiates from other interfaces.
	IsLiteralContext()
}

type LiteralContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyLiteralContext() *LiteralContext {
	var p = new(LiteralContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_literal
	return p
}

func InitEmptyLiteralContext(p *LiteralContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_literal
}

func (*LiteralContext) IsLiteralContext() {}

func NewLiteralContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *LiteralContext {
	var p = new(LiteralContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_literal

	return p
}

func (s *LiteralContext) GetParser() antlr.Parser { return s.parser }

func (s *LiteralContext) CopyAll(ctx *LiteralContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *LiteralContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LiteralContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type MapLiteralContext struct {
	LiteralContext
}

func NewMapLiteralContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *MapLiteralContext {
	var p = new(MapLiteralContext)

	InitEmptyLiteralContext(&p.LiteralContext)
	p.parser = parser
	p.CopyAll(ctx.(*LiteralContext))

	return p
}

func (s *MapLiteralContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *MapLiteralContext) MapLit() IMapLitContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IMapLitContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IMapLitContext)
}

func (s *MapLiteralContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterMapLiteral(s)
	}
}

func (s *MapLiteralContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitMapLiteral(s)
	}
}

func (s *MapLiteralContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitMapLiteral(s)

	default:
		return t.VisitChildren(s)
	}
}

type StringLiteralContext struct {
	LiteralContext
}

func NewStringLiteralContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *StringLiteralContext {
	var p = new(StringLiteralContext)

	InitEmptyLiteralContext(&p.LiteralContext)
	p.parser = parser
	p.CopyAll(ctx.(*LiteralContext))

	return p
}

func (s *StringLiteralContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *StringLiteralContext) StringLit() IStringLitContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IStringLitContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IStringLitContext)
}

func (s *StringLiteralContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterStringLiteral(s)
	}
}

func (s *StringLiteralContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitStringLiteral(s)
	}
}

func (s *StringLiteralContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitStringLiteral(s)

	default:
		return t.VisitChildren(s)
	}
}

type BoolLiteralContext struct {
	LiteralContext
}

func NewBoolLiteralContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *BoolLiteralContext {
	var p = new(BoolLiteralContext)

	InitEmptyLiteralContext(&p.LiteralContext)
	p.parser = parser
	p.CopyAll(ctx.(*LiteralContext))

	return p
}

func (s *BoolLiteralContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BoolLiteralContext) BoolLit() IBoolLitContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBoolLitContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBoolLitContext)
}

func (s *BoolLiteralContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterBoolLiteral(s)
	}
}

func (s *BoolLiteralContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitBoolLiteral(s)
	}
}

func (s *BoolLiteralContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitBoolLiteral(s)

	default:
		return t.VisitChildren(s)
	}
}

type Int64LiteralContext struct {
	LiteralContext
}

func NewInt64LiteralContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *Int64LiteralContext {
	var p = new(Int64LiteralContext)

	InitEmptyLiteralContext(&p.LiteralContext)
	p.parser = parser
	p.CopyAll(ctx.(*LiteralContext))

	return p
}

func (s *Int64LiteralContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *Int64LiteralContext) Int64Lit() IInt64LitContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IInt64LitContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IInt64LitContext)
}

func (s *Int64LiteralContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterInt64Literal(s)
	}
}

func (s *Int64LiteralContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitInt64Literal(s)
	}
}

func (s *Int64LiteralContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitInt64Literal(s)

	default:
		return t.VisitChildren(s)
	}
}

type ArrayLiteralContext struct {
	LiteralContext
}

func NewArrayLiteralContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ArrayLiteralContext {
	var p = new(ArrayLiteralContext)

	InitEmptyLiteralContext(&p.LiteralContext)
	p.parser = parser
	p.CopyAll(ctx.(*LiteralContext))

	return p
}

func (s *ArrayLiteralContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ArrayLiteralContext) ArrayLit() IArrayLitContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IArrayLitContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IArrayLitContext)
}

func (s *ArrayLiteralContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterArrayLiteral(s)
	}
}

func (s *ArrayLiteralContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitArrayLiteral(s)
	}
}

func (s *ArrayLiteralContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitArrayLiteral(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) Literal() (localctx ILiteralContext) {
	localctx = NewLiteralContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 128, PMLParserRULE_literal)
	p.SetState(666)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case PMLParserDOUBLE_QUOTE_STRING:
		localctx = NewStringLiteralContext(p, localctx)
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(661)
			p.StringLit()
		}

	case PMLParserINT64_DECIMAL:
		localctx = NewInt64LiteralContext(p, localctx)
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(662)
			p.Int64Lit()
		}

	case PMLParserTRUE, PMLParserFALSE:
		localctx = NewBoolLiteralContext(p, localctx)
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(663)
			p.BoolLit()
		}

	case PMLParserOPEN_BRACKET:
		localctx = NewArrayLiteralContext(p, localctx)
		p.EnterOuterAlt(localctx, 4)
		{
			p.SetState(664)
			p.ArrayLit()
		}

	case PMLParserOPEN_CURLY:
		localctx = NewMapLiteralContext(p, localctx)
		p.EnterOuterAlt(localctx, 5)
		{
			p.SetState(665)
			p.MapLit()
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IInt64LitContext is an interface to support dynamic dispatch.
type IInt64LitContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	INT64_DECIMAL() antlr.TerminalNode

	// IsInt64LitContext differentiates from other interfaces.
	IsInt64LitContext()
}

type Int64LitContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyInt64LitContext() *Int64LitContext {
	var p = new(Int64LitContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_int64Lit
	return p
}

func InitEmptyInt64LitContext(p *Int64LitContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_int64Lit
}

func (*Int64LitContext) IsInt64LitContext() {}

func NewInt64LitContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *Int64LitContext {
	var p = new(Int64LitContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_int64Lit

	return p
}

func (s *Int64LitContext) GetParser() antlr.Parser { return s.parser }

func (s *Int64LitContext) INT64_DECIMAL() antlr.TerminalNode {
	return s.GetToken(PMLParserINT64_DECIMAL, 0)
}

func (s *Int64LitContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *Int64LitContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *Int64LitContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterInt64Lit(s)
	}
}

func (s *Int64LitContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitInt64Lit(s)
	}
}

func (s *Int64LitContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitInt64Lit(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) Int64Lit() (localctx IInt64LitContext) {
	localctx = NewInt64LitContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 130, PMLParserRULE_int64Lit)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(668)
		p.Match(PMLParserINT64_DECIMAL)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IStringLitContext is an interface to support dynamic dispatch.
type IStringLitContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	DOUBLE_QUOTE_STRING() antlr.TerminalNode

	// IsStringLitContext differentiates from other interfaces.
	IsStringLitContext()
}

type StringLitContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyStringLitContext() *StringLitContext {
	var p = new(StringLitContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_stringLit
	return p
}

func InitEmptyStringLitContext(p *StringLitContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_stringLit
}

func (*StringLitContext) IsStringLitContext() {}

func NewStringLitContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *StringLitContext {
	var p = new(StringLitContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_stringLit

	return p
}

func (s *StringLitContext) GetParser() antlr.Parser { return s.parser }

func (s *StringLitContext) DOUBLE_QUOTE_STRING() antlr.TerminalNode {
	return s.GetToken(PMLParserDOUBLE_QUOTE_STRING, 0)
}

func (s *StringLitContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *StringLitContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *StringLitContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterStringLit(s)
	}
}

func (s *StringLitContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitStringLit(s)
	}
}

func (s *StringLitContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitStringLit(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) StringLit() (localctx IStringLitContext) {
	localctx = NewStringLitContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 132, PMLParserRULE_stringLit)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(670)
		p.Match(PMLParserDOUBLE_QUOTE_STRING)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IBoolLitContext is an interface to support dynamic dispatch.
type IBoolLitContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	TRUE() antlr.TerminalNode
	FALSE() antlr.TerminalNode

	// IsBoolLitContext differentiates from other interfaces.
	IsBoolLitContext()
}

type BoolLitContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyBoolLitContext() *BoolLitContext {
	var p = new(BoolLitContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_boolLit
	return p
}

func InitEmptyBoolLitContext(p *BoolLitContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_boolLit
}

func (*BoolLitContext) IsBoolLitContext() {}

func NewBoolLitContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *BoolLitContext {
	var p = new(BoolLitContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_boolLit

	return p
}

func (s *BoolLitContext) GetParser() antlr.Parser { return s.parser }

func (s *BoolLitContext) TRUE() antlr.TerminalNode {
	return s.GetToken(PMLParserTRUE, 0)
}

func (s *BoolLitContext) FALSE() antlr.TerminalNode {
	return s.GetToken(PMLParserFALSE, 0)
}

func (s *BoolLitContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BoolLitContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *BoolLitContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterBoolLit(s)
	}
}

func (s *BoolLitContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitBoolLit(s)
	}
}

func (s *BoolLitContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitBoolLit(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) BoolLit() (localctx IBoolLitContext) {
	localctx = NewBoolLitContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 134, PMLParserRULE_boolLit)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(672)
		_la = p.GetTokenStream().LA(1)

		if !(_la == PMLParserTRUE || _la == PMLParserFALSE) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IArrayLitContext is an interface to support dynamic dispatch.
type IArrayLitContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	OPEN_BRACKET() antlr.TerminalNode
	CLOSE_BRACKET() antlr.TerminalNode
	ExpressionList() IExpressionListContext

	// IsArrayLitContext differentiates from other interfaces.
	IsArrayLitContext()
}

type ArrayLitContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyArrayLitContext() *ArrayLitContext {
	var p = new(ArrayLitContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_arrayLit
	return p
}

func InitEmptyArrayLitContext(p *ArrayLitContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_arrayLit
}

func (*ArrayLitContext) IsArrayLitContext() {}

func NewArrayLitContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ArrayLitContext {
	var p = new(ArrayLitContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_arrayLit

	return p
}

func (s *ArrayLitContext) GetParser() antlr.Parser { return s.parser }

func (s *ArrayLitContext) OPEN_BRACKET() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_BRACKET, 0)
}

func (s *ArrayLitContext) CLOSE_BRACKET() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_BRACKET, 0)
}

func (s *ArrayLitContext) ExpressionList() IExpressionListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionListContext)
}

func (s *ArrayLitContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ArrayLitContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ArrayLitContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterArrayLit(s)
	}
}

func (s *ArrayLitContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitArrayLit(s)
	}
}

func (s *ArrayLitContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitArrayLit(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) ArrayLit() (localctx IArrayLitContext) {
	localctx = NewArrayLitContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 136, PMLParserRULE_arrayLit)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(674)
		p.Match(PMLParserOPEN_BRACKET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(676)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if (int64((_la-67)) & ^0x3f) == 0 && ((int64(1)<<(_la-67))&6815919) != 0 {
		{
			p.SetState(675)
			p.ExpressionList()
		}

	}
	{
		p.SetState(678)
		p.Match(PMLParserCLOSE_BRACKET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IStringArrayLitContext is an interface to support dynamic dispatch.
type IStringArrayLitContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	OPEN_BRACKET() antlr.TerminalNode
	CLOSE_BRACKET() antlr.TerminalNode
	AllStringLit() []IStringLitContext
	StringLit(i int) IStringLitContext
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsStringArrayLitContext differentiates from other interfaces.
	IsStringArrayLitContext()
}

type StringArrayLitContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyStringArrayLitContext() *StringArrayLitContext {
	var p = new(StringArrayLitContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_stringArrayLit
	return p
}

func InitEmptyStringArrayLitContext(p *StringArrayLitContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_stringArrayLit
}

func (*StringArrayLitContext) IsStringArrayLitContext() {}

func NewStringArrayLitContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *StringArrayLitContext {
	var p = new(StringArrayLitContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_stringArrayLit

	return p
}

func (s *StringArrayLitContext) GetParser() antlr.Parser { return s.parser }

func (s *StringArrayLitContext) OPEN_BRACKET() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_BRACKET, 0)
}

func (s *StringArrayLitContext) CLOSE_BRACKET() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_BRACKET, 0)
}

func (s *StringArrayLitContext) AllStringLit() []IStringLitContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IStringLitContext); ok {
			len++
		}
	}

	tst := make([]IStringLitContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IStringLitContext); ok {
			tst[i] = t.(IStringLitContext)
			i++
		}
	}

	return tst
}

func (s *StringArrayLitContext) StringLit(i int) IStringLitContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IStringLitContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IStringLitContext)
}

func (s *StringArrayLitContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(PMLParserCOMMA)
}

func (s *StringArrayLitContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(PMLParserCOMMA, i)
}

func (s *StringArrayLitContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *StringArrayLitContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *StringArrayLitContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterStringArrayLit(s)
	}
}

func (s *StringArrayLitContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitStringArrayLit(s)
	}
}

func (s *StringArrayLitContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitStringArrayLit(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) StringArrayLit() (localctx IStringArrayLitContext) {
	localctx = NewStringArrayLitContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 138, PMLParserRULE_stringArrayLit)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(680)
		p.Match(PMLParserOPEN_BRACKET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(689)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserDOUBLE_QUOTE_STRING {
		{
			p.SetState(681)
			p.StringLit()
		}
		p.SetState(686)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		for _la == PMLParserCOMMA {
			{
				p.SetState(682)
				p.Match(PMLParserCOMMA)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(683)
				p.StringLit()
			}

			p.SetState(688)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}
			_la = p.GetTokenStream().LA(1)
		}

	}
	{
		p.SetState(691)
		p.Match(PMLParserCLOSE_BRACKET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IMapLitContext is an interface to support dynamic dispatch.
type IMapLitContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	OPEN_CURLY() antlr.TerminalNode
	CLOSE_CURLY() antlr.TerminalNode
	AllElement() []IElementContext
	Element(i int) IElementContext
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsMapLitContext differentiates from other interfaces.
	IsMapLitContext()
}

type MapLitContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyMapLitContext() *MapLitContext {
	var p = new(MapLitContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_mapLit
	return p
}

func InitEmptyMapLitContext(p *MapLitContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_mapLit
}

func (*MapLitContext) IsMapLitContext() {}

func NewMapLitContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *MapLitContext {
	var p = new(MapLitContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_mapLit

	return p
}

func (s *MapLitContext) GetParser() antlr.Parser { return s.parser }

func (s *MapLitContext) OPEN_CURLY() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_CURLY, 0)
}

func (s *MapLitContext) CLOSE_CURLY() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_CURLY, 0)
}

func (s *MapLitContext) AllElement() []IElementContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IElementContext); ok {
			len++
		}
	}

	tst := make([]IElementContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IElementContext); ok {
			tst[i] = t.(IElementContext)
			i++
		}
	}

	return tst
}

func (s *MapLitContext) Element(i int) IElementContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IElementContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IElementContext)
}

func (s *MapLitContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(PMLParserCOMMA)
}

func (s *MapLitContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(PMLParserCOMMA, i)
}

func (s *MapLitContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *MapLitContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *MapLitContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterMapLit(s)
	}
}

func (s *MapLitContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitMapLit(s)
	}
}

func (s *MapLitContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitMapLit(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) MapLit() (localctx IMapLitContext) {
	localctx = NewMapLitContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 140, PMLParserRULE_mapLit)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(693)
		p.Match(PMLParserOPEN_CURLY)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(702)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if (int64((_la-67)) & ^0x3f) == 0 && ((int64(1)<<(_la-67))&6815919) != 0 {
		{
			p.SetState(694)
			p.Element()
		}
		p.SetState(699)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		for _la == PMLParserCOMMA {
			{
				p.SetState(695)
				p.Match(PMLParserCOMMA)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(696)
				p.Element()
			}

			p.SetState(701)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}
			_la = p.GetTokenStream().LA(1)
		}

	}
	{
		p.SetState(704)
		p.Match(PMLParserCLOSE_CURLY)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IElementContext is an interface to support dynamic dispatch.
type IElementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetKey returns the key rule contexts.
	GetKey() IExpressionContext

	// GetValue returns the value rule contexts.
	GetValue() IExpressionContext

	// SetKey sets the key rule contexts.
	SetKey(IExpressionContext)

	// SetValue sets the value rule contexts.
	SetValue(IExpressionContext)

	// Getter signatures
	COLON() antlr.TerminalNode
	AllExpression() []IExpressionContext
	Expression(i int) IExpressionContext

	// IsElementContext differentiates from other interfaces.
	IsElementContext()
}

type ElementContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
	key    IExpressionContext
	value  IExpressionContext
}

func NewEmptyElementContext() *ElementContext {
	var p = new(ElementContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_element
	return p
}

func InitEmptyElementContext(p *ElementContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_element
}

func (*ElementContext) IsElementContext() {}

func NewElementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ElementContext {
	var p = new(ElementContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_element

	return p
}

func (s *ElementContext) GetParser() antlr.Parser { return s.parser }

func (s *ElementContext) GetKey() IExpressionContext { return s.key }

func (s *ElementContext) GetValue() IExpressionContext { return s.value }

func (s *ElementContext) SetKey(v IExpressionContext) { s.key = v }

func (s *ElementContext) SetValue(v IExpressionContext) { s.value = v }

func (s *ElementContext) COLON() antlr.TerminalNode {
	return s.GetToken(PMLParserCOLON, 0)
}

func (s *ElementContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *ElementContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ElementContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ElementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ElementContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterElement(s)
	}
}

func (s *ElementContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitElement(s)
	}
}

func (s *ElementContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitElement(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) Element() (localctx IElementContext) {
	localctx = NewElementContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 142, PMLParserRULE_element)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(706)

		var _x = p.expression(0)

		localctx.(*ElementContext).key = _x
	}
	{
		p.SetState(707)
		p.Match(PMLParserCOLON)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(708)

		var _x = p.expression(0)

		localctx.(*ElementContext).value = _x
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IVariableReferenceContext is an interface to support dynamic dispatch.
type IVariableReferenceContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	ID() antlr.TerminalNode

	// IsVariableReferenceContext differentiates from other interfaces.
	IsVariableReferenceContext()
}

type VariableReferenceContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyVariableReferenceContext() *VariableReferenceContext {
	var p = new(VariableReferenceContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_variableReference
	return p
}

func InitEmptyVariableReferenceContext(p *VariableReferenceContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_variableReference
}

func (*VariableReferenceContext) IsVariableReferenceContext() {}

func NewVariableReferenceContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *VariableReferenceContext {
	var p = new(VariableReferenceContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_variableReference

	return p
}

func (s *VariableReferenceContext) GetParser() antlr.Parser { return s.parser }

func (s *VariableReferenceContext) ID() antlr.TerminalNode {
	return s.GetToken(PMLParserID, 0)
}

func (s *VariableReferenceContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *VariableReferenceContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *VariableReferenceContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterVariableReference(s)
	}
}

func (s *VariableReferenceContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitVariableReference(s)
	}
}

func (s *VariableReferenceContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitVariableReference(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) VariableReference() (localctx IVariableReferenceContext) {
	localctx = NewVariableReferenceContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 144, PMLParserRULE_variableReference)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(710)
		p.Match(PMLParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IIndexContext is an interface to support dynamic dispatch.
type IIndexContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsIndexContext differentiates from other interfaces.
	IsIndexContext()
}

type IndexContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyIndexContext() *IndexContext {
	var p = new(IndexContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_index
	return p
}

func InitEmptyIndexContext(p *IndexContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_index
}

func (*IndexContext) IsIndexContext() {}

func NewIndexContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *IndexContext {
	var p = new(IndexContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_index

	return p
}

func (s *IndexContext) GetParser() antlr.Parser { return s.parser }

func (s *IndexContext) CopyAll(ctx *IndexContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *IndexContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *IndexContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type DotIndexContext struct {
	IndexContext
	key IIdIndexContext
}

func NewDotIndexContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *DotIndexContext {
	var p = new(DotIndexContext)

	InitEmptyIndexContext(&p.IndexContext)
	p.parser = parser
	p.CopyAll(ctx.(*IndexContext))

	return p
}

func (s *DotIndexContext) GetKey() IIdIndexContext { return s.key }

func (s *DotIndexContext) SetKey(v IIdIndexContext) { s.key = v }

func (s *DotIndexContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DotIndexContext) DOT() antlr.TerminalNode {
	return s.GetToken(PMLParserDOT, 0)
}

func (s *DotIndexContext) IdIndex() IIdIndexContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IIdIndexContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IIdIndexContext)
}

func (s *DotIndexContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterDotIndex(s)
	}
}

func (s *DotIndexContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitDotIndex(s)
	}
}

func (s *DotIndexContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitDotIndex(s)

	default:
		return t.VisitChildren(s)
	}
}

type BracketIndexContext struct {
	IndexContext
	key IExpressionContext
}

func NewBracketIndexContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *BracketIndexContext {
	var p = new(BracketIndexContext)

	InitEmptyIndexContext(&p.IndexContext)
	p.parser = parser
	p.CopyAll(ctx.(*IndexContext))

	return p
}

func (s *BracketIndexContext) GetKey() IExpressionContext { return s.key }

func (s *BracketIndexContext) SetKey(v IExpressionContext) { s.key = v }

func (s *BracketIndexContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BracketIndexContext) OPEN_BRACKET() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_BRACKET, 0)
}

func (s *BracketIndexContext) CLOSE_BRACKET() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_BRACKET, 0)
}

func (s *BracketIndexContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *BracketIndexContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterBracketIndex(s)
	}
}

func (s *BracketIndexContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitBracketIndex(s)
	}
}

func (s *BracketIndexContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitBracketIndex(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) Index() (localctx IIndexContext) {
	localctx = NewIndexContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 146, PMLParserRULE_index)
	p.SetState(718)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case PMLParserOPEN_BRACKET:
		localctx = NewBracketIndexContext(p, localctx)
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(712)
			p.Match(PMLParserOPEN_BRACKET)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(713)

			var _x = p.expression(0)

			localctx.(*BracketIndexContext).key = _x
		}
		{
			p.SetState(714)
			p.Match(PMLParserCLOSE_BRACKET)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case PMLParserDOT:
		localctx = NewDotIndexContext(p, localctx)
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(716)
			p.Match(PMLParserDOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(717)

			var _x = p.IdIndex()

			localctx.(*DotIndexContext).key = _x
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IOperationInvokeContext is an interface to support dynamic dispatch.
type IOperationInvokeContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	ID() antlr.TerminalNode
	OperationInvokeArgs() IOperationInvokeArgsContext

	// IsOperationInvokeContext differentiates from other interfaces.
	IsOperationInvokeContext()
}

type OperationInvokeContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyOperationInvokeContext() *OperationInvokeContext {
	var p = new(OperationInvokeContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_operationInvoke
	return p
}

func InitEmptyOperationInvokeContext(p *OperationInvokeContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_operationInvoke
}

func (*OperationInvokeContext) IsOperationInvokeContext() {}

func NewOperationInvokeContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *OperationInvokeContext {
	var p = new(OperationInvokeContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_operationInvoke

	return p
}

func (s *OperationInvokeContext) GetParser() antlr.Parser { return s.parser }

func (s *OperationInvokeContext) ID() antlr.TerminalNode {
	return s.GetToken(PMLParserID, 0)
}

func (s *OperationInvokeContext) OperationInvokeArgs() IOperationInvokeArgsContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IOperationInvokeArgsContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IOperationInvokeArgsContext)
}

func (s *OperationInvokeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *OperationInvokeContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *OperationInvokeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterOperationInvoke(s)
	}
}

func (s *OperationInvokeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitOperationInvoke(s)
	}
}

func (s *OperationInvokeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitOperationInvoke(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) OperationInvoke() (localctx IOperationInvokeContext) {
	localctx = NewOperationInvokeContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 148, PMLParserRULE_operationInvoke)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(720)
		p.Match(PMLParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(721)
		p.OperationInvokeArgs()
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IOperationInvokeArgsContext is an interface to support dynamic dispatch.
type IOperationInvokeArgsContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	OPEN_PAREN() antlr.TerminalNode
	CLOSE_PAREN() antlr.TerminalNode
	AllOperationInvokeArg() []IOperationInvokeArgContext
	OperationInvokeArg(i int) IOperationInvokeArgContext
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsOperationInvokeArgsContext differentiates from other interfaces.
	IsOperationInvokeArgsContext()
}

type OperationInvokeArgsContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyOperationInvokeArgsContext() *OperationInvokeArgsContext {
	var p = new(OperationInvokeArgsContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_operationInvokeArgs
	return p
}

func InitEmptyOperationInvokeArgsContext(p *OperationInvokeArgsContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_operationInvokeArgs
}

func (*OperationInvokeArgsContext) IsOperationInvokeArgsContext() {}

func NewOperationInvokeArgsContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *OperationInvokeArgsContext {
	var p = new(OperationInvokeArgsContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_operationInvokeArgs

	return p
}

func (s *OperationInvokeArgsContext) GetParser() antlr.Parser { return s.parser }

func (s *OperationInvokeArgsContext) OPEN_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserOPEN_PAREN, 0)
}

func (s *OperationInvokeArgsContext) CLOSE_PAREN() antlr.TerminalNode {
	return s.GetToken(PMLParserCLOSE_PAREN, 0)
}

func (s *OperationInvokeArgsContext) AllOperationInvokeArg() []IOperationInvokeArgContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IOperationInvokeArgContext); ok {
			len++
		}
	}

	tst := make([]IOperationInvokeArgContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IOperationInvokeArgContext); ok {
			tst[i] = t.(IOperationInvokeArgContext)
			i++
		}
	}

	return tst
}

func (s *OperationInvokeArgsContext) OperationInvokeArg(i int) IOperationInvokeArgContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IOperationInvokeArgContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IOperationInvokeArgContext)
}

func (s *OperationInvokeArgsContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(PMLParserCOMMA)
}

func (s *OperationInvokeArgsContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(PMLParserCOMMA, i)
}

func (s *OperationInvokeArgsContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *OperationInvokeArgsContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *OperationInvokeArgsContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterOperationInvokeArgs(s)
	}
}

func (s *OperationInvokeArgsContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitOperationInvokeArgs(s)
	}
}

func (s *OperationInvokeArgsContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitOperationInvokeArgs(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) OperationInvokeArgs() (localctx IOperationInvokeArgsContext) {
	localctx = NewOperationInvokeArgsContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 150, PMLParserRULE_operationInvokeArgs)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(723)
		p.Match(PMLParserOPEN_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(732)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == PMLParserID {
		{
			p.SetState(724)
			p.OperationInvokeArg()
		}
		p.SetState(729)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		for _la == PMLParserCOMMA {
			{
				p.SetState(725)
				p.Match(PMLParserCOMMA)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(726)
				p.OperationInvokeArg()
			}

			p.SetState(731)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}
			_la = p.GetTokenStream().LA(1)
		}

	}
	{
		p.SetState(734)
		p.Match(PMLParserCLOSE_PAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IOperationInvokeArgContext is an interface to support dynamic dispatch.
type IOperationInvokeArgContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	ID() antlr.TerminalNode
	ASSIGN_EQUALS() antlr.TerminalNode
	Expression() IExpressionContext

	// IsOperationInvokeArgContext differentiates from other interfaces.
	IsOperationInvokeArgContext()
}

type OperationInvokeArgContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyOperationInvokeArgContext() *OperationInvokeArgContext {
	var p = new(OperationInvokeArgContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_operationInvokeArg
	return p
}

func InitEmptyOperationInvokeArgContext(p *OperationInvokeArgContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_operationInvokeArg
}

func (*OperationInvokeArgContext) IsOperationInvokeArgContext() {}

func NewOperationInvokeArgContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *OperationInvokeArgContext {
	var p = new(OperationInvokeArgContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_operationInvokeArg

	return p
}

func (s *OperationInvokeArgContext) GetParser() antlr.Parser { return s.parser }

func (s *OperationInvokeArgContext) ID() antlr.TerminalNode {
	return s.GetToken(PMLParserID, 0)
}

func (s *OperationInvokeArgContext) ASSIGN_EQUALS() antlr.TerminalNode {
	return s.GetToken(PMLParserASSIGN_EQUALS, 0)
}

func (s *OperationInvokeArgContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *OperationInvokeArgContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *OperationInvokeArgContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *OperationInvokeArgContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterOperationInvokeArg(s)
	}
}

func (s *OperationInvokeArgContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitOperationInvokeArg(s)
	}
}

func (s *OperationInvokeArgContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitOperationInvokeArg(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) OperationInvokeArg() (localctx IOperationInvokeArgContext) {
	localctx = NewOperationInvokeArgContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 152, PMLParserRULE_operationInvokeArg)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(736)
		p.Match(PMLParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(737)
		p.Match(PMLParserASSIGN_EQUALS)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(738)
		p.expression(0)
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IIdIndexContext is an interface to support dynamic dispatch.
type IIdIndexContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	ID() antlr.TerminalNode
	OPERATION() antlr.TerminalNode
	ADMIN_OP() antlr.TerminalNode
	RESOURCE_OP() antlr.TerminalNode
	QUERY() antlr.TerminalNode
	FUNCTION() antlr.TerminalNode
	REQUIRE() antlr.TerminalNode
	ROUTINE() antlr.TerminalNode
	CREATE() antlr.TerminalNode
	DELETE() antlr.TerminalNode
	RULE() antlr.TerminalNode
	WHEN() antlr.TerminalNode
	PERFORMS() antlr.TerminalNode
	ON() antlr.TerminalNode
	IN() antlr.TerminalNode
	DO() antlr.TerminalNode
	ANY() antlr.TerminalNode
	DISJ() antlr.TerminalNode
	CONJ() antlr.TerminalNode
	INCLUDE() antlr.TerminalNode
	EXCLUDE() antlr.TerminalNode
	INTERSECTION() antlr.TerminalNode
	UNION() antlr.TerminalNode
	PROCESS() antlr.TerminalNode
	ASSIGN() antlr.TerminalNode
	DEASSIGN() antlr.TerminalNode
	FROM() antlr.TerminalNode
	OF() antlr.TerminalNode
	TO() antlr.TerminalNode
	ASSOCIATE() antlr.TerminalNode
	WITH() antlr.TerminalNode
	DISSOCIATE() antlr.TerminalNode
	DENY() antlr.TerminalNode
	PROHIBITION() antlr.TerminalNode
	ARSET() antlr.TerminalNode
	OBLIGATION() antlr.TerminalNode
	USER() antlr.TerminalNode
	NODE() antlr.TerminalNode
	PC() antlr.TerminalNode
	OA() antlr.TerminalNode
	UA() antlr.TerminalNode
	O() antlr.TerminalNode
	U() antlr.TerminalNode
	BREAK() antlr.TerminalNode
	DEFAULT() antlr.TerminalNode
	MAP() antlr.TerminalNode
	ELSE() antlr.TerminalNode
	CONST() antlr.TerminalNode
	IF() antlr.TerminalNode
	RANGE() antlr.TerminalNode
	CONTINUE() antlr.TerminalNode
	FOREACH() antlr.TerminalNode
	RETURN() antlr.TerminalNode
	VAR() antlr.TerminalNode
	STRING_TYPE() antlr.TerminalNode
	BOOL_TYPE() antlr.TerminalNode
	VOID_TYPE() antlr.TerminalNode
	ARRAY_TYPE() antlr.TerminalNode
	INT64_TYPE() antlr.TerminalNode
	NIL_LIT() antlr.TerminalNode
	TRUE() antlr.TerminalNode
	FALSE() antlr.TerminalNode
	EVENT_CTX() antlr.TerminalNode

	// IsIdIndexContext differentiates from other interfaces.
	IsIdIndexContext()
}

type IdIndexContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyIdIndexContext() *IdIndexContext {
	var p = new(IdIndexContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_idIndex
	return p
}

func InitEmptyIdIndexContext(p *IdIndexContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = PMLParserRULE_idIndex
}

func (*IdIndexContext) IsIdIndexContext() {}

func NewIdIndexContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *IdIndexContext {
	var p = new(IdIndexContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = PMLParserRULE_idIndex

	return p
}

func (s *IdIndexContext) GetParser() antlr.Parser { return s.parser }

func (s *IdIndexContext) ID() antlr.TerminalNode {
	return s.GetToken(PMLParserID, 0)
}

func (s *IdIndexContext) OPERATION() antlr.TerminalNode {
	return s.GetToken(PMLParserOPERATION, 0)
}

func (s *IdIndexContext) ADMIN_OP() antlr.TerminalNode {
	return s.GetToken(PMLParserADMIN_OP, 0)
}

func (s *IdIndexContext) RESOURCE_OP() antlr.TerminalNode {
	return s.GetToken(PMLParserRESOURCE_OP, 0)
}

func (s *IdIndexContext) QUERY() antlr.TerminalNode {
	return s.GetToken(PMLParserQUERY, 0)
}

func (s *IdIndexContext) FUNCTION() antlr.TerminalNode {
	return s.GetToken(PMLParserFUNCTION, 0)
}

func (s *IdIndexContext) REQUIRE() antlr.TerminalNode {
	return s.GetToken(PMLParserREQUIRE, 0)
}

func (s *IdIndexContext) ROUTINE() antlr.TerminalNode {
	return s.GetToken(PMLParserROUTINE, 0)
}

func (s *IdIndexContext) CREATE() antlr.TerminalNode {
	return s.GetToken(PMLParserCREATE, 0)
}

func (s *IdIndexContext) DELETE() antlr.TerminalNode {
	return s.GetToken(PMLParserDELETE, 0)
}

func (s *IdIndexContext) RULE() antlr.TerminalNode {
	return s.GetToken(PMLParserRULE, 0)
}

func (s *IdIndexContext) WHEN() antlr.TerminalNode {
	return s.GetToken(PMLParserWHEN, 0)
}

func (s *IdIndexContext) PERFORMS() antlr.TerminalNode {
	return s.GetToken(PMLParserPERFORMS, 0)
}

func (s *IdIndexContext) ON() antlr.TerminalNode {
	return s.GetToken(PMLParserON, 0)
}

func (s *IdIndexContext) IN() antlr.TerminalNode {
	return s.GetToken(PMLParserIN, 0)
}

func (s *IdIndexContext) DO() antlr.TerminalNode {
	return s.GetToken(PMLParserDO, 0)
}

func (s *IdIndexContext) ANY() antlr.TerminalNode {
	return s.GetToken(PMLParserANY, 0)
}

func (s *IdIndexContext) DISJ() antlr.TerminalNode {
	return s.GetToken(PMLParserDISJ, 0)
}

func (s *IdIndexContext) CONJ() antlr.TerminalNode {
	return s.GetToken(PMLParserCONJ, 0)
}

func (s *IdIndexContext) INCLUDE() antlr.TerminalNode {
	return s.GetToken(PMLParserINCLUDE, 0)
}

func (s *IdIndexContext) EXCLUDE() antlr.TerminalNode {
	return s.GetToken(PMLParserEXCLUDE, 0)
}

func (s *IdIndexContext) INTERSECTION() antlr.TerminalNode {
	return s.GetToken(PMLParserINTERSECTION, 0)
}

func (s *IdIndexContext) UNION() antlr.TerminalNode {
	return s.GetToken(PMLParserUNION, 0)
}

func (s *IdIndexContext) PROCESS() antlr.TerminalNode {
	return s.GetToken(PMLParserPROCESS, 0)
}

func (s *IdIndexContext) ASSIGN() antlr.TerminalNode {
	return s.GetToken(PMLParserASSIGN, 0)
}

func (s *IdIndexContext) DEASSIGN() antlr.TerminalNode {
	return s.GetToken(PMLParserDEASSIGN, 0)
}

func (s *IdIndexContext) FROM() antlr.TerminalNode {
	return s.GetToken(PMLParserFROM, 0)
}

func (s *IdIndexContext) OF() antlr.TerminalNode {
	return s.GetToken(PMLParserOF, 0)
}

func (s *IdIndexContext) TO() antlr.TerminalNode {
	return s.GetToken(PMLParserTO, 0)
}

func (s *IdIndexContext) ASSOCIATE() antlr.TerminalNode {
	return s.GetToken(PMLParserASSOCIATE, 0)
}

func (s *IdIndexContext) WITH() antlr.TerminalNode {
	return s.GetToken(PMLParserWITH, 0)
}

func (s *IdIndexContext) DISSOCIATE() antlr.TerminalNode {
	return s.GetToken(PMLParserDISSOCIATE, 0)
}

func (s *IdIndexContext) DENY() antlr.TerminalNode {
	return s.GetToken(PMLParserDENY, 0)
}

func (s *IdIndexContext) PROHIBITION() antlr.TerminalNode {
	return s.GetToken(PMLParserPROHIBITION, 0)
}

func (s *IdIndexContext) ARSET() antlr.TerminalNode {
	return s.GetToken(PMLParserARSET, 0)
}

func (s *IdIndexContext) OBLIGATION() antlr.TerminalNode {
	return s.GetToken(PMLParserOBLIGATION, 0)
}

func (s *IdIndexContext) USER() antlr.TerminalNode {
	return s.GetToken(PMLParserUSER, 0)
}

func (s *IdIndexContext) NODE() antlr.TerminalNode {
	return s.GetToken(PMLParserNODE, 0)
}

func (s *IdIndexContext) PC() antlr.TerminalNode {
	return s.GetToken(PMLParserPC, 0)
}

func (s *IdIndexContext) OA() antlr.TerminalNode {
	return s.GetToken(PMLParserOA, 0)
}

func (s *IdIndexContext) UA() antlr.TerminalNode {
	return s.GetToken(PMLParserUA, 0)
}

func (s *IdIndexContext) O() antlr.TerminalNode {
	return s.GetToken(PMLParserO, 0)
}

func (s *IdIndexContext) U() antlr.TerminalNode {
	return s.GetToken(PMLParserU, 0)
}

func (s *IdIndexContext) BREAK() antlr.TerminalNode {
	return s.GetToken(PMLParserBREAK, 0)
}

func (s *IdIndexContext) DEFAULT() antlr.TerminalNode {
	return s.GetToken(PMLParserDEFAULT, 0)
}

func (s *IdIndexContext) MAP() antlr.TerminalNode {
	return s.GetToken(PMLParserMAP, 0)
}

func (s *IdIndexContext) ELSE() antlr.TerminalNode {
	return s.GetToken(PMLParserELSE, 0)
}

func (s *IdIndexContext) CONST() antlr.TerminalNode {
	return s.GetToken(PMLParserCONST, 0)
}

func (s *IdIndexContext) IF() antlr.TerminalNode {
	return s.GetToken(PMLParserIF, 0)
}

func (s *IdIndexContext) RANGE() antlr.TerminalNode {
	return s.GetToken(PMLParserRANGE, 0)
}

func (s *IdIndexContext) CONTINUE() antlr.TerminalNode {
	return s.GetToken(PMLParserCONTINUE, 0)
}

func (s *IdIndexContext) FOREACH() antlr.TerminalNode {
	return s.GetToken(PMLParserFOREACH, 0)
}

func (s *IdIndexContext) RETURN() antlr.TerminalNode {
	return s.GetToken(PMLParserRETURN, 0)
}

func (s *IdIndexContext) VAR() antlr.TerminalNode {
	return s.GetToken(PMLParserVAR, 0)
}

func (s *IdIndexContext) STRING_TYPE() antlr.TerminalNode {
	return s.GetToken(PMLParserSTRING_TYPE, 0)
}

func (s *IdIndexContext) BOOL_TYPE() antlr.TerminalNode {
	return s.GetToken(PMLParserBOOL_TYPE, 0)
}

func (s *IdIndexContext) VOID_TYPE() antlr.TerminalNode {
	return s.GetToken(PMLParserVOID_TYPE, 0)
}

func (s *IdIndexContext) ARRAY_TYPE() antlr.TerminalNode {
	return s.GetToken(PMLParserARRAY_TYPE, 0)
}

func (s *IdIndexContext) INT64_TYPE() antlr.TerminalNode {
	return s.GetToken(PMLParserINT64_TYPE, 0)
}

func (s *IdIndexContext) NIL_LIT() antlr.TerminalNode {
	return s.GetToken(PMLParserNIL_LIT, 0)
}

func (s *IdIndexContext) TRUE() antlr.TerminalNode {
	return s.GetToken(PMLParserTRUE, 0)
}

func (s *IdIndexContext) FALSE() antlr.TerminalNode {
	return s.GetToken(PMLParserFALSE, 0)
}

func (s *IdIndexContext) EVENT_CTX() antlr.TerminalNode {
	return s.GetToken(PMLParserEVENT_CTX, 0)
}

func (s *IdIndexContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *IdIndexContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *IdIndexContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.EnterIdIndex(s)
	}
}

func (s *IdIndexContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(PMLParserListener); ok {
		listenerT.ExitIdIndex(s)
	}
}

func (s *IdIndexContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case PMLParserVisitor:
		return t.VisitIdIndex(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *PMLParser) IdIndex() (localctx IIdIndexContext) {
	localctx = NewIdIndexContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 154, PMLParserRULE_idIndex)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(740)
		_la = p.GetTokenStream().LA(1)

		if !(((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&-18254201218) != 0) || ((int64((_la-64)) & ^0x3f) == 0 && ((int64(1)<<(_la-64))&63) != 0)) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

func (p *PMLParser) Sempred(localctx antlr.RuleContext, ruleIndex, predIndex int) bool {
	switch ruleIndex {
	case 11:
		var t *SubjectPatternExpressionContext = nil
		if localctx != nil {
			t = localctx.(*SubjectPatternExpressionContext)
		}
		return p.SubjectPatternExpression_Sempred(t, predIndex)

	case 62:
		var t *ExpressionContext = nil
		if localctx != nil {
			t = localctx.(*ExpressionContext)
		}
		return p.Expression_Sempred(t, predIndex)

	default:
		panic("No predicate with index: " + fmt.Sprint(ruleIndex))
	}
}

func (p *PMLParser) SubjectPatternExpression_Sempred(localctx antlr.RuleContext, predIndex int) bool {
	switch predIndex {
	case 0:
		return p.Precpred(p.GetParserRuleContext(), 4)

	default:
		panic("No predicate with index: " + fmt.Sprint(predIndex))
	}
}

func (p *PMLParser) Expression_Sempred(localctx antlr.RuleContext, predIndex int) bool {
	switch predIndex {
	case 1:
		return p.Precpred(p.GetParserRuleContext(), 4)

	case 2:
		return p.Precpred(p.GetParserRuleContext(), 3)

	case 3:
		return p.Precpred(p.GetParserRuleContext(), 2)

	case 4:
		return p.Precpred(p.GetParserRuleContext(), 1)

	case 5:
		return p.Precpred(p.GetParserRuleContext(), 6)

	default:
		panic("No predicate with index: " + fmt.Sprint(predIndex))
	}
}
