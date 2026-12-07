package main

import (
	"reflect"
	"testing"
)

func TestSSHCompletions(t *testing.T) {
	t.Setenv("PAYLOAD_STORE", t.TempDir())
	unlocked = false
	s := &sshStore{Nodes: []sshNode{
		{ID: "f1", Type: sshFolder, Name: "clients"},
		{ID: "f2", Type: sshFolder, Name: "amy", Parent: "f1"},
		{ID: "f3", Type: sshFolder, Name: "acme"},
		{ID: "l1", Type: sshLogin, Name: "amnil-01-02", Parent: "f3", Command: "ssh a@b"},
		{ID: "l2", Type: sshLogin, Name: "amyserver-01", Parent: "f2", Command: "ssh a@b"},
		{ID: "l3", Type: sshLogin, Name: "big box", Parent: "f1", Command: "ssh a@b"},
	}}
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		words []string
		want  []string
	}{
		{[]string{"ss"}, []string{"ssh"}},
		{[]string{"ssh", "amy"}, []string{"clients/amy/amyserver-01"}},
		{[]string{"ssh", "am"}, []string{"acme/amnil-01-02", "clients/amy/amyserver-01"}},
		{[]string{"ssh", "a"}, []string{"acme/", "acme/amnil-01-02", "clients/amy/amyserver-01"}},
		{[]string{"ssh", "cl"}, []string{"clients/"}},
		{[]string{"ssh", "clients/"}, []string{"clients/amy/", "clients/big box"}},
		{[]string{"ssh", "CLIENTS/a"}, []string{"CLIENTS/amy/"}},
		{[]string{"ssh", `clients/big\ b`}, []string{"clients/big box"}},
		{[]string{"ssh", "server"}, []string{"clients/amy/amyserver-01"}},
		{[]string{"ssh", "nope/"}, nil},
		{[]string{"ssh", "show", "amn"}, []string{"acme/amnil-01-02"}},
		{[]string{"ssh", "acme/amnil-01-02", "-"}, []string{"-p", "--password"}},
		{[]string{"ssh", "li"}, []string{"list"}},
	}
	for _, c := range cases {
		if got := completions(c.words); !reflect.DeepEqual(got, c.want) {
			t.Errorf("completions(%q) = %q, want %q", c.words, got, c.want)
		}
	}
}
