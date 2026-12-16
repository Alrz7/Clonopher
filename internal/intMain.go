package internal

type Envelope map[string]any

const (
	ConfigFileName = "clonopher.config.yaml"
	HelperFileName = ".clonopher.yaml"
	Destination    = "Destination"
)

const (
	// -- run modes --
	CliMode    string = "cli"
	ApiMode    string = "api"
	DryRunMode        = "dry"
	// action policy --
	PlcNotify  = "notify"
	PlcNone    = "none"
	PlcCopy    = "copy"
	PlcMove    = "move"
	PlcAskCopy = "ask-copy"
	PlcAskMove = "ask-move"
)

type ActionType string

const (
	ActMove      ActionType = "ActMove"
	ActCreateNew ActionType = "ActCreateNew"
	ActStay      ActionType = "ActStayHere"
	ActUncertain ActionType = "ActUncertain"
	ActUndefined ActionType = "ActUndefined"
)
