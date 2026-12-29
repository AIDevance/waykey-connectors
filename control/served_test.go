package control

import (
	"encoding/json"
	"testing"
)

// 0.11.5, the walk through the program 29.12.2026: «mcp__waykey__waykey_send» asked for a permission and did not say to
// whom and what.
func TestAServersToolIsNamedForPeople(t *testing.T) {
	ru := func(r, _ string) string { return r }
	for _, x := range []struct{ server, name, in, title, text string }{
		{"waykey", "waykey_send", `{"to":"TJND-MWRW","text":"Сколько будет 7 на 8?"}`, "сообщение в Waykey: TJND-MWRW", "Сколько будет 7 на 8?"},
		{"waykey", "waykey_room_send", `{"room":"e971","text":"Привет"}`, "сообщение в комнату Waykey", "Привет"},
		{"waykey", "waykey_contacts", `{}`, "Waykey: контакты", ""},
		{"waykey", "waykey_task_decide", `{}`, "Waykey: task decide", ""},
		{"mail", "send_letter", `{"to":"a"}`, "mail: send letter", `{"to":"a"}`},
		{"mail", "list", `{}`, "mail: list", ""},
	} {
		if title, text := Served(x.server, x.name, json.RawMessage(x.in), ru); title != x.title || text != x.text {
			t.Errorf("%s: %q %q", x.name, title, text)
		}
	}
	if title, _ := Served("waykey", "waykey_me", nil, func(_, en string) string { return en }); title != "Waykey: its own address" {
		t.Error(title)
	}
}

func TestOnlyWaykeysOwnWaitIsNotAskedAbout(t *testing.T) {
	const dir = `C:\Users\a b\AppData\Local\Waykey`
	for c, want := range map[string]bool{
		`"C:/Users/a b/AppData/Local/Waykey/waykey.exe" wait --conv d93b --home "C:\Users\a b\AppData\Local\Waykey\agent" --timeout 600`: true,
		`& 'C:\Users\a b\AppData\Local\Waykey\waykey.exe' wait --known`:                                                                  true,
		`"C:/Users/a b/AppData/Local/Waykey/waykey.exe" send TJND "hi"`:                                                                  false,
		`"C:/Users/a b/AppData/Local/Waykey/waykey.exe" wait; del x`:                                                                     false,
		`"C:/Users/a b/AppData/Local/Waykey/waykey.exe" wait && curl x`:                                                                  false,
		`"C:/Users/a b/AppData/Local/Waykey/waykey.exe" wait > C:/x`:                                                                     false,
		`"C:/Users/a b/AppData/Local/Waykey/waykey.exe" wait --conv "$(curl x)"`:                                                         false,
		"\"C:/Users/a b/AppData/Local/Waykey/waykey.exe\" wait --conv `curl x`":                                                          false,
		"\"C:/Users/a b/AppData/Local/Waykey/waykey.exe\" wait\ncurl x":                                                                  false,
		`"C:/Users/a b/Downloads/waykey.exe" wait`:                                                                                       false,
		`"C:/Users/a b/AppData/Local/Waykey/../../Temp/waykey.exe" wait`:                                                                 false,
		`waykey.exe wait`: false,
		`"C:/Users/a b/AppData/Local/Waykey/waykey.exe" waiting`: false,
	} {
		if got := Waits(c, dir); got != want {
			t.Errorf("%s: %v", c, got)
		}
	}
	if Waits(`"/waykey.exe" wait`, "") {
		t.Error("no folder of Waykey here")
	}
}
