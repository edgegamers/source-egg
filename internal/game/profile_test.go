package game

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLaunchUsesSelectedGameAndKeepsSecretsAsArguments(t *testing.T) {
	for _, tt := range []struct{ key, app, dir, client, level, exe string }{
		{"csgo", "740", "csgo", "4465480", "de_dust2", "./srcds_run"},
		{"css", "232330", "cstrike", "240", "de_dust2", "./srcds_run"},
		{"dods", "232290", "dod", "300", "dod_avalanche", "./srcds_run"},
		{"l4d2", "222860", "left4dead2", "550", "c1m1_hotel", "./srcds_run"},
		{"tf2", "232250", "tf", "440", "cp_dustbowl", "./srcds_run_64"},
	} {
		t.Run(tt.key, func(t *testing.T) {
			p, err := Lookup(tt.key)
			if err != nil {
				t.Fatal(err)
			}
			if p.AppID != tt.app || p.ClientAppID != tt.client {
				t.Fatalf("wrong Steam identity: %+v", p)
			}
			args, err := p.Command(Launch{Port: 27015, MaxPlayers: 16, Password: "one two", RCON: "private", Map: tt.level})
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(args[:3], []string{tt.exe, "-game", tt.dir}) {
				t.Fatal(args)
			}
			if !strings.Contains(strings.Join(args, "|"), "+sv_password|one two") {
				t.Fatal("password was shell-expanded/split", args)
			}
		})
	}
}

func TestIdentityRefusesGameChangeAndBranchTraversal(t *testing.T) {
	root := t.TempDir()
	p, _ := Lookup("css")
	id, err := p.Identity("public")
	if err != nil {
		t.Fatal(err)
	}
	if err = CheckIdentity(root, id); err != nil {
		t.Fatal(err)
	}
	q, _ := Lookup("tf2")
	other, _ := q.Identity("public")
	if err = CheckIdentity(root, other); err == nil {
		t.Fatal("accepted profile change")
	}
	if _, err = p.Identity("../../other"); err == nil {
		t.Fatal("accepted unsafe branch")
	}
	if _, err = Lookup("source2"); err == nil {
		t.Fatal("accepted unknown game")
	}
	if _, err = filepath.Abs(root); err != nil {
		t.Fatal(err)
	}
}

func TestLaunchRejectsConsoleInjectionAndPortZero(t *testing.T) {
	p, _ := Lookup("css")
	for _, l := range []Launch{{Port: 0}, {Port: 27015, Map: "de_dust2;quit"}, {Port: 27015, Password: "bad\nquit"}} {
		if _, err := p.Command(l); err == nil {
			t.Fatalf("accepted %+v", l)
		}
	}
}

func TestEngineFollowsWrapperUnlessArchitectureIsChosen(t *testing.T) {
	for _, tt := range []struct{ key, arch, script, binary string }{
		{"css", "", "./srcds_run", "srcds_linux"},
		{"css", "auto", "./srcds_run", "srcds_linux"},
		{"css", "32", "./srcds_run", "srcds_linux"},
		{"css", "64", "./srcds_run_64", "srcds_linux64"},
		{"csgo", "auto", "./srcds_run", "srcds_linux"},
		{"dods", "64", "./srcds_run_64", "srcds_linux64"},
		{"l4d2", "auto", "./srcds_run", "srcds_linux"},
		{"l4d2", "32", "./srcds_run", "srcds_linux"},
		{"l4d2", "64", "", ""},
		{"tf2", "auto", "./srcds_run_64", "srcds_linux64"},
		{"tf2", "64", "./srcds_run_64", "srcds_linux64"},
		{"tf2", "32", "", ""},
		{"css", "x86_64", "", ""},
	} {
		t.Run(tt.key+"/"+tt.arch, func(t *testing.T) {
			p, _ := Lookup(tt.key)
			script, binary, err := p.Engine(tt.arch)
			if tt.script == "" {
				if err == nil {
					t.Fatalf("accepted %s, %s", script, binary)
				}
				return
			}
			if err != nil || script != tt.script || binary != tt.binary {
				t.Fatalf("got %s, %s, %v", script, binary, err)
			}
			args, err := p.Command(Launch{Port: 27015, Arch: tt.arch})
			if err != nil || args[0] != tt.script {
				t.Fatalf("launch %v, %v", args, err)
			}
			if id, _ := p.Identity("public"); id.Runtime != p.Runtime {
				t.Fatal("architecture changed the install identity")
			}
		})
	}
}
