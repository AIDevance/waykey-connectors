// Package control - the language between Waykey and a control block: the program that runs one kind of AI for it
// (PROTOCOL.md). One JSON object a line: To goes to the block's input, From comes from its output. A field or a «t»
// not known is passed over, so a newer side talks to an older one.
package control

// Version - the language's version: raised only when an older side could no longer understand.
const Version = 1

// What the host says (To.T).
const (
	Hello = "hello" // V, Host, Lang: the first line
	Open  = "open"  // Chat, Folder, Model, Effort, Rights, Resume: a conversation is wanted
	Order = "order" // Chat, ID (a UUID), Text: the owner's words; the next one comes only after this one's turn ended.
	// Option - it is a command: one of the block's Actions, Text - what was typed after it
	Answer = "answer" // Chat, ID, Option, Text: the owner answered an ask
	Set    = "set"    // Chat and what changes: Model, Effort, Rights
	Stop   = "stop"   // Chat: the turn that goes on is ended, the conversation stays
	Close  = "close"  // Chat: the AI of this conversation may go; the next Open resumes it
	Bye    = "bye"    // everything is ended; so is the end of the input
)

// To - a line to the block.
type To struct {
	T      string `json:"t"`
	V      int    `json:"v,omitempty"`
	Host   string `json:"host,omitempty"`
	Lang   string `json:"lang,omitempty"` // the block's texts for people are in it: «ru», «en»
	Chat   string `json:"chat,omitempty"`
	Folder string `json:"folder,omitempty"`
	Model  string `json:"model,omitempty"`  // "" - the AI's own choice
	Effort string `json:"effort,omitempty"` // "" - the AI's own choice
	Rights string `json:"rights,omitempty"`
	Resume string `json:"resume,omitempty"` // what the block gave for this conversation before; "" - a new one
	ID     string `json:"id,omitempty"`
	Text   string `json:"text,omitempty"`
	Option string `json:"option,omitempty"`
}

// What the block says (From.T).
const (
	About   = "about"   // the answer to Hello: who it is and what its AI can do
	Chat    = "chat"    // State, Resume, Why: a conversation's state
	Taken   = "taken"   // Chat, ID: the AI has this order in its memory («read»)
	Known   = "known"   // Chat, ID: this order was given before and is not done again
	Begin   = "begin"   // Chat, ID, Model: a turn began; no ID - the AI went on by itself
	Act     = "act"     // Chat, ID, Kind, Title, Text, State: a step of the work
	Say     = "say"     // Chat, Text: the AI's words on the way, whole
	Part    = "part"    // Chat, Text: more of the words being written now; the Say or the End that has them whole takes their place
	Usage   = "usage"   // Chat, Full, Limits: how full the conversation is and what is spent of the account's limits
	End     = "end"     // Chat, ID, How, Why, Text, Model, Tokens, Ms: the turn is over, Text - the answer
	Ask     = "ask"     // Chat, ID, Kind, Title, Text, Options: the AI waits for the owner
	AskGone = "askgone" // Chat, ID: the question is over without an answer
	Done    = "done"    // Chat, What, When, Why: Set carried out, or refused (Why)
)

// A conversation's states (From.State of Chat).
const (
	Starting = "starting"
	Ready    = "ready"
	Closed   = "closed" // Why - when it was not asked for
	Lost     = "lost"   // the AI no longer has the conversation of Resume: the host opens a new one
)

// A step's states (From.State of Act).
const (
	Going   = "going"
	OK      = "ok"
	Failed  = "failed"
	Refused = "refused"
)

// How a turn ended (From.How).
const (
	Finished = "finished"
	Stopped  = "stopped"
	Limit    = "limit" // the provider's limit is used up
	Login    = "login" // the AI is not signed in
	Broken   = "broken"
)

// Kinds of steps (From.Kind of Act); of asks: Permission, Choice, Plan.
const (
	Read       = "read"
	Edit       = "edit"
	Run        = "run"
	Search     = "search"
	Web        = "web"
	Tool       = "tool"
	Think      = "think"
	Permission = "permission"
	Choice     = "choice"
	Plan       = "plan"
)

// Raw - an action's ID by custom: Text is a command as the AI's own program takes it.
const Raw = "raw"

// Compact - the ID by custom of the action that makes the conversation shorter: offered when it is nearly full.
const Compact = "compact"

// What a block's Usage tells (From.Tells).
const (
	TellsFull   = "full"
	TellsLimits = "limits"
)

// When a change takes effect (From.When).
const (
	Now  = "now"
	Next = "next" // from the next order on
)

// Name - something to choose: what the owner reads and what the block is told.
type Name struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Note string `json:"note,omitempty"`
}

// Command - a command of the AI's own program, as its window takes it after «/»: ID is the word, Hint - what is written
// after it, Note - what it does. It is ordered as Raw.
type Command struct {
	ID   string `json:"id"`
	Hint string `json:"hint,omitempty"`
	Note string `json:"note,omitempty"`
}

// Model - one of the AI's models with the efforts it takes (none - the effort is not chosen).
type Model struct {
	Name
	Efforts []string `json:"efforts,omitempty"`
}

// Tokens - a turn's spend.
type Tokens struct {
	In    int64 `json:"in,omitempty"`
	Out   int64 `json:"out,omitempty"`
	Cache int64 `json:"cache,omitempty"`
}

// Quota - one of the account's limits: how much of it is used.
type Quota struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Used  int    `json:"used"`            // percent
	Renew int64  `json:"renew,omitempty"` // when it is renewed, unix seconds
}

// From - a line from the block.
type From struct {
	T string `json:"t"`

	// About
	V       int     `json:"v,omitempty"`
	Block   string  `json:"block,omitempty"`   // the block's own name: «claude-code»
	Version string  `json:"version,omitempty"` // the block's
	AI      string  `json:"ai,omitempty"`      // «Claude Code»
	AIVer   string  `json:"aiver,omitempty"`
	Ready   bool    `json:"ready,omitempty"` // the AI is here and signed in; false - Why
	Models  []Model `json:"models,omitempty"`
	Rights  []Name  `json:"rights,omitempty"`  // the first one is the default, the last one the most careful
	Actions []Name  `json:"actions,omitempty"` // the AI's commands (Order with Option)
	// Commands - all the commands of the AI's own program (Order with Raw), for the list over the field
	Commands []Command `json:"commands,omitempty"`
	Tells    []string  `json:"tells,omitempty"` // what its Usage tells: TellsFull, TellsLimits

	Chat    string  `json:"chat,omitempty"`
	ID      string  `json:"id,omitempty"`
	State   string  `json:"state,omitempty"`
	Busy    int     `json:"busy,omitempty"` // Chat: works of the AI that go on by themselves; closed, they end
	Resume  string  `json:"resume,omitempty"`
	Why     string  `json:"why,omitempty"`
	Kind    string  `json:"kind,omitempty"`
	Title   string  `json:"title,omitempty"`
	Text    string  `json:"text,omitempty"`
	Options []Name  `json:"options,omitempty"`
	How     string  `json:"how,omitempty"`
	Model   string  `json:"model,omitempty"` // the one that really answered
	Effort  string  `json:"effort,omitempty"`
	Tokens  *Tokens `json:"tokens,omitempty"`
	Ms      int64   `json:"ms,omitempty"`
	What    string  `json:"what,omitempty"`
	When    string  `json:"when,omitempty"`
	Full    *int    `json:"full,omitempty"`   // Usage: percent; none - as said before
	Limits  []Quota `json:"limits,omitempty"` // Usage: none - as said before
}
