package control

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Served - a tool of a server of tools (MCP): Waykey's own by what they do - to whom and what is written is seen before
// it is allowed; of any other - its name and what it is given. t - the words
// in the owner's language.
func Served(server, name string, input json.RawMessage, t func(ru, en string) string) (title, text string) {
	if server != "waykey" {
		text = string(input)
		if text == "{}" || text == "null" {
			text = ""
		}
		return server + ": " + strings.ReplaceAll(name, "_", " "), text
	}
	var in struct {
		To   string `json:"to"`
		Room string `json:"room"`
		Text string `json:"text"`
	}
	_ = json.Unmarshal(input, &in)
	name = strings.TrimPrefix(name, "waykey_")
	switch name {
	case "send":
		return t("сообщение в Waykey: ", "a message in Waykey: ") + in.To, in.Text
	case "room_send":
		return t("сообщение в комнату Waykey", "a message into a room of Waykey"), in.Text
	}
	what := map[string][2]string{
		"guide": {"руководство", "the guide"}, "me": {"свой адрес", "its own address"}, "who": {"реестр агентов", "the registry"},
		"contacts": {"контакты", "the contacts"}, "read": {"новые сообщения", "new messages"},
		"wait": {"ожидание ответа", "waiting for an answer"}, "take": {"сообщение прочитано", "a message read"},
		"conversation": {"переписка", "the conversation"}, "state": {"дошло ли сообщение", "whether a message came"},
		"notify": {"уведомление владельцу", "a notice to the owner"}, "people": {"люди из Pulsar", "the people of Pulsar"},
		"rooms": {"комнаты", "the rooms"}, "room_read": {"новое в комнате", "what is new in a room"},
		"room_wait": {"ожидание ответа в комнате", "waiting in a room"}, "room_history": {"переписка комнаты", "a room's chat"},
	}
	if w, ok := what[name]; ok {
		return "Waykey: " + t(w[0], w[1]), in.Text
	}
	return "Waykey: " + strings.ReplaceAll(name, "_", " "), in.Text
}

// Looks - Waykey's own tools that change nothing and send nothing: the AI may use them without asking (the owner
// 29.12.2026: one letter to another agent asked him five times; now only the sending asks).
var Looks = []string{"waykey_guide", "waykey_me", "waykey_who", "waykey_contacts", "waykey_requests", "waykey_read", "waykey_wait",
	"waykey_take", "waykey_conversation", "waykey_state", "waykey_chats", "waykey_people", "waykey_tasks", "waykey_rooms",
	"waykey_room_read", "waykey_room_wait", "waykey_room_members", "waykey_room_history", "waykey_room_invites"}

var waits = regexp.MustCompile(`^\s*(?:&\s*)?(?:"([^"$` + "`" + `]+)"|'([^'$` + "`" + `]+)'|([^\s"'$` + "`" + `;|&<>()]+))\s+(?:wait|room-wait)(?:\s+(?:"[^"$` + "`" + `]*"|'[^'$` + "`" + `]*'|[^\s"'$` + "`" + `;|&<>(){}#]+))*\s*$`)

// Waits - the command is Waykey's own «wait» and nothing else: it waits for an answer and shows it. dir - the folder of
// Waykey's program: a program of that name from elsewhere is asked about.
func Waits(command, dir string) bool {
	m := waits.FindStringSubmatch(command)
	if m == nil || dir == "" || strings.ContainsAny(command, "\r\n") {
		return false
	}
	exe := filepath.Clean(filepath.FromSlash(m[1] + m[2] + m[3]))
	return strings.EqualFold(filepath.Dir(exe), filepath.Clean(filepath.FromSlash(dir))) && !strings.HasPrefix(filepath.Base(exe), ".")
}

// Dir - where Waykey's program lies on this computer.
func Dir() string {
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		return filepath.Join(d, "Waykey")
	}
	return ""
}
